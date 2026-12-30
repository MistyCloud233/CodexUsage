package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
)

// The dashboard and the tray share one local preference, even while the window is hidden.
type language struct {
	path    string
	chinese atomic.Bool
}

func newLanguage(config string) *language {
	l := &language{}
	if config != "" {
		l.path = filepath.Join(config, "language")
		data, _ := os.ReadFile(l.path)
		l.chinese.Store(string(data) == "zh")
	}
	return l
}

func (l *language) serve(w http.ResponseWriter, r *http.Request) {
	next := r.Header.Get("X-Language")
	unsaved := false
	if next != "" {
		if next != "en" && next != "zh" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		l.chinese.Store(next == "zh")
		unsaved = l.path == "" || os.MkdirAll(filepath.Dir(l.path), 0700) != nil || os.WriteFile(l.path, []byte(next), 0600) != nil
	}
	value := "en"
	if l.chinese.Load() {
		value = "zh"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"language": value, "unsaved": unsaved})
}
