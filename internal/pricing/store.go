package pricing

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"
)

const source = "https://developers.openai.com/api/docs/pricing.md"

type Catalog struct {
	AsOf     string               `json:"asOf"`
	Currency string               `json:"currency"`
	Models   map[string][]Version `json:"models"`
	Checked  int64                `json:"checked,omitempty"`
}
type Status struct {
	Catalog
	Offline bool `json:"offline,omitempty"`
	Unsaved bool `json:"unsaved,omitempty"`
}

type Store struct {
	path   string
	status Status
	readMu sync.RWMutex
	syncMu sync.Mutex
	retry  time.Time
	client *http.Client
	now    func() time.Time
}

func (c Catalog) valid() bool {
	if _, err := time.Parse(time.DateOnly, c.AsOf); err != nil || c.Currency != "USD" || len(c.Models) == 0 {
		return false
	}
	for name, versions := range c.Models {
		if !idPattern.MatchString(name) || len(versions) == 0 {
			return false
		}
		var prev int64 = -1
		for _, v := range versions {
			if v.From <= prev || v.From > c.Checked || !v.valid() {
				return false
			}
			prev = v.From
		}
	}
	return true
}

// New can be used without a writable directory. The embedded baseline is
// independent of the log cache, which is safe to periodically clear.
func New(baseline []byte, dir string) *Store {
	s := &Store{now: time.Now, client: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	var base Catalog
	if err := json.Unmarshal(baseline, &base); err != nil || !base.valid() {
		panic("invalid bundled prices")
	}
	s.status.Catalog = base
	if dir == "" {
		return s
	}
	s.path = filepath.Join(dir, "prices-v1.json")
	var saved Catalog
	if data, err := os.ReadFile(s.path); err == nil && json.Unmarshal(data, &saved) == nil &&
		saved.valid() && saved.Checked > 0 && saved.Checked <= s.now().UnixMilli() {
		// Preserve retired models and add any new defaults bundled in an upgrade.
		for model, vs := range base.Models {
			if _, found := saved.Models[model]; !found {
				saved.Models[model] = vs
			}
		}
		s.status.Catalog = saved
	}
	return s
}

func (s *Store) fetch(ctx context.Context) (map[string]Version, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/markdown")
	req.Header.Set("User-Agent", "CodexUsage")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("pricing site unavailable")
	}
	const max = 2 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil || len(data) > max {
		return nil, errFormat
	}
	return Parse(string(data))
}

// A request may be reading the old snapshot while a new table is being
// fetched. Never mutate slices or the map belonging to an earlier snapshot.
func merge(old Catalog, latest map[string]Version, now int64) (Catalog, error) {
	result := old
	result.Checked = now
	result.Models = make(map[string][]Version, len(old.Models))
	for name, vs := range old.Models {
		result.Models[name] = vs
	}
	for name, v := range latest {
		history := old.Models[name]
		if !v.Effective {
			v.From = now
		}
		if v.From > now {
			return old, errFormat
		}
		if n := len(history); n > 0 {
			last := history[n-1]
			if reflect.DeepEqual(last.Rates, v.Rates) {
				continue
			}
			if v.From <= last.From {
				return old, errFormat
			}
		}
		result.Models[name] = append(history[:len(history):len(history)], v)
	}
	if !result.valid() {
		return old, errFormat
	}
	return result, nil
}

func (s *Store) save(c Catalog) error {
	if s.path == "" {
		return errors.New("no data directory")
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".prices-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(c)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), s.path)
}

func (s *Store) Current() Status {
	s.readMu.RLock()
	defer s.readMu.RUnlock()
	return s.status
}

// Check runs separately from usage reads. Success suppresses further
// downloads for this local day. Offline clients retry after a short cooldown.
func (s *Store) Check(ctx context.Context) Status {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	now := s.now()
	current := s.Current()
	if (current.Checked > 0 && now.Format(time.DateOnly) == time.UnixMilli(current.Checked).In(now.Location()).Format(time.DateOnly)) || now.Before(s.retry) {
		return current
	}
	fresh, err := s.fetch(ctx)
	var updated Catalog
	if err == nil {
		updated, err = merge(current.Catalog, fresh, s.now().UnixMilli())
	}
	if err != nil {
		current.Offline = true
		s.retry = now.Add(15 * time.Minute)
	} else {
		current = Status{Catalog: updated, Unsaved: s.save(updated) != nil}
		s.retry = time.Time{}
	}
	s.readMu.Lock()
	s.status = current
	s.readMu.Unlock()
	return current
}
