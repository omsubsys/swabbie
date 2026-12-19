package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/ebitengine/purego"
	"golang.org/x/image/draw"
)

func lockDesktop() (func(), error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cache, "swabbie")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(dir, "desktop.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("cannot lock desktop (another Swabbie run may be active): %w", err)
	}
	return func() { file.Close() }, nil
}

type point struct{ X, Y float64 }
type size struct{ Width, Height float64 }
type rectangle struct {
	Origin point
	Size   size
}

type macDesktop struct {
	mainDisplay func() uint32
	bounds      func(uint32) rectangle
	keyboard    func(uintptr, uint16, bool) uintptr
	mouse       func(uintptr, uint32, point, uint32) uintptr
	wheel       func(uintptr, uint32, uint32, int32, int32, int32) uintptr
	setLocation func(uintptr, point)
	setInteger  func(uintptr, uint32, int64)
	setFlags    func(uintptr, uint64)
	setType     func(uintptr, uint32)
	post        func(uint32, uintptr)
	release     func(uintptr)
	captureFile string
	lastDisplay uint32
	lastBounds  rectangle
}

func newDesktop(dir string) (desktop, error) {
	handle, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	var canCapture, canPost func() bool
	purego.RegisterLibFunc(&canCapture, handle, "CGPreflightScreenCaptureAccess")
	purego.RegisterLibFunc(&canPost, handle, "CGPreflightPostEventAccess")
	if !canCapture() || !canPost() {
		return nil, fmt.Errorf("grant the launching app Screen Recording and Accessibility in macOS Privacy & Security, then restart it")
	}
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	m := &macDesktop{captureFile: filepath.Join(dir, ".capture.jpg")}
	purego.RegisterLibFunc(&m.mainDisplay, handle, "CGMainDisplayID")
	purego.RegisterLibFunc(&m.bounds, handle, "CGDisplayBounds")
	purego.RegisterLibFunc(&m.keyboard, handle, "CGEventCreateKeyboardEvent")
	purego.RegisterLibFunc(&m.mouse, handle, "CGEventCreateMouseEvent")
	purego.RegisterLibFunc(&m.wheel, handle, "CGEventCreateScrollWheelEvent2")
	purego.RegisterLibFunc(&m.setLocation, handle, "CGEventSetLocation")
	purego.RegisterLibFunc(&m.setInteger, handle, "CGEventSetIntegerValueField")
	purego.RegisterLibFunc(&m.setFlags, handle, "CGEventSetFlags")
	purego.RegisterLibFunc(&m.setType, handle, "CGEventSetType")
	purego.RegisterLibFunc(&m.post, handle, "CGEventPost")
	purego.RegisterLibFunc(&m.release, cf, "CFRelease")
	return m, nil
}

func (m *macDesktop) capture(ctx context.Context) ([]byte, error) {
	m.lastDisplay = m.mainDisplay()
	m.lastBounds = m.bounds(m.lastDisplay)
	if m.lastBounds.Size.Width <= 1 || m.lastBounds.Size.Height <= 1 {
		return nil, fmt.Errorf("no active main display")
	}
	defer os.Remove(m.captureFile)
	cmd := exec.CommandContext(ctx, "/usr/sbin/screencapture", "-x", "-m", "-t", "jpg", m.captureFile)
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("capture main display: %w: %s", err, output)
	}
	data, err := os.ReadFile(m.captureFile)
	if err != nil {
		return nil, err
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	const maxDimension = 1600
	longest := max(config.Width, config.Height)
	if longest <= maxDimension {
		return data, nil
	}
	source, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	scaled := image.NewRGBA(image.Rect(0, 0, max(1, config.Width*maxDimension/longest), max(1, config.Height*maxDimension/longest)))
	draw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), source, source.Bounds(), draw.Src, nil)
	var output bytes.Buffer
	err = jpeg.Encode(&output, scaled, &jpeg.Options{Quality: 85})
	return output.Bytes(), err
}

func (m *macDesktop) postEvent(event uintptr, configure func(uintptr)) error {
	if event == 0 {
		return fmt.Errorf("CoreGraphics could not create input event")
	}
	defer m.release(event)
	if configure != nil {
		configure(event)
	}
	const hidEventTap = 0
	m.post(hidEventTap, event)
	return nil
}

func (m *macDesktop) press(code uint16, flags uint64) (err error) {
	var held uint64
	change := func(code uint16, down bool) error {
		const flagsChanged = 12
		return m.postEvent(m.keyboard(0, code, down), func(event uintptr) {
			m.setType(event, flagsChanged)
			m.setFlags(event, held)
		})
	}
	for _, modifier := range []struct {
		name string
		code uint16
	}{{"shift", 56}, {"ctrl", 59}, {"alt", 58}, {"cmd", 55}} {
		flag := modifiers[modifier.name]
		if flags&flag == 0 {
			continue
		}
		held |= flag
		if err := change(modifier.code, true); err != nil {
			return err
		}
		defer func() {
			held &^= flag
			err = errors.Join(err, change(modifier.code, false))
		}()
	}
	for _, down := range []bool{true, false} {
		if err := m.postEvent(m.keyboard(0, code, down), func(event uintptr) {
			m.setFlags(event, flags)
		}); err != nil {
			return err
		}
	}
	return nil
}

func (m *macDesktop) perform(ctx context.Context, a action) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	display := m.mainDisplay()
	if display != m.lastDisplay || m.bounds(display) != m.lastBounds {
		return fmt.Errorf("main display changed since the last screenshot")
	}
	switch a.Kind {
	case "click", "double_click", "scroll":
		position := point{
			X: m.lastBounds.Origin.X + float64(*a.X)*(m.lastBounds.Size.Width-1)/1000,
			Y: m.lastBounds.Origin.Y + float64(*a.Y)*(m.lastBounds.Size.Height-1)/1000,
		}
		return m.pointer(ctx, a, position)
	case "hotkey":
		var flags uint64
		for _, key := range a.Keys[:len(a.Keys)-1] {
			flags |= modifiers[key]
		}
		return m.press(keyCodes[a.Keys[len(a.Keys)-1]], flags)
	case "type":
		for i := range len(a.Text) {
			code, flags := typingKey(a.Text[i])
			if err := m.press(code, flags); err != nil {
				return err
			}
			if err := pause(ctx, 15*time.Millisecond); err != nil {
				return err
			}
		}
	case "wait":
		return pause(ctx, time.Second)
	}
	return nil
}

func (m *macDesktop) pointer(ctx context.Context, a action, position point) error {
	const (
		leftMouseDown   = 1
		leftMouseUp     = 2
		mouseMoved      = 5
		mouseClickState = 1
		scrollUnitLine  = 1
	)
	if err := m.postEvent(m.mouse(0, mouseMoved, position, 0), nil); err != nil {
		return err
	}
	if a.Kind == "scroll" {
		ticks, direction := a.Scroll, int32(1)
		if ticks < 0 {
			ticks, direction = -ticks, -1
		}
		for range ticks {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := m.postEvent(m.wheel(0, scrollUnitLine, 1, direction, 0, 0), func(event uintptr) {
				m.setLocation(event, position)
			}); err != nil {
				return err
			}
		}
		return nil
	}
	clicks := 1
	if a.Kind == "double_click" {
		clicks = 2
	}
	for count := 1; count <= clicks; count++ {
		if count > 1 {
			if err := pause(ctx, 75*time.Millisecond); err != nil {
				return err
			}
		}
		for _, kind := range []uint32{leftMouseDown, leftMouseUp} {
			if err := m.postEvent(m.mouse(0, kind, position, 0), func(event uintptr) {
				m.setInteger(event, mouseClickState, int64(count))
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
