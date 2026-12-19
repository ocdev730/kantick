# Third-Party Notices

KanTick is distributed under the MIT License in `LICENSE`. This file lists the
third-party components included in KanTick builds, installers and packages, with
their copyright and license notices. MIT-licensed components are covered by the
MIT permission notice in `LICENSE` together with the copyright lines below.

## Vendored source code

- **go-webview2** (`third_party/go-webview2`, modified locally in `pkg/edge/chromium.go`)
  - Copyright (c) 2020 John Chadwick
  - Portions Copyright (c) 2017 Serge Zaitsev
  - `webviewloader` under ISC: Copyright (c) 2020 John Chadwick, Copyright (c) 2022 Wails Project Developers
  - License: MIT (`third_party/go-webview2/LICENSE`) and ISC (`third_party/go-webview2/webviewloader/LICENSE`)
## Bundled frontend libraries

- **Chart.js** — Copyright (c) 2014-2024 Chart.js Contributors — MIT
- **date-fns** — Copyright (c) 2021 Sasha Koss and Lesha Koss — MIT
- **DOMPurify** — Copyright (c) Cure53 and other contributors — Apache-2.0 (dual-licensed MPL-2.0 OR Apache-2.0; used under Apache-2.0)
- **emojibase / emojibase-data** — Copyright (c) 2017-2019 Miles Johnson — MIT
- **country-flag-emoji-polyfill** — Copyright (c) 2022 TalkJS — MIT
- **Svelte runtime** — Copyright (c) 2016-2026 Svelte Contributors — MIT
- **speed-highlight.js** (syntax highlighter bundled into the rich text editor) — CC0-1.0

### Twemoji Country Flags font

The bundled `TwemojiCountryFlags.woff2` font (from
`country-flag-emoji-polyfill`) contains emoji artwork from
[Twemoji](https://twitter.github.io/twemoji), used and redistributed under the
[Creative Commons Attribution 4.0 International (CC BY 4.0)](https://creativecommons.org/licenses/by/4.0/)
license. No changes were made to the font artwork.

## Go modules linked into the executable

The Go binary is built from the modules recorded in `go.mod` / `go.sum` and
includes their respective license notices. Principal dependencies:

- **Wails v2** (`github.com/wailsapp/wails/v2`) — MIT
- **modernc.org/sqlite** — BSD-3-Clause
- **golang.org/x/\*** modules — BSD-3-Clause
- **google/uuid**, **gorilla/websocket**, **pkg/browser**, **pkg/errors** — BSD-2/3-Clause
- **go-ole**, **samber/lo**, **echo**, **mimetype**, **go-humanize**, **go-colorable**, **go-isatty**, **rivo/uniseg**, **valyala/\*** — MIT
- **go-toast** — Unlicense OR MIT
- **godbus/dbus** — BSD-2-Clause

License texts for these modules are available in the Go module cache and at
their respective upstream repositories. The vendored modules listed above also
ship their license files in `third_party/`. Modules used only for build-time or
test tooling (for example `github.com/hashicorp/golang-lru/v2`, MPL-2.0) are
not linked into the distributed executable.
