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
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1k", 100000: "100k", 999999: "999.9k", 1000000: "1M", 4000000: "4M", 490823145: "490.8M", 999999999: "999.9M", 1000000000: "1B", 10000000000: "10B", 10765432100: "10.7B"} {
		if got := compact(n, false); got != want {
			t.Errorf("%d got %q", n, got)
		}
	}
}

func TestCompactChinese(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 1000: "1000", 9999: "9999", 10000: "1万", 12500: "1.25万", 99999999: "9999.9万", 100000000: "1亿", 508799999: "5.08亿", 999999999999: "9999.9亿", 1000000000000: "1万亿", 1500000000000: "1.5万亿"} {
		if got := compact(n, true); got != want {
			t.Errorf("%d got %q, want %q", n, got, want)
		}
	}
}
