// Package tray owns the daily counter, independent of the selected chart range.
package tray

import (
	"strconv"
	"time"
)

func format(total int64) string {
	s := strconv.FormatInt(total, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func Start(icon []byte, read func() (int64, error), show, quit func()) func() {
	done := make(chan struct{})
	updates := make(chan string, 1)
	stop := install(icon, updates, show, quit)
	go func() {
		ticks := time.NewTicker(2 * time.Second)
		defer ticks.Stop()
		last := ""
		for {
			n, err := read()
			value := format(n)
			if err != nil {
				value = "暂时无法读取"
			}
			if value != last {
				select {
				case updates <- value:
					last = value
				case <-done:
					return
				}
			}
			select {
			case <-done:
				return
			case <-ticks.C:
			}
		}
	}()
	return func() { close(done); stop() }
}
