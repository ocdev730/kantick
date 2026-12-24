package main

import (
	"embed"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"task-todo/internal/appdir"
	"task-todo/internal/attachments"
	"task-todo/internal/cli"
	"task-todo/internal/refresh"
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
// The single source of truth is info.productVersion in wails.json; it is read
// at startup here and kept in sync with build/config.yml (used by Wails v3 for
// package metadata). Override it only for ad-hoc builds with
// -ldflags "-X main.version=x.y.z".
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
	// CLI mode: any argument (help/version/command) runs the CLI without
	// starting Wails or opening a window. No arguments still launches the GUI.
	if len(os.Args) > 1 && cli.IsCLIInvocation(os.Args[1:]) {
		os.Exit(cli.Main(cli.Options{Version: version, Profile: profile}, os.Args[1:]))
	}

	appInstance := NewApp()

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

	assetsHandler := application.AssetFileServerFS(assets)
	attachmentsHandler := attachments.Handler()

	var mainWindow application.Window
	app := application.New(application.Options{
		Name:        "KanTick",
		Description: "Kanban task manager with time tracking",
		Services: []application.Service{
			application.NewService(appInstance),
		},
		Assets: application.AssetOptions{
			Handler: assetsHandler,
			// Attachments live outside the embedded frontend bundle and are
			// served from the app data directory, so route them before the
			// default asset handler (equivalent to the v2 assetserver Handler).
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.HasPrefix(r.URL.Path, attachments.URLPrefix) {
						attachmentsHandler.ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
				})
			},
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID,
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				if mainWindow != nil {
					mainWindow.Restore()
					mainWindow.Show()
					mainWindow.Focus()
				}
			},
		},
		Windows: application.WindowsOptions{
			WebviewUserDataPath: webviewDataPath,
		},
		// On Wayland GTK4 sets the surface app_id from the GtkApplication id.
		// It must match the installed .desktop file name (com.kantick.app.desktop)
		// so the desktop shell can match the window and show its icon.
		Linux: application.LinuxOptions{
			ApplicationID: "com.kantick.app",
		},
	})

	// Standard startup size; the window can still be resized while open.
	mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     title,
		Width:     1200,
		Height:    800,
		MinWidth:  900,
		MinHeight: 600,
		// Matches --bg-app of the default (KanTick light) palette in palettes.css
		// to avoid a flash of a different tone on startup.
		BackgroundColour: application.NewRGB(244, 244, 245),
		URL:              "/",
	})

	// Local control channel: `kantick refresh` asks this window to reload its
	// data after external CLI writes to the database.
	stopRefresh := func() {}
	if dataDir, err := appdir.Dir(); err != nil {
		slog.Error("could not resolve data dir for refresh channel", "error", err)
	} else if srv, err := refresh.Start(dataDir, func() error {
		if mainWindow != nil {
			// Ask the SPA to reload its data in place, preserving the active
			// view, filters, scroll position and open modal.
			mainWindow.ExecJS("window.dispatchEvent(new CustomEvent('kantick:refresh'))")
		}
		return nil
	}); err != nil {
		slog.Error("could not start refresh channel", "error", err)
	} else {
		stopRefresh = srv.Stop
	}

	if err := app.Run(); err != nil {
		stopRefresh()
		slog.Error("application.Run failed", "error", err)
		os.Exit(1)
	}
	stopRefresh()
}
