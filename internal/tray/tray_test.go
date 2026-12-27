package tray

import "testing"

func TestFormat(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 1254567: "1,254,567", 21717725346: "21,717,725,346"} {
		if got := format(n); got != want {
			t.Errorf("%d got %q", n, got)
		}
	}
}
