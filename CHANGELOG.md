# Changelog

All notable changes to KanTick are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Multi-agent task ownership**: free-form `assignee` field on tasks (trimmed,
  case-insensitive, stored uppercase; empty = unassigned). External agents and
  humans self-identify without any assignee registry/ABM.
- **Atomic task claiming**: `kantick task claim ID --actor NAME` assigns an
  unassigned task in a single conditional `UPDATE`; it is idempotent for the same
  actor and fails with `TASK_CLAIMED` when another actor owns it.
- **Release and recovery**: `kantick task release ID --actor NAME` (only the
  current holder) and `kantick task release ID --actor NAME --force` (admin
  recovery for a dead worker, overrides the holder).
- **Next free task**: `kantick task next [--column C ...] --actor NAME` atomically
  claims the first free board task ordered by column then task position. Returns
  `task: null` when nothing is free; skips backlog and archived tasks; supports
  `--dry-run`.
- **Admin assignment**: `kantick task assign ID NAME` and
  `kantick task unassign ID` to pre-assign, override or clear an assignee
  (free-form names, overrides the current holder).
- **Audit trail with actor**: every `task_changes` entry records `actor`
  (`--actor` global CLI flag, default `cli`; GUI edits stay empty) and new change
  types `claim`, `release`, `assign` and `unassign` are shown in the task history
  panel next to the actor.
- **CLI filters and payload fixes**: `kantick task list --assignee NAME|none`
  (case-insensitive) and `--unassigned`; `task list --json` now includes
  `column_name` for each task.
- **Auto-refresh from writes**: successful CLI write commands notify a running
  KanTick window through the refresh channel (best-effort: ignored when the app
  is closed, skipped with `--dry-run`; reads do not trigger it).
- **UI assignee support**: assignee badge on task cards, read-only assignee field
  in the task modal, and an assignee filter (All / Unassigned / names derived from
  tasks via `GetAssignees`) in the board and backlog filter bars.
- **Live task modal refresh**: when an external refresh arrives while the task
  modal is open, its task data and the active History/Time tab are reloaded in
  place without closing the modal; unsaved edits are preserved.
- **Extended CLI agent guide**: `kantick help --brief` documents ownership rules,
  assign/unassign, filters and a complete external worker loop.
- **Tests**: database and CLI coverage for claim/release/assign/unassign/next,
  a 34-combination edge-case matrix, a three-actor multi-iteration workflow test,
  real multi-process concurrency checks, frontend assignee filter test and open
  modal refresh test.
- CI: release workflow updated to Node 24 actions and skips the Go cache in the
  RPM job.

### Changed

- Database migration v3 adds `tasks.assignee`, `task_changes.actor` and the
  `idx_tasks_assignee` index in a single migration.
- Regular task edits, moves, description appends, time entries, archiving and
  column/category deletions preserve the assignee; duplicated tasks start
  unassigned.
- `kantick task list` text output includes an `ASSIGNEE` column and `task show`
  prints the assignee.
- Task history labels include Assigned / Unassigned / Claimed / Released and show
  the acting identity next to each entry.

### Fixed

- An open task modal no longer shows stale task data or stale history after an
  external CLI change; it refreshes in place while keeping the modal open.

## [0.0.2] - 2026-12-26

### Added

- **Top-menu import/export + in-place refresh**: header transfer menu with export
  and import dialogs; views and settings refresh in place by diffing unchanged
  data; smoother initial load with a delayed skeleton pulse and theme bootstrap.
- **App bindings for active-task ZIPs**: `ListActiveTasks`, `ExportTasks` and
  `ImportTasksZip` bindings, with TypeScript bindings regenerated for the
  transfer package.
- **Offline CLI**: new `board`, `task`, `time` and `transfer` commands reusing
  services and SQLite, isolated `--profile`/`--data-dir` environments,
  Markdown/HTML rich text, aliases, pagination, a JSON contract, a local refresh
  channel and ZIP export/import of active tasks.
- **Virtualized export picker**: export picker now uses lightweight ID+title
  summaries ordered by most recent update; only visible rows are rendered and
  the left list defaults to the 20 most recent tasks; task and icon searches are
  debounced by 250 ms, with dialog tests added.
- **Table editing UI**: tables inserted via dialog and edited from a floating
  toolbar; vendored `text-rich-editor` bumped to 0.3.0; toolbar locks block
  actions inside cells and paste normalizes tables.
- **Release artifacts**: `KanTick-v0.0.2-windows-amd64-installer.exe`,
  `kantick_0.0.2_amd64.deb` and `kantick-0.0.2-1.fc45.x86_64.rpm`.

### Changed

- Editor table toolbar actions grouped into menus: row, column and merge actions
  moved into dropdown menus, the width selector collapsed into a dropdown showing
  the current value, and table align/delete moved into an overflow menu.

### Fixed

- **Duplicate hard breaks**: vendored `text-rich-editor-ts` 0.3.1 with void-tag
  serialization; hard breaks inside paragraphs and table cells are covered by
  tests (no longer duplicated on save and reopen).
- **Linux icon**: GTK4 Wayland uses the `GtkApplication` id as the window
  `app_id`; desktop entry and icons renamed to `com.kantick.app`, with RPM, DEB,
  nfpm, AppImage and docs references updated.

### Housekeeping

- Ignore the frontend `package.json` md5 stamp.

## [0.0.1] - 2026-12-22

### Added

- **Kanban Board** — drag and drop between columns and task reordering.
- **Backlog & Archive** — search, filters, pagination, sorting and restore of
  archived tasks.
- **Rich document editor** — headings, quotes, code blocks, links,
  bold/italic/code, bullet/ordered/checklists, local or URL images and
  full-screen document mode.
- **Time Tracking** — hours per task, daily averages, excess warnings and a
  stopwatch in document view.
- **Metrics Dashboard** — bar/pie charts, top 5 tasks and excess analysis.
- **Configurable Columns & Categories**.
- **Audit Log** per task.
- **Themes** — system/light/dark plus 12 color palettes.
- **Languages** — Español, English and Português.
- **Keyboard shortcuts** — `Ctrl+N`, `Ctrl+K`, `Ctrl+S`, `Esc`.
- **Local SQLite storage** — `app.db` plus attachments.