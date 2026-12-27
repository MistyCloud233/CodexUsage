//go:build !darwin && !windows

package tray

func install(_ []byte, updates <-chan string, show, quit func()) func() { return func() {} }
