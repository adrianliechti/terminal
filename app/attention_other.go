//go:build !darwin && !windows

package app

func attention() {}

func buttonDown() bool { return false }
