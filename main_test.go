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
	h := refreshHandler(usage.New(t.TempDir(), t.TempDir()), t.TempDir())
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
