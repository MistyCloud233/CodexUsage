package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/MistyCloud233/CodexUsage/internal/usage"
)

func TestEnvironment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CODEX_HOME", dir)
	if codexHome() != dir {
		t.Fatal("CODEX_HOME")
	}
	t.Setenv("CODEX_HOME", "")
	home, _ := os.UserHomeDir()
	if codexHome() != filepath.Join(home, ".codex") {
		t.Fatal("default Codex path")
	}
}
func TestEmpty(t *testing.T) {
	h := refreshHandler(usage.New(t.TempDir(), t.TempDir()), t.TempDir(), newLanguage(t.TempDir()))
	req := httptest.NewRequest("POST", "/refresh", nil)
	req.Header.Set("X-CodexUsage", "local")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var data struct {
		Records [][]int64
		Pricing struct{ Models map[string][]json.RawMessage }
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.Records) != 0 || len(data.Pricing.Models) == 0 {
		t.Fatal("invalid empty response")
	}
}

func TestLocalLanguage(t *testing.T) {
	dir := t.TempDir()
	pref := newLanguage(dir)
	if pref.chinese.Load() {
		t.Fatal("default must be English")
	}
	h := refreshHandler(usage.New(t.TempDir(), t.TempDir()), dir, pref)
	for _, tc := range []struct {
		language string
		code     int
		zh       bool
	}{
		{"", 200, false}, {"zh", 200, true}, {"bad", 400, true}, {"en", 200, false},
	} {
		r := httptest.NewRequest("POST", "/language", nil)
		r.Header.Set("X-CodexUsage", "local")
		r.Header.Set("X-Language", tc.language)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || pref.chinese.Load() != tc.zh || newLanguage(dir).chinese.Load() != tc.zh {
			t.Fatalf("language %q returned %d", tc.language, w.Code)
		}
	}
}
