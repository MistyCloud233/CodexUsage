package pricing

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const sample = `# Pricing
Short up to 272,000 input tokens, including cached input.
Prices per 1M tokens.
Standard
### Standard pricing data
| Model | Short context input | Short context output | Short context cached input | Long context input | Long context output | Long context cached input |
| --- | --- | --- | --- | --- | --- | --- |
| gpt-demo (<272K context length) | $2 | $11 | $0.1 | $7 | $19 | $0.4 |

| Model | Output | Input | Cached input |
| --- | --- | --- | --- |
| new-standard | $3 | $1.5 | - |

### Fast pricing data
| Model | Output | Input | Cached input |
| --- | --- | --- | --- |
| new-standard | $120 | $55 | $2 |

<a id="specialized-models"></a>
Prices per 1M tokens.
Standard
### Grouped Pricing Table data
| Category | Model | Input | Output | Cached input |
| --- | --- | --- | --- | --- |
| Audio | other | $7 | $9 | - |
| Codex | new-codex | $1.5 | $8 | $0.15 |
Fast
| Category | Model | Input | Output | Cached input |
| --- | --- | --- | --- | --- |
| Codex | new-codex | $3 | $16 | $0.30 |
`

var baseline = []byte(`{"asOf":"2025-01-01","currency":"USD","models":{
"retired":[{"short":{"input":5,"cached":0.2,"output":15}}],
"gpt-demo":[{"short":{"input":3,"cached":0.2,"output":13}}]}}`)

func TestStandardOnly(t *testing.T) {
	m, err := Parse(strings.ReplaceAll(sample, "\n", "\r\n"))
	if err != nil || len(m) != 3 {
		t.Fatal(m, err)
	}
	if v := m["gpt-demo"]; v.Limit != 272000 || v.Long == nil || v.Long.Input != 7 || v.Long.Output != 19 || *v.Long.Cached != 0.4 || v.Short.Output != 11 {
		t.Fatal("context pricing", v)
	}
	if v := m["new-standard"].Short; v.Input != 1.5 || v.Output != 3 || v.Cached != nil {
		t.Fatal("column order or missing price", v)
	}
	if v := m["new-codex"].Short; v.Input != 1.5 || *v.Cached != .15 {
		t.Fatal("codex standard", v)
	}
}

func TestRejectUnexpectedPricing(t *testing.T) {
	for _, bad := range [][2]string{{"1M tokens", "1k tokens"}, {"Short context output", "Completion"}, {"$11", "$oops"}, {"$0.4", "$0"}, {"272,000", "unknown"}, {"### Fast pricing data", "### Fast"}, {"| Codex |", "| Other |"}, {"new-standard", "gpt-demo"}, {"$3 | $1.5 | -", "$3 | $1.5"}} {
		if _, err := Parse(strings.ReplaceAll(sample, bad[0], bad[1])); err == nil {
			t.Error("accepted incompatible table", bad)
		}
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func ok(body string) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestPersistDailyAndFailure(t *testing.T) {
	dir := t.TempDir()
	s := New(baseline, dir)
	now := time.Date(2025, 4, 5, 23, 58, 0, 0, time.FixedZone("Local", 8*3600))
	download := sample
	calls := 0
	setup := func() {
		s.now = func() time.Time { return now }
		s.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() != source || req.Method != "GET" || req.Body != nil || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
				t.Fatal("extra outbound data")
			}
			calls++
			if download == "" {
				return nil, errors.New("offline")
			}
			return ok(download)
		})
	}
	setup()
	ctx := context.Background()
	first := s.Check(ctx)
	if first.Unsaved || first.Offline || first.Checked != now.UnixMilli() || len(first.Models) != 4 || len(first.Models["gpt-demo"]) != 2 || first.Models["gpt-demo"][1].From != first.Checked {
		t.Fatal(first)
	}
	s = New(baseline, dir)
	setup()
	if got := s.Check(ctx); got.Checked != first.Checked || calls != 1 || len(got.Models["gpt-demo"]) != 2 {
		t.Fatal("failed restart or daily throttle", calls)
	}
	now = now.Add(3 * time.Minute)
	download = ""
	if got := s.Check(ctx); !got.Offline || got.Checked != first.Checked || len(got.Models["gpt-demo"]) != 2 {
		t.Fatal("offline fallback")
	}
	s.Check(ctx)
	if calls != 2 {
		t.Fatal("retry cooldown")
	}
	now = now.Add(16 * time.Minute)
	download = "<html>layout change</html>"
	if got := s.Check(ctx); !got.Offline || got.Checked != first.Checked || calls != 3 {
		t.Fatal("invalid response replaced cached prices")
	}
	now = now.Add(16 * time.Minute)
	download = strings.Replace(sample, "$11", "$9", 1)
	got := s.Check(ctx)
	history := got.Models["gpt-demo"]
	if got.Offline || len(history) != 3 || history[2].Short.Output != 9 || history[1].Short.Output != 11 || len(first.Models["gpt-demo"]) != 2 || len(got.Models["new-codex"]) != 1 || len(got.Models["retired"]) != 1 {
		t.Fatal("change or removal", got)
	}
	if err := os.WriteFile(s.path, []byte("bad cache"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := New(baseline, dir).Current(); got.Checked != 0 || len(got.Models) != 2 {
		t.Fatal("invalid cache")
	}
}

func TestExplicitEffectiveDate(t *testing.T) {
	data := strings.Replace(sample, "| Model | Output | Input | Cached input |\n| --- | --- | --- | --- |\n| new-standard | $3 | $1.5 | - |",
		"| Model | Output | Input | Cached input | Effective date |\n| --- | --- | --- | --- | --- |\n| new-standard | $3 | $1.5 | - | 2025-03-01 |", 1)
	prices, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	base := New(baseline, "").Current().Catalog
	if _, err = merge(base, prices, when.UnixMilli()-1); err == nil {
		t.Error("future price applied early")
	}
	c, err := merge(base, prices, when.UnixMilli()+99999)
	if err != nil {
		t.Fatal(err)
	}
	if v := c.Models["new-standard"][0]; !v.Effective || v.From != when.UnixMilli() {
		t.Fatal(v)
	}
}

func TestSimultaneousCheckDoesNotBlockLocalReads(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "not-a-folder")
	if err := os.WriteFile(blocked, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	s := New(baseline, blocked)
	release, started := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	s.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		return ok(sample)
	})
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			v := s.Check(context.Background())
			if !v.Unsaved || v.Offline || v.Checked == 0 {
				t.Error("in-memory update", v)
			}
		})
	}
	<-started
	done := make(chan Status, 1)
	go func() { done <- s.Current() }()
	select {
	case v := <-done:
		if len(v.Models) != 2 {
			t.Error("changed before response")
		}
	case <-time.After(2 * time.Second):
		t.Error("local usage blocked on pricing")
	}
	close(release)
	group.Wait()
	if calls.Load() != 1 {
		t.Error("concurrent updates", calls.Load())
	}
}
