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

type scale struct {
	scale int64
	label string
}

var englishUnits = []scale{{1_000_000_000, "B"}, {1_000_000, "M"}, {1_000, "k"}}
var chineseUnits = []scale{{1_000_000_000_000, "万亿"}, {100_000_000, "亿"}, {10_000, "万"}}

// Keep the square icon legible and never round up into the next unit.
func compact(n int64, chinese bool) string {
	units := englishUnits
	if chinese {
		units = chineseUnits
	}
	for _, d := range units {
		if n < d.scale {
			continue
		}
		whole := strconv.FormatInt(n/d.scale, 10)
		// A Chinese unit covers four digits. Show precise changes for small totals.
		fraction := n % d.scale / (d.scale / 100)
		if !chinese || n/d.scale >= 100 {
			fraction -= fraction % 10
		}
		if fraction != 0 {
			whole += "." + strconv.FormatInt(fraction/10, 10)
			if fraction%10 != 0 {
				whole += strconv.FormatInt(fraction%10, 10)
			}
		}
		return whole + d.label
	}
	return strconv.FormatInt(n, 10)
}

type counter struct {
	full, short string
	chinese     bool
}

func Start(icon []byte, read func() (int64, error), chinese func() bool, show, quit func()) func() {
	done := make(chan struct{})
	updates := make(chan counter, 1)
	stop := install(icon, updates, show, quit)
	go func() {
		ticks := time.NewTicker(time.Second)
		defer ticks.Stop()
		var last counter
		for {
			n, err := read()
			zh := chinese()
			value := counter{format(n), compact(n, zh), zh}
			if err != nil {
				value = counter{"Unavailable", "—", zh}
				if zh {
					value.full = "暂时无法读取"
				}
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
