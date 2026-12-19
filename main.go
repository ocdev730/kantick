package main

import (
	"embed"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"task-todo/internal/appdir"
	"task-todo/internal/attachments"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed wails.json
var wailsConfig []byte

//go:embed LICENSE
var appLicenseText string

//go:embed THIRD_PARTY_NOTICES.md
var thirdPartyNoticesText string

// profile identifies the build. It stays "prod" unless the binary is built with
// -ldflags "-X main.profile=test": then the app uses its own data directory
// (KanTick-test), its own single-instance lock and a suffixed window title, so
// a test build can run next to the production one.
var profile = "prod"

// version is the application version shown in the window title and Settings.
// The single source of truth is info.productVersion in wails.json (used by
// Wails for the Windows executable/installer metadata and by the RPM/DEB
// scripts); it is read at startup here. Override it only for ad-hoc builds
// with -ldflags "-X main.version=x.y.z".
var version string

func init() {
	if version != "" {
		return
	}
	var cfg struct {
		Info struct {
			ProductVersion string `json:"productVersion"`
		} `json:"info"`
	}
	if err := json.Unmarshal(wailsConfig, &cfg); err != nil || cfg.Info.ProductVersion == "" {
		slog.Error("no se pudo leer info.productVersion de wails.json", "error", err)
		version = "0.0.0"
		return
	}
	version = cfg.Info.ProductVersion
}

func main() {
	app := NewApp()

	title := "KanTick v" + version
	instanceID := "kantick-single-instance"
	if profile != "prod" {
		appdir.SetSuffix("-" + profile)
		title += " (" + profile + ")"
		instanceID += "-" + profile
	}

	// Keep the WebView2 profile inside the app data directory instead of the
	// Wails default (%APPDATA%/<binary.exe>), which looked like a stray exe.
	webviewDataPath := ""
	if dataDir, err := appdir.Dir(); err != nil {
		slog.Error("no se pudo resolver el directorio de datos para WebView2", "error", err)
	} else {
		webviewDataPath = filepath.Join(dataDir, "WebView2")
		if err := os.MkdirAll(webviewDataPath, 0755); err != nil {
			slog.Error("no se pudo crear el directorio WebView2", "error", err)
			webviewDataPath = ""
		}
	}

	err := wails.Run(&options.App{
		Title: title,
		// Standard startup size; the window can still be resized while open.
		Width:     1200,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		// Matches --bg-app of the default (KanTick light) palette in palettes.css
		// to avoid a flash of a different tone on startup.
		BackgroundColour: &options.RGBA{R: 244, G: 244, B: 245, A: 1},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: instanceID,
		},
		AssetServer: &assetserver.Options{
			Assets:  assets,
			Handler: attachments.Handler(),
		},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind:       []any{app},
		Windows: &windows.Options{
			WebviewUserDataPath: webviewDataPath,
		},
	})
	if err != nil {
		slog.Error("wails.Run failed", "error", err)
		os.Exit(1)
	}
}
