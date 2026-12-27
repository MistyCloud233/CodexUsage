package usage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

const meta = "{\"type\":\"session_meta\",\"payload\":{\"id\":\"demo-id\",\"cwd\":\"C:\\\\Users\\\\Demo\\\\Project\"}}\n" +
	"{\"type\":\"turn_context\",\"payload\":{\"model\":\"gpt-5.4\"}}\n"
const first = "{\"type\":\"event_msg\",\"timestamp\":\"2025-02-10T01:02:03Z\",\"payload\":{\"type\":\"token_count\",\"info\":{\"total_token_usage\":{\"total_tokens\":100,\"input_tokens\":88,\"cached_input_tokens\":65,\"output_tokens\":12},\"last_token_usage\":{\"total_tokens\":100,\"input_tokens\":88,\"cached_input_tokens\":65,\"output_tokens\":12}}}}\n"
const second = "{\"type\":\"event_msg\",\"timestamp\":\"2025-02-10T01:03:03Z\",\"payload\":{\"type\":\"token_count\",\"info\":{\"total_token_usage\":{\"total_tokens\":230,\"input_tokens\":200,\"cached_input_tokens\":90,\"output_tokens\":30},\"last_token_usage\":{\"total_tokens\":500}}}}\n"

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, s *Store, n int) Report {
	t.Helper()
	got, err := s.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != n {
		t.Fatalf("expected %d events, got %d", n, len(got.Records))
	}
	return got
}
func TestIncremental(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	s := New(root, dir)
	read(t, s, 0)
	path := filepath.Join(root, "sessions", "2025", "02", "10", "log.jsonl")
	secret := "this-message-must-not-be-stored"
	message := "{\"type\":\"response_item\",\"payload\":{\"text\":\"" + secret + strings.Repeat("x", 350000) + "\"}}\n"
	data := meta + message + first
	write(t, path, []byte(data))
	r := read(t, s, 1)
	if r.Projects[0] != "Project" || r.Models[0] != "gpt-5.4" {
		t.Fatal("project/model extraction")
	}
	b, _ := json.Marshal(r)
	cached, err := os.ReadFile(s.cacheFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"demo-id", "Users", secret} {
		if strings.Contains(string(b), v) || strings.Contains(string(cached), v) {
			t.Fatal("unexpected private content")
		}
	}
	write(t, path, []byte(data+second+second))
	r = read(t, New(root, dir), 2)
	if r.Records[1] != [8]int64{60000, 0, 0, 112, 25, 18, 0, 130} {
		t.Fatalf("bad delta %v", r.Records[1])
	}
	write(t, path, []byte(meta+first))
	read(t, s, 1)
	write(t, path, []byte(meta+first+second[:50]))
	read(t, s, 1)
	write(t, path, []byte(meta+first+second))
	read(t, s, 2)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	read(t, s, 0)
}
func TestCompressedArchive(t *testing.T) {
	root := t.TempDir()
	z, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	body := []byte(meta + first + second)
	write(t, filepath.Join(root, "archived_sessions", "demo.jsonl.zst"), z.EncodeAll(body, nil))
	s := New(root, "")
	r := read(t, s, 2)
	if r.Inaccessible != 0 {
		t.Fatal("archive did not decode")
	}
	write(t, filepath.Join(root, "sessions", "demo.jsonl"), body)
	write(t, filepath.Join(root, "sessions", "broken.jsonl.zst"), []byte("not zstd"))
	write(t, filepath.Join(root, "sessions", "broken.jsonl"), []byte("{\"type\":\"event_msg\",\"payload\":{\"type\":\"token_count\"},\"timestamp\":\"bad\"}\n"))
	r = read(t, s, 2)
	if r.Inaccessible != 1 || r.Skipped != 1 {
		t.Fatalf("failure counts %d %d", r.Inaccessible, r.Skipped)
	}
}
func TestProjectIsolation(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "sessions", "a.jsonl"), []byte(meta+first))
	m2 := strings.ReplaceAll(strings.ReplaceAll(meta, "demo-id", "other-id"), "Demo", "Other")
	write(t, filepath.Join(root, "sessions", "b.jsonl"), []byte(m2+first))
	r := read(t, New(root, ""), 2)
	if len(r.Projects) != 2 || r.Projects[0] == r.Projects[1] {
		t.Fatal("merged distinct projects")
	}
}

func TestLiveSnapshots(t *testing.T) {
	root := t.TempDir()
	s := New(root, t.TempDir())
	empty := read(t, s, 0)
	path := filepath.Join(root, "sessions", "live.jsonl")
	poll := func(rev uint64) Report {
		t.Helper()
		r, err := s.ReadSince(rev)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := poll(empty.Revision); !r.Unchanged || r.Revision != empty.Revision {
		t.Fatal("empty poll", r)
	}
	write(t, path, []byte(meta+first))
	a := poll(empty.Revision)
	if len(a.Records) != 1 || a.Prefix != 0 || a.Records[0][7] != 100 {
		t.Fatal("first log", a)
	}
	write(t, path, []byte(meta+first+"{}\n"))
	if r := poll(a.Revision); !r.Unchanged || r.Records != nil {
		t.Fatal("non-token append", r)
	}
	write(t, path, []byte(meta+first+"{}\n"+second))
	b := poll(a.Revision)
	if b.Prefix != 1 || len(b.Records) != 1 || b.Records[0][7] != 130 || b.Unchanged || b.Revision == a.Revision {
		t.Fatal("append", b)
	}
	// A lost response must not cause the client to skip rows.
	full := poll(a.Revision)
	if full.Prefix != 0 || len(full.Records) != 2 || full.Unchanged {
		t.Fatal("revision recovery", full)
	}
	write(t, path, []byte(meta+first))
	shorter := poll(full.Revision)
	if shorter.Prefix != 1 || len(shorter.Records) != 0 || shorter.Unchanged {
		t.Fatal("truncation", shorter)
	}
	write(t, path, []byte(meta+strings.ReplaceAll(first, "100", "200")+"{}\n"))
	rewrite := poll(shorter.Revision)
	if rewrite.Prefix != 0 || len(rewrite.Records) != 1 || rewrite.Records[0][7] != 200 {
		t.Fatal("rewrite", rewrite)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if r := poll(rewrite.Revision); r.Unchanged || len(r.Records) != 0 || r.Prefix != 0 {
		t.Fatal("last file removed", r)
	}
}

func TestTrayToday(t *testing.T) {
	zone := time.FixedZone("Local", 8*3600)
	zero := time.Date(2026, 12, 27, 0, 0, 0, 0, zone)
	r := Report{Base: zero.UnixMilli() - 1, Records: [][8]int64{
		{0, 0, 0, 0, 0, 0, 0, 6}, {1, 0, 0, 0, 0, 0, 0, 7}, {1001, 0, 0, 0, 0, 0, 0, 8}, {86400001, 0, 0, 0, 0, 0, 0, 9},
	}}
	for d, want := range map[time.Duration]int64{-time.Millisecond: 6, 0: 7, time.Second: 15, 24 * time.Hour: 9, 48 * time.Hour: 0} {
		if got := r.today(zero.Add(d)); got != want {
			t.Errorf("%v got %d, want %d", d, got, want)
		}
	}
	root := t.TempDir()
	s := New(root, t.TempDir())
	log := strings.Replace(first, "2025-02-10T01:02:03Z", time.Now().UTC().Format(time.RFC3339Nano), 1)
	path := filepath.Join(root, "sessions", "tray.jsonl")
	write(t, path, []byte(meta+log))
	if n, err := s.Today(); err != nil || n != 100 {
		t.Fatal("tray only", n, err)
	}
	write(t, path, []byte(meta+log+log))
	r = read(t, s, 1)
	if n, err := s.Today(); err != nil || n != 100 || r.Revision != s.last.Revision {
		t.Fatal("shared snapshot and deduplication", n, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	s.lastScan = time.Time{}
	if n, err := s.Today(); err != nil || n != 0 {
		t.Fatal("hidden update", n, err)
	}
}
