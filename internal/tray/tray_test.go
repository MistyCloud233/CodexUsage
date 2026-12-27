package tray

import "testing"

func TestFormat(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 1254567: "1,254,567", 21717725346: "21,717,725,346"} {
		if got := format(n); got != want {
			t.Errorf("%d got %q", n, got)
		}
	}
}

func TestCompact(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1K", 100000: "100K", 999999: "999.9K", 1000000: "1M", 4000000: "4M", 490823145: "490.8M", 999999999: "999.9M", 1000000000: "1B", 10000000000: "10B", 10765432100: "10.7B"} {
		if got := compact(n); got != want {
			t.Errorf("%d got %q", n, got)
		}
	}
}
