# KanTick

A desktop kanban board application for task management with time tracking, built with Wails v3 (Go) + Svelte 5 + TypeScript + Tailwind CSS v4 + SQLite.

## Features

- **Kanban Board** — Drag-and-drop between columns and reorder tasks within a column
- **Backlog & Archive** — Task queue with search, filter, pagination, sorting, and an archived view to restore tasks
- **Rich document editor** — Toolbar with headings, quotes, code blocks, links, bold/italic/code, bullet/ordered/checklists, images (local attachments + external URLs) and a full-screen document mode with visible metadata panel
- **Time Tracking** — Track hours per task, daily averages, and excess warnings (durations stored in seconds); the document view has a stopwatch that adds the elapsed time to the duration on demand
- **Metrics Dashboard** — Bar charts, pie charts, top 5 tasks, and excess analysis
- **Configurable Columns & Categories** — Customize your workflow
- **Audit Log** — Full change history per task
- **Themes** — System, light, or dark mode plus 12 color palettes (Clásico, Océano, Bosque, Amatista, Atardecer, Dracula, Nord, Tokyo Night, Catppuccin, Gruvbox, One Dark, KanTick), each with its own light and dark variant; both persisted across launches
- **Languages** — Español, English and Português, defaulting to the machine language on first launch (English when the machine language is not supported), switchable live from Settings and persisted (`language`)
- **Localized defaults** — the initial columns and default category are created on first launch in the selected language
- **Keyboard shortcuts** — `Ctrl+N` new task, `Ctrl+K` focus search, `Ctrl+S` save task, `Esc` close

## Build Requirements

| Tool     | Minimum Version |
|----------|-----------------|
| Go       | 1.27.5+         |
| Node.js  | 20+             |
| Wails CLI| v3.0.0          |
| NSIS     | 3.x (installer) |

## Quick Start

```bash
# Linux (Fedora) system dependencies for Wails v3 (GTK4 + WebKitGTK 6.0)
sudo dnf install gtk4-devel webkitgtk6.0-devel

# Install Wails v3 CLI (CGO_ENABLED=0 avoids needing GTK headers just to build the CLI)
CGO_ENABLED=0 go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0

# Install NSIS for the Windows installer (or download it from nsis.sourceforge.io)
winget install --id NSIS.NSIS -e
# Reopen the terminal so `makensis` is on PATH

# Frontend dependencies (including the vendored editor library) are installed
# automatically by the Wails tasks (or: cd frontend && npm install)

# Run in development mode
wails3 dev

# Build for production
wails3 build

# Build the per-user NSIS installer (requires makensis)
wails3 task windows:package INSTALL_SCOPE=user
# -> bin/KanTick-amd64-installer.exe
```

The installer installs under `%LOCALAPPDATA%\Programs\KanTick`, creates Start Menu and Desktop
shortcuts, and downloads the WebView2 Runtime only if it is missing. The uninstaller removes the
app, shortcuts and `%APPDATA%\KanTick\WebView2`, keeping `app.db` and `attachments`.

### Fedora / Linux (RPM)

Wails v3 generates Linux packages through its Taskfile recipes; the repo also keeps an x86_64
Fedora packaging setup (`packaging/fedora/` and `packaging/linux/com.kantick.app.desktop`). On a current
Fedora host with GTK4 + WebKitGTK 6.0:

```bash
sudo dnf install golang gcc pkgconf-pkg-config gtk4-devel \
  webkitgtk6.0-devel nodejs npm rpm-build
CGO_ENABLED=0 go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
export PATH="$HOME/go/bin:$PATH"

# Builds KanTick (GTK4 + WebKitGTK 6.0) and packages it into an RPM
bash packaging/fedora/build-rpm.sh

sudo dnf install ./build/rpm/RPMS/x86_64/kantick-*.rpm
```

The RPM installs `/usr/bin/KanTick`, `com.kantick.app.desktop` and the icons. App data lives in
`~/.config/KanTick/` (`app.db` and `attachments`); removing the package preserves that data.

### Debian / Ubuntu (.deb)

The same Linux assets are packaged as a `.deb` for current Debian/Ubuntu releases
(GTK4 + WebKitGTK 6.0):

```bash
sudo apt install golang gcc pkg-config libgtk-4-dev \
  libwebkitgtk-6.0-dev nodejs npm dpkg-dev
CGO_ENABLED=0 go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
export PATH="$HOME/go/bin:$PATH"

bash packaging/debian/build-deb.sh
sudo apt install ./build/deb/kantick_<version>_amd64.deb
```

The script requires `gtk4` and `webkitgtk-6.0` through `pkg-config` and declares
`libgtk-4-1` plus `libwebkitgtk-6.0-4`. The `.deb` installs `/usr/bin/KanTick`,
`com.kantick.app.desktop` and the icons, and leaves `~/.config/KanTick/` untouched on removal.

## Project Structure

```
.
├── app.go                  # Wails service bindings (ServiceStartup/ServiceShutdown)
├── main.go                 # Entry point (Wails v3 app, window, asset middleware)
├── build/                  # Wails v3 config.yml, Taskfiles and packaging assets
├── Taskfile.yml            # Wails v3 task runner entry point
├── internal/
│   ├── db/                 # SQLite database layer
│   │   ├── db.go           # Connection & setup
│   │   ├── tasks.go        # Task CRUD
│   │   ├── columns.go      # Column CRUD
│   │   ├── categories.go   # Category CRUD
│   │   ├── settings.go     # Settings CRUD
│   │   ├── changes.go      # Audit log
│   │   └── migrations.go   # Schema migrations
│   ├── attachments/        # Image attachments: save, serve, cleanup
│   ├── models/types.go     # Shared data types
│   └── parser/parser.go    # Duration string parser
├── packaging/
│   ├── debian/             # DEB control template + Debian/Ubuntu build script
│   ├── fedora/             # RPM spec + Fedora build script
│   └── linux/com.kantick.app.desktop
├── docs/ARCHITECTURE.md    # Architecture, conventions and verification
├── frontend/
│   ├── bindings/           # Auto-generated Wails v3 bindings (do not edit by hand)
│   └── src/
│       ├── App.svelte              # Root component (app shell)
│       ├── app.css                 # Design tokens + base component classes
│       ├── views/                  # Page views
│       │   ├── Backlog.svelte
│       │   ├── Tablero.svelte
│       │   ├── Metricas.svelte
│       │   └── Config.svelte
│       └── lib/
│           ├── ui/                 # Primitives: Icon, Button, Modal, Badge, EmptyState…
│           ├── components/         # Domain components (TaskCard, RichEditor, dialogs)
│           ├── services/           # Typed wrappers over Wails bindings
│           ├── stores/             # Svelte 5 runes stores
│           ├── utils/              # Pure helpers (richText, imageOptimize…)
│           └── charts/             # Chart.js components
```

## Rich text descriptions

Task descriptions are stored as **sanitized HTML** in the `description` column (no
schema change). The editor is a headless library vendored as an npm tarball:

- La librería se consume desde `frontend/vendor/text-rich-editor-ts-0.3.1.tgz` (dependencia `file:` en `frontend/package.json`), por lo que el proyecto es autocontenido y no necesita el repo hermano para instalar, compilar ni correr tests. Para actualizarla: `cd ../text-rich-editor/editor-ts && npm pack --pack-destination ../../kantick/frontend/vendor` y actualizar la ruta del `.tgz` en `frontend/package.json` (luego `npm install`)
- `frontend/src/lib/components/RichEditor.svelte` consumes the library's headless controller for mounting, reactive snapshots (toolbar/image/table selection), plugin stack and commands, and owns the app-level Svelte UI: dark mode, formatting toolbar (`RichEditorToolbar.svelte`), image toolbar (`ImageToolbar.svelte`), image insertion/replace dialog (`ImageDialog.svelte`, paste/drop), table toolbar (`TableToolbar.svelte`), table insert dialog (`TableDialog.svelte`) and link editing (`LinkDialog.svelte`); attachment upload lives in `services/editorAttachments.ts`. `TaskModal.svelte` owns modal-level keyboard handling (`Esc`, `Ctrl+S`) and the full-screen document mode with a metadata sidebar. If DOMPurify or the editor chunk is unavailable it degrades to a plain textarea. `frontend/src/lib/editorBoundary.test.ts` enforces that the app only imports the public root, `/controller` and `/editor.css` entries
- `frontend/src/lib/utils/richText.ts` converts stored HTML to the editor document and sanitizes it with DOMPurify (legacy plain-text descriptions are accepted too, one paragraph per line). Images accept `https?://` URLs and local `/attachments/<hash>.<ext>` paths
- Local images are optimized in the browser before upload (`frontend/src/lib/utils/imageOptimize.ts`: max 1920 px, WebP ~82 %, GIFs keep animation), validated in Go and stored content-addressed under `%APPDATA%/KanTick/attachments/`; `internal/attachments` serves them at `/attachments/` and removes unreferenced files on startup
- Images are block nodes (`block_image`) managed by the library's image tools plugin: width 25/50/75/100 %, left/center/right alignment, drag & drop or `Alt+↑/↓` reordering between blocks, replace/alt/delete, keyboard support and undo; stored HTML keeps `data-width` and `data-align`
- Tables are stored as `table` / `table_row` / `table_cell` nodes with `data-width` (25/50/75/100 %), `data-align` and cell `header`/`align`/`colspan`/`rowspan`. `TableDialog.svelte` inserts them and `TableToolbar.svelte` offers add/delete row and column, header row toggle, cell alignment, merge right/down, split cell, table width/alignment, move up/down, delete and drag reorder. External pasted tables are normalized to a rectangular grid; merged cells from this app round-trip via `data-pm-type` markers. Keyboard shortcuts (`Tab`/`Shift+Tab`, `Enter`, `Shift+Enter`) come from the library's `tableTools` plugin
- Search ignores HTML tags: `internal/db` registers a `strip_html()` SQL function so `LIKE` matches only the visible text

## WebView2 patch

Wails v3.0.0 ships its own WebView2 implementation (with its own handling of the
`E_INVALIDARG` that `MoveFocus` can return after closing a native file dialog), so the
previous local `go-webview2` replacement and `third_party/` directory are no longer needed
and were removed during the v3 migration.

## App Data Location

- **Windows**: `%APPDATA%/KanTick/` (typically `C:\Users\<user>\AppData\Roaming\KanTick\`)
- **Database file**: `app.db` inside the app data directory
- **WebView2 profile**: `WebView2/` inside the app data directory
- **Test build**: `%APPDATA%/KanTick-test/` (see [Build variants](#build-variants))
- **Override**: set `TASK_TODO_DATA_DIR` to use any directory for a single run

Settings → Preferences shows the database path of the running build, relative to your home
folder (for example `AppData/Roaming/KanTick/app.db`), so you can tell test and production
instances apart at a glance.

## Build variants

Two independent builds can run side by side: each one gets its own data directory, its own
single-instance lock and its own window title, so testing never touches the real database.

```bash
# Production: data in %APPDATA%/KanTick, title "KanTick v0.0.1"
wails3 build

# Test: data in %APPDATA%/KanTick-test, title "KanTick v0.0.1 (test)"
# (rebuild the frontend/bindings first, then use go build for custom ldflags)
wails3 task common:build:frontend
GOOS=windows go build -tags production -ldflags "-X main.profile=test" -o bin/KanTick-test.exe .
# On Linux (with GTK4/WebKitGTK 6.0 devel installed):
go build -tags production -ldflags "-X main.profile=test" -o bin/KanTick-test .
```

The profile is baked in at build time (`-X main.profile=<name>`); any value other than `prod`
uses `<value>` as directory suffix, instance-lock suffix and title suffix. The directories come
from `internal/appdir`, so both the database and the attachments follow the same profile.

The app version is read from `info.productVersion` in `wails.json` (currently `0.0.1`) by
`main.go` (title and Settings), the Fedora/Debian packaging scripts and the release workflow.
Wails v3 package metadata is configured in `build/config.yml` (`info.version`), so keep both
values in sync when bumping the version.

For ad-hoc builds you can override the UI/title version with
`-ldflags "-X main.version=0.1.0"` after building the frontend (`wails3 task common:build:frontend`):

```bash
go build -tags production -ldflags "-X main.version=0.1.0" -o bin/KanTick .
# Combined with the test profile:
go build -tags production -ldflags "-X main.profile=test -X main.version=0.1.0" -o bin/KanTick-test .
```

### GitHub release (all packages)

`.github/workflows/release.yml` builds every package on a tag push:

- Windows: `KanTick-v<version>-windows-amd64-installer.exe` (instalador NSIS).
- Debian/Ubuntu: `.deb` for current releases with GTK4 + WebKitGTK 6.0 (built on Ubuntu 24.04).
- Fedora: `kantick-<version>-*.x86_64.rpm`.

To release a new version:

```bash
# 1. Bump info.productVersion in wails.json, build/config.yml info.version and commit
# 2. Tag exactly with a leading v and push the tag
git tag v0.0.1
git push origin v0.0.1
```

The workflow checks that the tag (`v0.0.1`) matches `wails.json`'s `info.productVersion`, then creates
a GitHub Release with all artifacts and generated release notes. Running the workflow manually from
GitHub Actions (`workflow_dispatch`) builds the artifacts without publishing a release.

To point a single run at another directory without rebuilding (PowerShell):

```powershell
$env:TASK_TODO_DATA_DIR = "D:\tmp\kantick-scratch"
.\bin\KanTick-test.exe
```

## Development

See `docs/ARCHITECTURE.md` for layers, UI/state conventions and modal handling.

```bash
# Verificación completa del frontend (check + lint + prettier + tests)
cd frontend && npm run verify

# Run Go tests (with coverage)
go test ./... -cover

# Run frontend tests
cd frontend && npx vitest run

# Frontend coverage
cd frontend && npx vitest run --coverage

# Type-check Svelte (0 errors 0 warnings)
cd frontend && npm run check

# Lint + format
cd frontend && npm run lint
cd frontend && npm run format:check
cd frontend && npx prettier --check src

# Full CI locally
go vet ./... && cd frontend && npm run check && npm run lint && npx vitest run && npm run build
```

## License

MIT. See `LICENSE` for the project license and `THIRD_PARTY_NOTICES.md` for the
third-party components and attributions. Both files are included in the
installers/packages and shown in the app under **Settings → About**.
