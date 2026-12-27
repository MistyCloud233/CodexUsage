package usage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
