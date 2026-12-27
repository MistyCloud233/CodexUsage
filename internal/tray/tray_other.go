//go:build !darwin && !windows

package tray

func install(_ []byte, updates <-chan counter, show, quit func()) func() { return func() {} }
