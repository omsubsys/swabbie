//go:build !darwin

package main

import "fmt"

func newDesktop(dir string) (desktop, error) {
	return nil, fmt.Errorf("desktop automation requires macOS")
}

func lockDesktop() (func(), error) {
	return nil, fmt.Errorf("desktop automation requires macOS")
}
