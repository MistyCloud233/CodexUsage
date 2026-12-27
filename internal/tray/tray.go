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

// Use decimal units and truncate at one decimal. Don't roll up to the next
// unit until the actual usage counter has reached it.
func compact(n int64) string {
	for _, d := range []struct {
		scale int64
		label string
	}{{1_000_000_000, "B"}, {1_000_000, "M"}, {1_000, "K"}} {
		if n < d.scale {
			continue
		}
		whole := strconv.FormatInt(n/d.scale, 10)
		tenth := n % (d.scale) / (d.scale / 10)
		if tenth != 0 {
			whole += "." + strconv.FormatInt(tenth, 10)
		}
		return whole + d.label
	}
	return strconv.FormatInt(n, 10)
}

type counter struct{ full, short string }

func Start(icon []byte, read func() (int64, error), show, quit func()) func() {
	done := make(chan struct{})
	updates := make(chan counter, 1)
	stop := install(icon, updates, show, quit)
	go func() {
		ticks := time.NewTicker(time.Second)
		defer ticks.Stop()
		var last counter
		for {
			n, err := read()
			value := counter{format(n), compact(n)}
			if err != nil {
				value = counter{"暂时无法读取", "—"}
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
