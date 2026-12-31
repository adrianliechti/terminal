//go:build !darwin

package app

// WindowCreated needs no native setup outside macOS.
func WindowCreated(handle uintptr) {}
