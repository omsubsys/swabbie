package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

type desktop interface {
	capture(ctx context.Context) ([]byte, error)
	perform(ctx context.Context, a action) error
}

type action struct {
	Kind    string   `json:"kind"`
	X       *int     `json:"x,omitempty"`
	Y       *int     `json:"y,omitempty"`
	Keys    []string `json:"keys,omitempty"`
	Text    string   `json:"text,omitempty"`
	Scroll  int      `json:"scroll,omitempty"`
	Outcome string   `json:"outcome,omitempty"`
	Note    string   `json:"note,omitempty"`
}

var keyCodes = map[string]uint16{
	"a": 0, "s": 1, "d": 2, "f": 3, "h": 4, "g": 5, "z": 6, "x": 7, "c": 8, "v": 9,
	"b": 11, "q": 12, "w": 13, "e": 14, "r": 15, "y": 16, "t": 17, "1": 18, "2": 19,
	"3": 20, "4": 21, "6": 22, "5": 23, "9": 25, "7": 26, "8": 28, "0": 29, "o": 31,
	"u": 32, "i": 34, "p": 35, "return": 36, "l": 37, "j": 38, "k": 40, "n": 45,
	"m": 46, "tab": 48, "space": 49, "backspace": 51, "escape": 53,
	"delete": 117, "left": 123, "right": 124, "down": 125, "up": 126,
}

var modifiers = map[string]uint64{"shift": 1 << 17, "ctrl": 1 << 18, "alt": 1 << 19, "cmd": 1 << 20}

var punctuation = map[byte]uint16{
	'-': 27, '=': 24, '[': 33, ']': 30, '\\': 42, ';': 41, '\'': 39,
	',': 43, '.': 47, '/': 44, '`': 50, ' ': 49,
}

func typingKey(character byte) (uint16, uint64) {
	const shifted = "~!@#$%^&*()_+{}|:\"<>?"
	const unshifted = "`1234567890-=[]\\;',./"
	var flags uint64
	if index := strings.IndexByte(shifted, character); index >= 0 {
		character, flags = unshifted[index], modifiers["shift"]
	}
	if character >= 'A' && character <= 'Z' {
		character, flags = character-'A'+'a', modifiers["shift"]
	}
	if code, ok := punctuation[character]; ok {
		return code, flags
	}
	return keyCodes[string(character)], flags
}

func (a action) validate() error {
	switch a.Kind {
	case "click", "double_click", "scroll":
		if a.X == nil || a.Y == nil || *a.X < 0 || *a.X > 1000 || *a.Y < 0 || *a.Y > 1000 {
			return fmt.Errorf("%s requires x and y between 0 and 1000", a.Kind)
		}
		if a.Kind == "scroll" && (a.Scroll == 0 || a.Scroll < -20 || a.Scroll > 20) {
			return fmt.Errorf("scroll requires a nonzero line count between -20 and 20")
		}
	case "hotkey":
		if len(a.Keys) == 0 || len(a.Keys) > len(modifiers)+1 {
			return fmt.Errorf("hotkey requires modifiers followed by one key")
		}
		if _, ok := keyCodes[a.Keys[len(a.Keys)-1]]; !ok {
			return fmt.Errorf("unknown key %q", a.Keys[len(a.Keys)-1])
		}
		for i, key := range a.Keys[:len(a.Keys)-1] {
			if _, ok := modifiers[key]; !ok || slices.Contains(a.Keys[:i], key) {
				return fmt.Errorf("unknown or repeated modifier %q", key)
			}
		}
	case "type":
		if a.Text == "" || len(a.Text) > 512 || strings.ContainsFunc(a.Text, func(r rune) bool { return r < 32 || r > 126 }) {
			return fmt.Errorf("type requires printable ASCII (up to 512 characters); use hotkey for Return or Tab")
		}
	case "wait":
	case "finish":
		if (a.Outcome != "done" && a.Outcome != "blocked") || strings.TrimSpace(a.Note) == "" {
			return fmt.Errorf("finish requires outcome done or blocked and a note")
		}
	default:
		return fmt.Errorf("unknown action %q", a.Kind)
	}
	return nil
}

func pause(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
