package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/MistyCloud233/CodexUsage/internal/pricing"
	"github.com/MistyCloud233/CodexUsage/internal/tray"
	"github.com/MistyCloud233/CodexUsage/internal/usage"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// The explicit file list is the complete set of web resources in a build.
//
//go:embed web/index.html web/style.css web/app.js web/cally.js web/pricing.json web/NOTICE.txt
var files embed.FS

//go:embed assets/app.ico
var trayIcon []byte

var version = "0.4.0"

func codexHome() string {
	if root := os.Getenv("CODEX_HOME"); root != "" {
		if strings.HasPrefix(root, "~/") || strings.HasPrefix(root, "~\\") {
			if home, err := os.UserHomeDir(); err == nil {
				return filepath.Join(home, root[2:])
			}
		}
		if abs, err := filepath.Abs(root); err == nil {
			return abs
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".codex")
}

func refreshHandler(store *usage.Store, config string, lang *language) http.Handler {
	baseline, _ := files.ReadFile("web/pricing.json")
	prices := pricing.New(baseline, config)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.URL.Path != "/refresh" && r.URL.Path != "/pricing" && r.URL.Path != "/language") || r.Method != http.MethodPost || r.Header.Get("X-CodexUsage") != "local" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if r.URL.Path == "/language" {
			lang.serve(w, r)
			return
		}
		if r.URL.Path == "/pricing" {
			_ = json.NewEncoder(w).Encode(prices.Check(r.Context()))
			return
		}
		revision, _ := strconv.ParseUint(r.Header.Get("X-Usage-Revision"), 10, 64)
		report, err := store.ReadSince(revision)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		if !report.Unchanged {
			report.Pricing, _ = json.Marshal(prices.Current())
		}
		_ = json.NewEncoder(w).Encode(report)
	})
}

// The desktop runtime serves embedded assets inside the webview, without a TCP listener.
func desktop(root, cache, config string) *options.App {
	assets, _ := fs.Sub(files, "web")
	store := usage.New(root, cache)
	lang := newLanguage(config)
	var stopTray func()
	var appContext context.Context
	show := func() {
		if appContext != nil {
			runtime.Show(appContext)
			runtime.WindowUnminimise(appContext)
			runtime.WindowShow(appContext)
		}
	}
	win := &windows.Options{}
	if cache != "" {
		win.WebviewUserDataPath = filepath.Join(cache, "WebView2")
	}
	return &options.App{
		Title: "CodexUsage", Width: 1180, Height: 870, MinWidth: 620, MinHeight: 560,
		AssetServer:       &assetserver.Options{Assets: assets, Handler: refreshHandler(store, config, lang)},
		HideWindowOnClose: true,
		OnStartup: func(ctx context.Context) {
			appContext = ctx
			stopTray = tray.Start(trayIcon, store.Today, lang.chinese.Load, show, func() { runtime.Quit(ctx) })
		},
		OnShutdown: func(context.Context) {
			if stopTray != nil {
				stopTray()
			}
		},
		Mac:     &mac.Options{About: &mac.AboutInfo{Title: "CodexUsage " + version, Message: "Local Codex usage dashboard\nBased on CodexScope"}},
		Windows: win,
		SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "com.mistycloud233.codexusage", OnSecondInstanceLaunch: func(_ options.SecondInstanceData) {
			show()
		}},
	}
}

func main() {
	cache, err := os.UserCacheDir()
	if err == nil {
		cache = filepath.Join(cache, "CodexUsage")
	} else {
		cache = ""
	}
	config, err := os.UserConfigDir()
	if err == nil {
		config = filepath.Join(config, "CodexUsage")
	} else {
		config = ""
	}
	opts := desktop(codexHome(), cache, config)
	if configureTest != nil {
		configureTest(opts)
	}
	if err := wails.Run(opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Only linked by the native integration test build.
var configureTest func(*options.App)
