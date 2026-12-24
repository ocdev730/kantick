package cli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newIsolatedConfigDir redirects the user config directory (and unsets the
// direct data-dir override) so the test profile resolves to <tmp>/KanTick-test
// without touching the real user profile.
func newIsolatedConfigDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("TASK_TODO_DATA_DIR", "")
	return dir
}

// runProfile runs the CLI with the baked "test" profile (as KanTick-test would)
// and no --data-dir override.
func runProfile(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, Options{
		Version: "0.0.1",
		Profile: "test",
		Stdin:   strings.NewReader(stdin),
		Stdout:  &out,
		Stderr:  &errb,
	})
	return code, out.String(), errb.String()
}

func mustOK(t *testing.T, stdin string, args ...string) map[string]any {
	t.Helper()
	code, out, errb := runProfile(t, stdin, args...)
	if code != 0 {
		t.Fatalf("command %v failed (exit %d): %s", args, code, errb)
	}
	return mustJSON(t, out)
}

func idOf(t *testing.T, m map[string]any, key string) int {
	t.Helper()
	obj, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("missing %q object in %v", key, m)
	}
	id, ok := obj["id"].(float64)
	if !ok {
		t.Fatalf("missing id in %v", obj)
	}
	return int(id)
}

// TestAllActionsInTestEnvironment exercises every command and subcommand in an
// isolated test-profile environment (KanTick-test), covering JSON and text
// outputs, dry-run previews and side effects.
func TestAllActionsInTestEnvironment(t *testing.T) {
	cfgDir := newIsolatedConfigDir(t)

	// --- init -------------------------------------------------------------
	code, out, errb := runProfile(t, "", "init", "--locale", "en", "--json")
	if code != 0 {
		t.Fatalf("init --json failed: %s", errb)
	}
	initM := mustJSON(t, out)
	dataDir, _ := initM["data_dir"].(string)
	if filepath.Base(dataDir) != "KanTick-test" {
		t.Fatalf("test profile resolved to %q, want a KanTick-test directory", dataDir)
	}
	if !strings.HasPrefix(dataDir, cfgDir) {
		t.Fatalf("test profile escaped the isolated config dir: %q (cfg %q)", dataDir, cfgDir)
	}
	prodDir := strings.TrimSuffix(dataDir, "-test")
	if _, err := os.Stat(prodDir); !os.IsNotExist(err) {
		t.Fatalf("production data dir was created while using the test profile: %s", prodDir)
	}
	if cols := initM["columns"].([]any); len(cols) != 3 {
		t.Fatalf("expected 3 default columns, got %d", len(cols))
	}
	// init text output (already initialized).
	code, out, _ = runProfile(t, "", "init", "--locale", "en")
	if code != 0 || !strings.Contains(out, "already initialized") || !strings.Contains(out, "Columns:") {
		t.Fatalf("init text output unexpected (exit %d): %s", code, out)
	}
	// init --dry-run (json and text).
	mustOK(t, "", "init", "--dry-run", "--json")
	code, out, _ = runProfile(t, "", "init", "--dry-run")
	if code != 0 || !strings.Contains(out, "DRY-RUN:") {
		t.Fatalf("init --dry-run text unexpected: %s", out)
	}

	// --- board ------------------------------------------------------------
	boardM := mustOK(t, "", "board", "--json")
	if len(boardM["columns"].([]any)) != 3 {
		t.Fatalf("board columns = %v", boardM["columns"])
	}
	code, out, _ = runProfile(t, "", "board")
	if code != 0 || !strings.Contains(out, "Backlog:") {
		t.Fatalf("board text unexpected: %s", out)
	}

	// --- columns ----------------------------------------------------------
	code, out, _ = runProfile(t, "", "columns", "list")
	if code != 0 || !strings.Contains(out, "ACTIVE_TASKS") {
		t.Fatalf("columns list text unexpected: %s", out)
	}
	mustOK(t, "", "columns", "list", "--json")
	// add: text
	code, out, _ = runProfile(t, "", "columns", "add", "Review", "--color", "#8B5CF6")
	if code != 0 || !strings.Contains(out, "Column created") {
		t.Fatalf("columns add text failed: %s", out)
	}
	// add another via json.
	addM := mustOK(t, "", "columns", "add", "Blocked", "--json")
	blockedID := idOf(t, addM, "column")
	// rename: text (by name, keeps color/sort)
	code, out, _ = runProfile(t, "", "columns", "rename", "Review", "QA")
	if code != 0 || !strings.Contains(out, "Column updated") {
		t.Fatalf("columns rename text failed: %s", out)
	}
	// rename: json
	renameM := mustOK(t, "", "columns", "rename", itoaID(blockedID), "On hold", "--sort-default", "recent", "--json")
	if renameM["column"].(map[string]any)["name"] != "On hold" {
		t.Fatalf("columns rename json = %v", renameM)
	}
	// reorder: text then restore via json.
	allCols := mustOK(t, "", "columns", "list", "--json")["columns"].([]any)
	ids := make([]int, 0, len(allCols))
	totalCols := len(allCols)
	for _, c := range allCols {
		ids = append(ids, int(c.(map[string]any)["id"].(float64)))
	}
	rev := make([]string, 0, len(ids))
	for i := len(ids) - 1; i >= 0; i-- {
		rev = append(rev, itoaID(ids[i]))
	}
	code, out, _ = runProfile(t, "", append([]string{"columns", "reorder"}, rev...)...)
	if code != 0 || !strings.Contains(out, "Columns reordered") {
		t.Fatalf("columns reorder text failed: %s", out)
	}
	fwd := make([]string, 0, 1+len(ids))
	fwd = append(fwd, "columns", "reorder")
	for i := 0; i < totalCols; i++ {
		fwd = append(fwd, itoaID(i+1))
	}
	mustOK(t, "", append(fwd, "--json")...)

	// --- categories -------------------------------------------------------
	code, out, _ = runProfile(t, "", "categories", "list")
	if code != 0 || !strings.Contains(out, "No category") {
		t.Fatalf("categories list text unexpected: %s", out)
	}
	mustOK(t, "", "categories", "list", "--json")
	code, out, _ = runProfile(t, "", "categories", "add", "Backend", "--color", "#3B82F6", "--icon", "x")
	if code != 0 || !strings.Contains(out, "Category created") {
		t.Fatalf("categories add text failed: %s", out)
	}
	docsID := idOf(t, mustOK(t, "", "categories", "add", "Docs", "--json"), "category")
	tempID := idOf(t, mustOK(t, "", "categories", "add", "Temp", "--json"), "category")
	// rename text (by ID; Docs -> Documentation).
	code, out, _ = runProfile(t, "", "categories", "rename", itoaID(docsID), "Documentation")
	if code != 0 || !strings.Contains(out, "Category updated") {
		t.Fatalf("categories rename text failed: %s", out)
	}
	// rename json (by name).
	renCat := mustOK(t, "", "categories", "rename", "Backend", "Backend2", "--color", "#111111", "--icon", "B", "--json")
	if renCat["category"].(map[string]any)["name"] != "Backend2" {
		t.Fatalf("categories rename json = %v", renCat)
	}
	// rm text + json.
	code, out, _ = runProfile(t, "", "categories", "rm", itoaID(tempID), "--yes")
	if code != 0 || !strings.Contains(out, "Category deleted") {
		t.Fatalf("categories rm text failed: %s", out)
	}
	rmCat := mustOK(t, "", "categories", "rm", "Documentation", "--yes", "--json")
	if rmCat["deleted_category"].(map[string]any)["id"] != float64(docsID) {
		t.Fatalf("categories rm json = %v", rmCat)
	}

	// --- task add ---------------------------------------------------------
	// text + plain description.
	code, out, _ = runProfile(t, "", "task", "add", "Task A", "--column", "Pending",
		"--category", "Backend2", "--start", "2026-08-03", "--end", "2026-08-04", "--desc", "Plain text")
	if code != 0 || !strings.Contains(out, "#1 Task A") {
		t.Fatalf("task add text failed: %s", out)
	}
	// md file with an image attachment (json).
	filesDir := filepath.Join(cfgDir, "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pngData, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err := os.WriteFile(filepath.Join(filesDir, "pic.png"), pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(filesDir, "note.md")
	md := "# Plan\n\nSome **bold** text\n\n- [ ] check\n- [x] done\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n\n![pic](pic.png)\n"
	if err := os.WriteFile(mdPath, []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	addB := mustOK(t, "", "task", "add", "Task B", "--column", "In progress", "--desc-file", mdPath, "--json")
	_ = idOf(t, addB, "task")
	if !strings.Contains(addB["task"].(map[string]any)["description"].(string), `/attachments/`) {
		t.Fatalf("task add md did not upload image: %v", addB)
	}
	entries, rerr := os.ReadDir(filepath.Join(dataDir, "attachments"))
	if rerr != nil || len(entries) == 0 {
		t.Fatalf("attachment not stored under test profile: %v %v", entries, rerr)
	}
	// backlog task.
	addC := mustOK(t, "", "task", "add", "Backlog C", "--backlog", "--json")
	_ = idOf(t, addC, "task")
	// plain-text description file.
	txtPath := filepath.Join(filesDir, "plain.txt")
	if err := os.WriteFile(txtPath, []byte("Line <one>\nline two"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runProfile(t, "", "task", "add", "Task D", "--column", "Done", "--desc-file", txtPath)
	if code != 0 || !strings.Contains(out, "Task D") {
		t.Fatalf("task add txt-file text failed: %s", out)
	}
	addD := mustOK(t, "", "task", "add", "Task E", "--column", "Done", "--json")
	_ = idOf(t, addD, "task")

	// --- board with tasks -------------------------------------------------
	boardM = mustOK(t, "", "board", "--json")
	code, out, _ = runProfile(t, "", "board")
	if code != 0 || !strings.Contains(out, "Task A") {
		t.Fatalf("board with tasks text unexpected: %s", out)
	}

	// --- task list (all flags, JSON + text) -------------------------------
	mustOK(t, "", "task", "list", "--json")
	code, out, _ = runProfile(t, "", "task", "list")
	if code != 0 || !strings.Contains(out, "Showing") {
		t.Fatalf("task list text unexpected: %s", out)
	}
	for _, scope := range []string{"board", "backlog", "archived", "all"} {
		mustOK(t, "", "task", "list", "--scope", scope, "--json")
	}
	mustOK(t, "", "task", "list", "--column", "Pending", "--category", "Backend2", "--search", "Task",
		"--from", "2026-08-01", "--to", "2026-08-31", "--sort", "recent", "--json")
	mustOK(t, "", "task", "list", "--sort", "oldest", "--limit", "2", "--json")
	mustOK(t, "", "task", "list", "--sort", "most_hours", "--page", "1", "--page-size", "2", "--json")
	mustOK(t, "", "task", "list", "--sort", "least_hours", "--json")
	// ndjson without --all and with --all.
	code, out, _ = runProfile(t, "", "task", "list", "--ndjson")
	if code != 0 || len(strings.Split(strings.TrimSpace(out), "\n")) < 2 {
		t.Fatalf("task list --ndjson unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "task", "list", "--scope", "all", "--all", "--ndjson")
	if code != 0 || len(strings.Split(strings.TrimSpace(out), "\n")) != 5 {
		t.Fatalf("task list --scope all --all --ndjson unexpected (%d lines): %s", len(strings.Split(strings.TrimSpace(out), "\n")), out)
	}
	mustOK(t, "", "task", "list", "--all", "--json")
	code, out, _ = runProfile(t, "", "task", "list", "--all", "--yes")
	if code != 0 || !strings.Contains(out, "TITLE") {
		t.Fatalf("task list --all --yes text unexpected: %s", out)
	}
	// Empty list text branch.
	code, out, _ = runProfile(t, "", "task", "list", "--scope", "archived")
	if code != 0 || !strings.Contains(out, "0 tasks") {
		t.Fatalf("empty task list text unexpected: %q", out)
	}

	// --- task show --------------------------------------------------------
	code, out, _ = runProfile(t, "", "task", "show", "1")
	if code != 0 || !strings.Contains(out, "Title: Task A") || !strings.Contains(out, "Description:") {
		t.Fatalf("task show text unexpected: %s", out)
	}
	showM := mustOK(t, "", "task", "show", "1", "--json")
	if showM["column_name"] != "Pending" || showM["category_name"] != "Backend2" {
		t.Fatalf("task show json = %v", showM)
	}

	// --- task edit --------------------------------------------------------
	code, out, _ = runProfile(t, "", "task", "edit", "1", "--title", "Task A2", "--start", "2026-08-03", "--end", "2026-08-05")
	if code != 0 || !strings.Contains(out, "#1 updated") {
		t.Fatalf("task edit text failed: %s", out)
	}
	editM := mustOK(t, "", "task", "edit", "1", "--column", "In progress", "--category", "Backend2",
		"--desc", "Edited text", "--json")
	if editM["task"].(map[string]any)["title"] != "Task A2" {
		t.Fatalf("task edit json = %v", editM)
	}
	// edit with md file description.
	mustOK(t, "", "task", "edit", "1", "--desc-file", mdPath, "--json")
	// edit back to column 1 for predictable moves.
	mustOK(t, "", "task", "edit", "1", "--column", "1", "--json")

	// --- task move --------------------------------------------------------
	code, out, _ = runProfile(t, "", "task", "move", "1", "In progress")
	if code != 0 || !strings.Contains(out, "moved to In progress") {
		t.Fatalf("task move text failed: %s", out)
	}
	moveM := mustOK(t, "", "task", "move", "1", "--column", "2", "--pos", "0", "--json")
	if moveM["moved_to"].(map[string]any)["column_id"] != float64(2) {
		t.Fatalf("task move json = %v", moveM)
	}
	code, out, _ = runProfile(t, "", "task", "move", "1", "--right")
	if code != 0 || !strings.Contains(out, "moved to Done") {
		t.Fatalf("task move --right text failed: %s", out)
	}
	mustOK(t, "", "task", "move", "1", "--left", "--json")
	code, out, _ = runProfile(t, "", "task", "move", "1", "--backlog")
	if code != 0 || !strings.Contains(out, "moved to Backlog") {
		t.Fatalf("task move --backlog text failed: %s", out)
	}
	mustOK(t, "", "task", "move", "1", "--column", "Pending", "--json")

	// --- archive / unarchive / duplicate ---------------------------------
	code, out, _ = runProfile(t, "", "task", "archive", "1")
	if code != 0 || !strings.Contains(out, "archived") {
		t.Fatalf("task archive text failed: %s", out)
	}
	mustOK(t, "", "task", "archive", "1", "--json")
	code, out, _ = runProfile(t, "", "task", "list", "--scope", "archived")
	if code != 0 || !strings.Contains(out, "Task A2") {
		t.Fatalf("archived list text unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "task", "unarchive", "1")
	if code != 0 || !strings.Contains(out, "restored") {
		t.Fatalf("task unarchive text failed: %s", out)
	}
	mustOK(t, "", "task", "unarchive", "1", "--json")
	code, out, _ = runProfile(t, "", "task", "duplicate", "1")
	if code != 0 || !strings.Contains(out, "(copy of #1)") {
		t.Fatalf("task duplicate text failed: %s", out)
	}
	dupM := mustOK(t, "", "task", "duplicate", "1", "--json")
	dupID := idOf(t, dupM, "task")
	// log text + json.
	code, out, _ = runProfile(t, "", "task", "log", "1")
	if code != 0 || !strings.Contains(out, "DATE") {
		t.Fatalf("task log text unexpected: %s", out)
	}
	mustOK(t, "", "task", "log", "1", "--limit", "5", "--page", "1", "--json")
	// rm text + json.
	code, out, _ = runProfile(t, "", "task", "rm", itoaID(dupID), "--yes")
	if code != 0 || !strings.Contains(out, "deleted") {
		t.Fatalf("task rm text failed: %s", out)
	}
	dup2 := idOf(t, mustOK(t, "", "task", "duplicate", "1", "--json"), "task")
	rmM := mustOK(t, "", "task", "rm", itoaID(dup2), "--yes", "--json")
	if rmM["deleted_id"] != float64(dup2) {
		t.Fatalf("task rm json = %v", rmM)
	}

	// --- task desc --------------------------------------------------------
	// show: text/md/html/json.
	for _, format := range []string{"md", "text", "html"} {
		code, out, _ = runProfile(t, "", "task", "desc", "show", "1", "--format", format)
		if code != 0 || out == "" {
			t.Fatalf("desc show --format %s failed (exit %d): %s", format, code, out)
		}
	}
	descM := mustOK(t, "", "task", "desc", "show", "1", "--json")
	if !strings.Contains(descM["html"].(string), "<h1>") {
		t.Fatalf("desc show json unexpected: %v", descM)
	}
	// set: md text, txt file, stdin, html force.
	code, out, _ = runProfile(t, "", "task", "desc", "set", "1", "--text", "Hello **world**")
	if code != 0 || !strings.Contains(out, "description updated") {
		t.Fatalf("desc set text failed: %s", out)
	}
	mustOK(t, "", "task", "desc", "set", "1", "--text", "Hello **world**", "--json")
	mustOK(t, "", "task", "desc", "set", "1", "--file", txtPath, "--json")
	mustOK(t, "from stdin **md**", "task", "desc", "set", "1", "--from", "-", "--json")
	htmlRaw := `<p data-pm-type="paragraph">raw <strong>html</strong></p>`
	mustOK(t, "", "task", "desc", "set", "1", "--text", htmlRaw, "--format", "html", "--force", "--json")
	// append/prepend text + json + html.
	code, out, _ = runProfile(t, "", "task", "desc", "append", "1", "--text", "Appended")
	if code != 0 || !strings.Contains(out, "appended") {
		t.Fatalf("desc append text failed: %s", out)
	}
	mustOK(t, "", "task", "desc", "append", "1", "--file", mdPath, "--json")
	mustOK(t, "", "task", "desc", "append", "1", "--text", htmlRaw, "--format", "html", "--force", "--json")
	code, out, _ = runProfile(t, "", "task", "desc", "prepend", "1", "--text", "First")
	if code != 0 || !strings.Contains(out, "prepended") {
		t.Fatalf("desc prepend text failed: %s", out)
	}
	mustOK(t, "", "task", "desc", "prepend", "1", "--text", "First", "--json")
	// clear text + json.
	code, out, _ = runProfile(t, "", "task", "desc", "clear", "1", "--yes")
	if code != 0 || !strings.Contains(out, "cleared") {
		t.Fatalf("desc clear text failed: %s", out)
	}
	code, out, _ = runProfile(t, "", "task", "desc", "show", "1", "--format", "text")
	if code != 0 || !strings.Contains(out, "(no description)") {
		t.Fatalf("desc show empty unexpected: %s", out)
	}
	mustOK(t, "", "task", "desc", "clear", "1", "--yes", "--json")

	// --- time -------------------------------------------------------------
	// 10h on 2026-08-03 across two tasks -> excess day (8h default).
	code, out, _ = runProfile(t, "", "time", "add", "1", "6h", "--date", "2026-08-03")
	if code != 0 || !strings.Contains(out, "time logged") {
		t.Fatalf("time add text failed: %s", out)
	}
	timeM := mustOK(t, "", "time", "add", "2", "4h", "--date", "2026-08-03", "--json")
	if timeM["total_seconds"] != float64(14400) {
		t.Fatalf("time add json = %v", timeM)
	}
	entry1 := int(timeM["entry"].(map[string]any)["id"].(float64))
	entry2 := int(mustOK(t, "", "time", "add", "1", "2h 30m", "--date", "2026-08-04", "--source", "manual", "--json")["entry"].(map[string]any)["id"].(float64))
	// list text + json.
	code, out, _ = runProfile(t, "", "time", "list", "1")
	if code != 0 || !strings.Contains(out, "TOTAL") || !strings.Contains(out, "DURATION") {
		t.Fatalf("time list text unexpected: %s", out)
	}
	mustOK(t, "", "time", "list", "1", "--json")
	// empty time list text branch.
	code, out, _ = runProfile(t, "", "time", "list", "3")
	if code != 0 || !strings.Contains(out, "no entries") {
		t.Fatalf("empty time list text unexpected: %s", out)
	}
	// edit text + json.
	code, out, _ = runProfile(t, "", "time", "edit", itoaID(entry1), "4h", "--date", "2026-08-03")
	if code != 0 || !strings.Contains(out, "Entry #") {
		t.Fatalf("time edit text failed: %s", out)
	}
	mustOK(t, "", "time", "edit", itoaID(entry1), "4h", "--json")
	// rm text + json.
	code, out, _ = runProfile(t, "", "time", "rm", itoaID(entry2), "--yes")
	if code != 0 || !strings.Contains(out, "Time entry #") {
		t.Fatalf("time rm text failed: %s", out)
	}
	// Add an extra entry then remove it with json.
	entry3 := int(mustOK(t, "", "time", "add", "1", "30m", "--date", "2026-08-05", "--json")["entry"].(map[string]any)["id"].(float64))
	mustOK(t, "", "time", "rm", itoaID(entry3), "--yes", "--json")

	// --- metrics ----------------------------------------------------------
	code, out, _ = runProfile(t, "", "metrics", "--from", "2026-08-03", "--to", "2026-08-04")
	if code != 0 || !strings.Contains(out, "Total:") || !strings.Contains(out, "By day:") || !strings.Contains(out, "Excess by day:") {
		t.Fatalf("metrics text unexpected: %s", out)
	}
	metM := mustOK(t, "", "metrics", "--from", "2026-08-03", "--to", "2026-08-04", "--include-backlog", "--json")
	if metM["total_hours"] != float64(10) {
		t.Fatalf("metrics json total = %v", metM["total_hours"])
	}
	// default date range (text) covers the no-flags branch.
	code, _, errb = runProfile(t, "", "metrics")
	if code != 0 {
		t.Fatalf("metrics default range failed: %s", errb)
	}

	// --- alias ------------------------------------------------------------
	code, out, _ = runProfile(t, "", "alias", "set", "wip", "In progress")
	if code != 0 || !strings.Contains(out, "Alias wip") {
		t.Fatalf("alias set text failed: %s", out)
	}
	mustOK(t, "", "alias", "set", "done", "Done", "--json")
	code, out, _ = runProfile(t, "", "alias", "list")
	if code != 0 || !strings.Contains(out, "wip → #2") {
		t.Fatalf("alias list text unexpected: %s", out)
	}
	mustOK(t, "", "alias", "list", "--json")
	code, out, _ = runProfile(t, "", "alias", "rm", "done", "--yes")
	if code != 0 || !strings.Contains(out, "Alias removed") {
		t.Fatalf("alias rm text failed: %s", out)
	}
	mustOK(t, "", "alias", "rm", "wip", "--yes", "--json")
	code, out, _ = runProfile(t, "", "alias", "list")
	if code != 0 || !strings.Contains(out, "(no aliases)") {
		t.Fatalf("alias empty list text unexpected: %s", out)
	}

	// --- settings ---------------------------------------------------------
	code, out, _ = runProfile(t, "", "settings", "get", "hours_per_day")
	if code != 0 || !strings.Contains(out, "hours_per_day=8") {
		t.Fatalf("settings get text unexpected: %s", out)
	}
	mustOK(t, "", "settings", "get", "hours_per_day", "--json")
	code, out, _ = runProfile(t, "", "settings", "set", "hours_per_day", "8")
	if code != 0 || !strings.Contains(out, "hours_per_day=8") {
		t.Fatalf("settings set text unexpected: %s", out)
	}
	mustOK(t, "", "settings", "set", "theme", "dark", "--json")
	code, out, _ = runProfile(t, "", "settings", "list")
	if code != 0 || !strings.Contains(out, "hours_per_day=") {
		t.Fatalf("settings list text unexpected: %s", out)
	}
	mustOK(t, "", "settings", "list", "--json")

	// --- column deletion moves its tasks to the backlog -------------------
	taskInReview := idOf(t, mustOK(t, "", "task", "add", "In Review", "--column", "QA", "--json"), "task")
	code, out, _ = runProfile(t, "", "columns", "rm", "QA", "--yes")
	if code != 0 || !strings.Contains(out, "Column deleted") {
		t.Fatalf("columns rm text failed: %s", out)
	}
	movedTask := mustOK(t, "", "task", "show", itoaID(taskInReview), "--json")
	if movedTask["column_name"] != "Backlog" {
		t.Fatalf("task not moved to backlog after column deletion: %v", movedTask["column_name"])
	}

	// --- dry-run matrix (every write command, JSON + text) ----------------
	dryCmds := [][]string{
		{"init"},
		{"columns", "add", "Dry"},
		{"columns", "rename", "1", "Dry"},
		{"columns", "rm", "5", "--yes"},
		{"columns", "reorder", "1", "2", "3", "5"},
		{"categories", "add", "Dry"},
		{"categories", "rename", "2", "Dry"},
		{"categories", "rm", "2", "--yes"},
		{"task", "add", "Dry"},
		{"task", "edit", "1", "--title", "Dry"},
		{"task", "move", "1", "--column", "2"},
		{"task", "archive", "1"},
		{"task", "unarchive", "1"},
		{"task", "duplicate", "1"},
		{"task", "rm", "1", "--yes"},
		{"task", "desc", "set", "1", "--text", "dry", "--force"},
		{"task", "desc", "append", "1", "--text", "dry"},
		{"task", "desc", "prepend", "1", "--text", "dry"},
		{"task", "desc", "clear", "1", "--yes"},
		{"time", "add", "1", "1h"},
		{"time", "edit", itoaID(entry1), "1h"},
		{"time", "rm", itoaID(entry1), "--yes"},
		{"alias", "set", "dry", "1"},
		{"settings", "set", "hours_per_day", "7"},
	}
	mustOK(t, "", "alias", "set", "dryrm", "1", "--json")
	dryCmds = append(dryCmds, []string{"alias", "rm", "dryrm", "--yes"})
	beforeTasks := mustOK(t, "", "task", "list", "--scope", "all", "--json")["total"]
	beforeSettings := mustOK(t, "", "settings", "get", "hours_per_day", "--json")["value"]
	for _, cmd := range dryCmds {
		argsJSON := append(append([]string{}, cmd...), "--dry-run", "--json")
		m := mustOK(t, "", argsJSON...)
		if m["dry_run"] != true {
			t.Errorf("dry-run %v did not report dry_run: %v", cmd, m)
		}
		// text variant
		argsText := append(append([]string{}, cmd...), "--dry-run")
		code, out, errb := runProfile(t, "", argsText...)
		if code != 0 || !strings.Contains(out, "DRY-RUN") {
			t.Errorf("dry-run text %v failed (exit %d): out=%q err=%q", cmd, code, out, errb)
		}
	}
	if after := mustOK(t, "", "task", "list", "--scope", "all", "--json")["total"]; after != beforeTasks {
		t.Errorf("dry-run changed task count: %v -> %v", beforeTasks, after)
	}
	if after := mustOK(t, "", "settings", "get", "hours_per_day", "--json")["value"]; after != beforeSettings {
		t.Errorf("dry-run changed setting: %v -> %v", beforeSettings, after)
	}
	mustOK(t, "", "alias", "rm", "dryrm", "--yes", "--json")

	// --- completion / version / schema / help -----------------------------
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		code, out, errb := runProfile(t, "", "completion", shell)
		if code != 0 || out == "" {
			t.Fatalf("completion %s failed (exit %d): %s", shell, code, errb)
		}
	}
	completionM := mustOK(t, "", "completion", "bash", "--json")
	if completionM["shell"] != "bash" {
		t.Fatalf("completion json = %v", completionM)
	}
	code, out, _ = runProfile(t, "", "version")
	if code != 0 || !strings.Contains(out, "0.0.1") {
		t.Fatalf("version text unexpected: %s", out)
	}
	mustOK(t, "", "version", "--json")
	code, out, _ = runProfile(t, "", "--version")
	if code != 0 || !strings.Contains(out, "0.0.1") {
		t.Fatalf("--version unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "schema")
	var schemaDoc map[string]any
	if code != 0 || json.Unmarshal([]byte(out), &schemaDoc) != nil || schemaDoc["schema_version"] != float64(1) {
		t.Fatalf("schema output invalid (exit %d): %s", code, out)
	}
	code, out, _ = runProfile(t, "", "help", "task", "move")
	if code != 0 || !strings.Contains(out, "EXAMPLES") || !strings.Contains(out, "Global flags are available") {
		t.Fatalf("help task move text unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "help", "--json")
	if code != 0 || !strings.Contains(out, "schema_version") {
		t.Fatalf("help --json unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "help", "task", "move", "--json")
	if code != 0 || !strings.Contains(out, `"command": "task move"`) {
		t.Fatalf("help task move --json unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "help", "--brief")
	if code != 0 || !strings.Contains(out, "agent guide") {
		t.Fatalf("help --brief unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "help")
	if code != 0 || !strings.Contains(out, "USAGE") {
		t.Fatalf("help unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "task", "move", "--help")
	if code != 0 || !strings.Contains(out, "EXAMPLES") {
		t.Fatalf("command --help unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "task", "move", "--help", "--json")
	if code != 0 || !strings.Contains(out, `"command": "task move"`) {
		t.Fatalf("command --help --json unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "--help")
	if code != 0 || !strings.Contains(out, "COMMANDS") {
		t.Fatalf("root --help unexpected: %s", out)
	}
	code, out, _ = runProfile(t, "", "--brief")
	if code != 0 || !strings.Contains(out, "agent guide") {
		t.Fatalf("root --brief unexpected: %s", out)
	}
	// Global flags accepted before the command and no-op output flags.
	mustOK(t, "", "--json", "--profile", "test", "--quiet", "--no-color", "board")

	// --- error contract (non-interactive) ---------------------------------
	errCases := []struct {
		args []string
		code string
		exit int
	}{
		{[]string{"task", "show", "999", "--json"}, "NOT_FOUND", 2},
		{[]string{"task", "add", "", "--json"}, "TASK_TITLE_REQUIRED", 1},
		{[]string{"task", "add", "X", "--column", "999", "--json"}, "COLUMN_NOT_FOUND", 2},
		{[]string{"task", "move", "1", "--json"}, "DESTINATION_REQUIRED", 1},
		{[]string{"task", "move", "1", "--left", "--right", "--json"}, "CONFLICTING_FLAGS", 1},
		{[]string{"task", "rm", "1", "--json"}, "CONFIRMATION_REQUIRED", 1},
		{[]string{"task", "desc", "set", "1", "--json"}, "INPUT_REQUIRED", 1},
		{[]string{"task", "desc", "set", "1", "--text", "<script>x</script>", "--format", "html", "--json"}, "FORCE_REQUIRED", 1},
		{[]string{"task", "desc", "set", "1", "--text", "<script>x</script>", "--format", "html", "--force", "--json"}, "INVALID_HTML", 1},
		{[]string{"task", "list", "--limit", "201", "--json"}, "LIMIT_TOO_LARGE", 1},
		{[]string{"time", "add", "1", "2x", "--json"}, "DURATION_TOKEN_INVALID", 1},
		{[]string{"time", "rm", "999", "--yes", "--json"}, "NOT_FOUND", 2},
		{[]string{"columns", "rm", "2", "--json"}, "CONFIRMATION_REQUIRED", 1},
		{[]string{"categories", "rm", "2", "--json"}, "CONFIRMATION_REQUIRED", 1},
		{[]string{"settings", "set", "hours_per_day", "0", "--json"}, "HOURS_PER_DAY_INVALID", 1},
		{[]string{"nope", "--json"}, "UNKNOWN_COMMAND", 1},
		{[]string{"board", "--nope", "--json"}, "UNKNOWN_FLAG", 1},
		{[]string{"task", "list", "--scope", "bogus", "--json"}, "INVALID_ARGUMENT", 1},
		{[]string{"completion", "tcsh", "--json"}, "INVALID_ARGUMENT", 1},
		{[]string{"help", "nope", "--json"}, "UNKNOWN_COMMAND", 1},
	}
	for _, tc := range errCases {
		code, _, errb := runProfile(t, "", tc.args...)
		if code != tc.exit {
			t.Errorf("error case %v: exit %d, want %d (stderr=%s)", tc.args, code, tc.exit, errb)
			continue
		}
		m := mustJSON(t, errb)
		e, _ := m["error"].(map[string]any)
		if e == nil || e["code"] != tc.code {
			t.Errorf("error case %v: code %v, want %s (stderr=%s)", tc.args, e["code"], tc.code, errb)
		}
	}
}

func itoaID(id int) string {
	if id == 0 {
		return "0"
	}
	neg := id < 0
	if neg {
		id = -id
	}
	var buf [20]byte
	pos := len(buf)
	for id > 0 {
		pos--
		buf[pos] = byte('0' + id%10)
		id /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
