package cli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"task-todo/internal/refresh"
)

func runCLI(t *testing.T, dir, stdin string, args ...string) (int, string, string) {
	t.Helper()
	full := append([]string{"--data-dir", dir}, args...)
	var out, errb bytes.Buffer
	code := Run(full, Options{
		Version: "0.0.1",
		Stdin:   strings.NewReader(stdin),
		Stdout:  &out,
		Stderr:  &errb,
	})
	return code, out.String(), errb.String()
}

func mustJSON(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("invalid JSON output: %v\nraw: %s", err, s)
	}
	return m
}

func expectErr(t *testing.T, code int, stderr string, wantExit int, wantCode string) {
	t.Helper()
	if code != wantExit {
		t.Errorf("exit code = %d, want %d (stderr=%s)", code, wantExit, stderr)
	}
	m := mustJSON(t, stderr)
	if m["ok"] != false {
		t.Errorf("error JSON ok = %v, want false", m["ok"])
	}
	e, _ := m["error"].(map[string]any)
	if e == nil {
		t.Fatalf("missing error object: %s", stderr)
	}
	if e["code"] != wantCode {
		t.Errorf("error code = %v, want %s (message=%v)", e["code"], wantCode, e["message"])
	}
}

func TestHelpContract(t *testing.T) {
	code, out, errb := runCLI(t, t.TempDir(), "", "help", "--json")
	if code != 0 {
		t.Fatalf("help --json exit %d: %s", code, errb)
	}
	doc := mustJSON(t, out)
	if doc["schema_version"] != float64(1) {
		t.Errorf("schema_version = %v", doc["schema_version"])
	}
	cmds, ok := doc["commands"].(map[string]any)
	if !ok {
		t.Fatalf("missing commands object")
	}
	var leaves []string
	var walk func(prefix string, node map[string]any)
	walk = func(prefix string, node map[string]any) {
		subs, _ := node["subcommands"].(map[string]any)
		if len(subs) == 0 {
			leaves = append(leaves, prefix)
			if s, _ := node["summary"].(string); s == "" {
				t.Errorf("command %q has no summary", prefix)
			}
			if s, _ := node["synopsis"].(string); s == "" {
				t.Errorf("command %q has no synopsis", prefix)
			}
			ex, _ := node["examples"].([]any)
			if len(ex) == 0 {
				t.Errorf("command %q has no examples", prefix)
			}
			flags, _ := node["flags"].([]any)
			for _, f := range flags {
				fm := f.(map[string]any)
				if fm["description"] == "" {
					t.Errorf("command %q has flag without description: %v", prefix, fm)
				}
			}
			return
		}
		for name, sub := range subs {
			walk(prefix+" "+name, sub.(map[string]any))
		}
	}
	for name, node := range cmds {
		walk(name, node.(map[string]any))
	}
	leafSet := map[string]bool{}
	for _, l := range leaves {
		leafSet[l] = true
	}
	for path := range handlers {
		if !leafSet[path] {
			t.Errorf("handler %q is not in the help registry", path)
		}
	}
	for path := range leafSet {
		if _, ok := handlers[path]; !ok {
			t.Errorf("command %q in the registry has no handler", path)
		}
	}

	// Root help and brief card must mention all top-level commands.
	code, rootHelp, _ := runCLI(t, t.TempDir(), "", "--help")
	if code != 0 {
		t.Fatalf("--help exit %d", code)
	}
	for name := range cmds {
		if !strings.Contains(rootHelp, name) {
			t.Errorf("root help missing command %q", name)
		}
	}
	if !strings.Contains(rootHelp, "help --json") {
		t.Error("root help should mention the JSON contract")
	}
	code, brief, _ := runCLI(t, t.TempDir(), "", "help", "--brief")
	if code != 0 || !strings.Contains(brief, "COLUMN_NOT_FOUND") || !strings.Contains(brief, "--json") {
		t.Errorf("unexpected brief card (exit %d)", code)
	}

	// Per-command contract.
	code, out, _ = runCLI(t, t.TempDir(), "", "help", "task", "move", "--json")
	if code != 0 {
		t.Fatalf("help task move --json exit %d", code)
	}
	sub := mustJSON(t, out)
	if sub["command"] != "task move" {
		t.Errorf("command = %v", sub["command"])
	}
	if _, ok := sub["definition"].(map[string]any); !ok {
		t.Error("missing definition in per-command contract")
	}
	code, human, _ := runCLI(t, t.TempDir(), "", "help", "task", "move")
	if code != 0 || !strings.Contains(human, "EXAMPLES") || !strings.Contains(human, "task move") {
		t.Errorf("unexpected human command help: %s", human)
	}
}

func TestFullWorkflow(t *testing.T) {
	dir := t.TempDir()

	// Uninitialized DB → exit 3 + JSON error.
	code, _, errb := runCLI(t, dir, "", "board", "--json")
	expectErr(t, code, errb, 3, "DB_NOT_INITIALIZED")

	// init + idempotency
	code, out, errb := runCLI(t, dir, "", "init", "--locale", "es", "--json")
	if code != 0 {
		t.Fatalf("init: %d %s", code, errb)
	}
	m := mustJSON(t, out)
	if m["already_initialized"] != false {
		t.Errorf("already_initialized = %v", m["already_initialized"])
	}
	cols := m["columns"].([]any)
	if len(cols) != 3 {
		t.Fatalf("expected 3 default columns, got %d", len(cols))
	}
	names := []string{}
	for _, c := range cols {
		names = append(names, c.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "Pendiente,En curso,Hecho" {
		t.Errorf("default columns = %v", names)
	}
	code, out, _ = runCLI(t, dir, "", "init", "--locale", "es", "--json")
	if code != 0 || mustJSON(t, out)["already_initialized"] != true {
		t.Errorf("init should be idempotent: %s", out)
	}

	// Board map with column IDs.
	code, out, _ = runCLI(t, dir, "", "board", "--json")
	if code != 0 {
		t.Fatalf("board exit %d", code)
	}
	board := mustJSON(t, out)
	if len(board["columns"].([]any)) != 3 {
		t.Errorf("board columns = %v", board["columns"])
	}

	// Categories
	code, out, _ = runCLI(t, dir, "", "categories", "add", "Backend", "--color", "#3B82F6", "--icon", "x", "--json")
	if code != 0 {
		t.Fatalf("categories add exit %d", code)
	}
	if mustJSON(t, out)["category"].(map[string]any)["id"] != float64(2) {
		t.Errorf("category = %s", out)
	}

	// Task add + validations
	code, out, errb = runCLI(t, dir, "", "task", "add", "Preparar release 0.0.1", "--column", "1",
		"--start", "2026-08-03", "--end", "2026-08-04", "--json")
	if code != 0 {
		t.Fatalf("task add 1: %d %s", code, errb)
	}
	task1 := mustJSON(t, out)["task"].(map[string]any)
	if task1["id"] != float64(1) || task1["column_name"] != "Pendiente" {
		t.Errorf("task1 = %v", task1)
	}
	code, out, _ = runCLI(t, dir, "", "task", "add", "Corregir exportación CSV", "--column", "En curso",
		"--category", "Backend", "--start", "2026-08-03", "--end", "2026-08-03",
		"--desc", "Fallo en cabeceras", "--json")
	if code != 0 {
		t.Fatalf("task add 2 exit %d", code)
	}
	task2 := mustJSON(t, out)["task"].(map[string]any)
	if task2["id"] != float64(2) || task2["category_name"] != "Backend" {
		t.Errorf("task2 = %v", task2)
	}
	if !strings.Contains(task2["description"].(string), "Fallo en cabeceras") {
		t.Errorf("description = %v", task2["description"])
	}
	code, out, _ = runCLI(t, dir, "", "task", "add", "Documentar CLI", "--backlog", "--json")
	if code != 0 {
		t.Fatalf("task add backlog exit %d", code)
	}
	task3 := mustJSON(t, out)["task"].(map[string]any)
	if task3["id"] != float64(3) || task3["column_name"] != "Backlog" {
		t.Errorf("task3 = %v", task3)
	}
	if _, has := task3["column_id"]; has {
		t.Errorf("backlog task should not have column_id: %v", task3["column_id"])
	}

	code, _, errb = runCLI(t, dir, "", "task", "add", "", "--json")
	expectErr(t, code, errb, 1, "TASK_TITLE_REQUIRED")
	code, _, errb = runCLI(t, dir, "", "task", "add", "X", "--column", "99", "--json")
	expectErr(t, code, errb, 2, "COLUMN_NOT_FOUND")
	code, _, errb = runCLI(t, dir, "", "task", "add", "X", "--start", "2026-08-05", "--end", "2026-08-01", "--json")
	expectErr(t, code, errb, 1, "TASK_DATES_INVERTED")

	// List scopes, search, pagination envelope
	code, out, _ = runCLI(t, dir, "", "task", "list", "--scope", "board", "--json")
	lm := mustJSON(t, out)
	if lm["total"] != float64(2) || len(lm["tasks"].([]any)) != 2 || lm["has_more"] != false {
		t.Errorf("board list = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--scope", "backlog", "--json")
	if mustJSON(t, out)["total"] != float64(1) {
		t.Errorf("backlog list = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--search", "cabeceras", "--json")
	if mustJSON(t, out)["total"] != float64(1) {
		t.Errorf("search list = %s", out)
	}
	// Search must ignore HTML tags.
	code, out, _ = runCLI(t, dir, "", "task", "list", "--search", "paragraph", "--json")
	if mustJSON(t, out)["total"] != float64(0) {
		t.Errorf("search by tag matched: %s", out)
	}

	// Move by name, relative, backlog, pos
	code, out, _ = runCLI(t, dir, "", "task", "move", "1", "En curso", "--json")
	if code != 0 {
		t.Fatalf("move by name: %s", out)
	}
	if mustJSON(t, out)["moved_to"].(map[string]any)["column_id"] != float64(2) {
		t.Errorf("move by name = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "move", "1", "--right", "--json")
	if code != 0 || mustJSON(t, out)["moved_to"].(map[string]any)["column_id"] != float64(3) {
		t.Errorf("move right = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "task", "move", "1", "--right", "--json")
	expectErr(t, code, errb, 1, "EDGE_COLUMN")
	code, out, _ = runCLI(t, dir, "", "task", "move", "1", "--left", "--json")
	if code != 0 || mustJSON(t, out)["moved_to"].(map[string]any)["column_id"] != float64(2) {
		t.Errorf("move left = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "move", "1", "--backlog", "--json")
	if code != 0 || mustJSON(t, out)["task"].(map[string]any)["column_name"] != "Backlog" {
		t.Errorf("move backlog = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "move", "1", "--column", "1", "--pos", "0", "--json")
	if code != 0 || mustJSON(t, out)["moved_to"].(map[string]any)["position"] != float64(0) {
		t.Errorf("move pos 0 = %s", out)
	}
	// Dry-run move must not change anything.
	code, out, _ = runCLI(t, dir, "", "task", "move", "1", "--column", "3", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Errorf("dry-run move = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "show", "1", "--json")
	if mustJSON(t, out)["column_id"] != float64(1) {
		t.Errorf("dry-run move changed the task: %s", out)
	}

	// Edit
	code, out, _ = runCLI(t, dir, "", "task", "edit", "1", "--title", "Preparar release", "--end", "2026-08-05", "--json")
	if code != 0 || mustJSON(t, out)["task"].(map[string]any)["title"] != "Preparar release" {
		t.Errorf("edit = %s", out)
	}

	// Duplicate, archive, unarchive, rm
	code, out, _ = runCLI(t, dir, "", "task", "duplicate", "1", "--json")
	if code != 0 {
		t.Fatalf("duplicate exit %d", code)
	}
	dup := mustJSON(t, out)["task"].(map[string]any)
	if dup["id"] == float64(1) {
		t.Errorf("duplicate id = %v", dup["id"])
	}
	dupID := int(dup["id"].(float64))
	code, out, _ = runCLI(t, dir, "", "task", "archive", "1", "--json")
	if code != 0 || mustJSON(t, out)["task"].(map[string]any)["archived"] != true {
		t.Errorf("archive = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--scope", "archived", "--json")
	if mustJSON(t, out)["total"] != float64(1) {
		t.Errorf("archived list = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "unarchive", "1", "--json")
	if code != 0 || mustJSON(t, out)["task"].(map[string]any)["archived"] != false {
		t.Errorf("unarchive = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "log", "1", "--limit", "3", "--json")
	if code != 0 || len(mustJSON(t, out)["changes"].([]any)) == 0 {
		t.Errorf("log = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "task", "rm", "1", "--json")
	expectErr(t, code, errb, 1, "CONFIRMATION_REQUIRED")
	code, out, _ = runCLI(t, dir, "", "task", "rm", strconv.Itoa(dupID), "--yes", "--json")
	if code != 0 || mustJSON(t, out)["deleted_id"] != float64(dupID) {
		t.Errorf("rm = %s", out)
	}

	// Dry-run add does not create tasks.
	code, out, _ = runCLI(t, dir, "", "task", "add", "No crear", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Errorf("dry-run add = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--scope", "board", "--json")
	if mustJSON(t, out)["total"] != float64(2) {
		t.Errorf("dry-run add created a task: %s", out)
	}

	// Time tracking + metrics.
	code, out, _ = runCLI(t, dir, "", "time", "add", "1", "4h", "--date", "2026-08-03", "--json")
	if code != 0 || mustJSON(t, out)["total_seconds"] != float64(14400) {
		t.Errorf("time add 1 = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "time", "add", "1", "1.5h 30m", "--date", "2026-08-04", "--json")
	if code != 0 || mustJSON(t, out)["total_seconds"] != float64(21600) {
		t.Errorf("time add 2 = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "time", "add", "2", "6h", "--date", "2026-08-03", "--json")
	if code != 0 {
		t.Fatalf("time add 3 exit %d", code)
	}
	code, _, errb = runCLI(t, dir, "", "time", "add", "1", "2x", "--json")
	expectErr(t, code, errb, 1, "DURATION_TOKEN_INVALID")
	code, _, errb = runCLI(t, dir, "", "time", "add", "1", "", "--json")
	expectErr(t, code, errb, 1, "DURATION_EMPTY")
	code, _, errb = runCLI(t, dir, "", "time", "add", "99", "1h", "--json")
	expectErr(t, code, errb, 2, "NOT_FOUND")

	code, out, _ = runCLI(t, dir, "", "time", "list", "1", "--json")
	if mustJSON(t, out)["total_seconds"] != float64(21600) || len(mustJSON(t, out)["entries"].([]any)) != 2 {
		t.Errorf("time list = %s", out)
	}

	code, out, _ = runCLI(t, dir, "", "metrics", "--from", "2026-08-03", "--to", "2026-08-04", "--json")
	if code != 0 {
		t.Fatalf("metrics exit %d", code)
	}
	met := mustJSON(t, out)
	if met["total_hours"] != float64(12) {
		t.Errorf("total_hours = %v", met["total_hours"])
	}
	daily := met["daily_breakdown"].([]any)
	if len(daily) != 2 {
		t.Errorf("daily_breakdown = %v", daily)
	}
	excessDays := met["excess_days"].([]any)
	if len(excessDays) != 1 || excessDays[0].(map[string]any)["date"] != "2026-08-03" ||
		excessDays[0].(map[string]any)["excess_hours"] != float64(2) {
		t.Errorf("excess_days = %v", excessDays)
	}
	if len(met["excess_tasks"].([]any)) != 0 {
		t.Errorf("excess_tasks = %v", met["excess_tasks"])
	}
	if len(met["top_5"].([]any)) != 2 {
		t.Errorf("top_5 = %v", met["top_5"])
	}
	code, _, errb = runCLI(t, dir, "", "metrics", "--from", "2026-08-05", "--to", "2026-08-01", "--json")
	expectErr(t, code, errb, 1, "DATE_RANGE_INVALID")

	// Time edit / rm.
	code, out, _ = runCLI(t, dir, "", "time", "edit", "1", "3h", "--json")
	if code != 0 || mustJSON(t, out)["entry"].(map[string]any)["seconds"] != float64(10800) {
		t.Errorf("time edit = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "time", "rm", "1", "--json")
	expectErr(t, code, errb, 1, "CONFIRMATION_REQUIRED")
	code, out, _ = runCLI(t, dir, "", "time", "rm", "1", "--yes", "--json")
	if code != 0 || mustJSON(t, out)["deleted_id"] != float64(1) {
		t.Errorf("time rm = %s", out)
	}

	// Settings.
	code, out, _ = runCLI(t, dir, "", "settings", "get", "hours_per_day", "--json")
	if code != 0 || mustJSON(t, out)["value"] != "8" {
		t.Errorf("settings default = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "settings", "set", "hours_per_day", "6", "--json")
	if code != 0 || mustJSON(t, out)["value"] != "6" {
		t.Errorf("settings set = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "settings", "set", "hours_per_day", "0", "--json")
	expectErr(t, code, errb, 1, "HOURS_PER_DAY_INVALID")
}

func TestPaginationAndAll(t *testing.T) {
	dir := t.TempDir()
	if code, _, errb := runCLI(t, dir, "", "init", "--locale", "en", "--json"); code != 0 {
		t.Fatalf("init: %s", errb)
	}
	for i := 0; i < 7; i++ {
		if code, _, errb := runCLI(t, dir, "", "task", "add", "Task", "--column", "1", "--json"); code != 0 {
			t.Fatalf("add %d: %s", i, errb)
		}
	}
	code, out, _ := runCLI(t, dir, "", "task", "list", "--limit", "3", "--json")
	if code != 0 {
		t.Fatalf("limit 3 exit %d", code)
	}
	p1 := mustJSON(t, out)
	if p1["total"] != float64(7) || len(p1["tasks"].([]any)) != 3 || p1["page"] != float64(1) ||
		p1["page_size"] != float64(3) || p1["has_more"] != true {
		t.Errorf("page 1 = %v", p1)
	}
	seen := map[float64]bool{}
	for _, it := range p1["tasks"].([]any) {
		seen[it.(map[string]any)["id"].(float64)] = true
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--page", "2", "--page-size", "3", "--json")
	p2 := mustJSON(t, out)
	if code != 0 || len(p2["tasks"].([]any)) != 3 || p2["page"] != float64(2) {
		t.Errorf("page 2 = %v", p2)
	}
	for _, it := range p2["tasks"].([]any) {
		id := it.(map[string]any)["id"].(float64)
		if seen[id] {
			t.Errorf("task %v repeated across pages", id)
		}
		seen[id] = true
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--page", "3", "--page-size", "3", "--json")
	p3 := mustJSON(t, out)
	if code != 0 || len(p3["tasks"].([]any)) != 1 || p3["has_more"] != false {
		t.Errorf("page 3 = %v", p3)
	}

	code, _, errb := runCLI(t, dir, "", "task", "list", "--limit", "201", "--json")
	expectErr(t, code, errb, 1, "LIMIT_TOO_LARGE")
	code, _, errb = runCLI(t, dir, "", "task", "list", "--page-size", "201", "--json")
	expectErr(t, code, errb, 1, "LIMIT_TOO_LARGE")
	code, _, errb = runCLI(t, dir, "", "task", "list", "--limit", "5", "--page", "2", "--json")
	expectErr(t, code, errb, 1, "CONFLICTING_FLAGS")

	// --all requires machine output (or --yes).
	code, _, errb = runCLI(t, dir, "", "task", "list", "--all")
	if code != 1 || !strings.Contains(errb, "--json") {
		t.Errorf("--all without machine output: code=%d stderr=%s", code, errb)
	}

	code, out, _ = runCLI(t, dir, "", "task", "list", "--all", "--ndjson")
	if code != 0 {
		t.Fatalf("--all --ndjson exit %d", code)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 7 {
		t.Errorf("ndjson lines = %d, want 7", len(lines))
	}
	for _, l := range lines {
		m := mustJSON(t, l)
		if _, ok := m["id"]; !ok {
			t.Errorf("ndjson line is not a task: %s", l)
		}
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--all", "--json")
	all := mustJSON(t, out)
	if code != 0 || all["total"] != float64(7) || len(all["tasks"].([]any)) != 7 {
		t.Errorf("--all --json = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--limit", "2", "--ndjson")
	if code != 0 || len(strings.Split(strings.TrimSpace(out), "\n")) != 2 {
		t.Errorf("--ndjson limit 2 = %q", out)
	}
}

func TestAliasesAndColumnResolution(t *testing.T) {
	dir := t.TempDir()
	if code, _, errb := runCLI(t, dir, "", "init", "--locale", "es", "--json"); code != 0 {
		t.Fatalf("init: %s", errb)
	}
	code, out, _ := runCLI(t, dir, "", "columns", "add", "Revisión", "--json")
	if code != 0 {
		t.Fatalf("columns add exit %d", code)
	}
	revID := int(mustJSON(t, out)["column"].(map[string]any)["id"].(float64))
	// Duplicate name is allowed by the DB and must be ambiguous for the CLI.
	code, out, _ = runCLI(t, dir, "", "columns", "add", "En curso", "--json")
	if code != 0 {
		t.Fatalf("columns add dup exit %d", code)
	}
	code, _, errb := runCLI(t, dir, "", "task", "add", "X", "--column", "en curso", "--json")
	expectErr(t, code, errb, 1, "AMBIGUOUS_COLUMN")
	code, out, _ = runCLI(t, dir, "", "task", "add", "X", "--column", "revision", "--json")
	if code != 0 {
		t.Fatalf("accent-insensitive resolve failed: %s", out)
	}
	taskID := int(mustJSON(t, out)["task"].(map[string]any)["id"].(float64))

	// Alias set/resolve/list.
	code, out, _ = runCLI(t, dir, "", "alias", "set", "done", "Hecho", "--json")
	if code != 0 || mustJSON(t, out)["column_id"] != float64(3) {
		t.Errorf("alias set = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "move", strconv.Itoa(taskID), "done", "--json")
	if code != 0 || mustJSON(t, out)["moved_to"].(map[string]any)["column_name"] != "Hecho" {
		t.Errorf("move via alias = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "alias", "set", "123", "Hecho", "--json")
	expectErr(t, code, errb, 1, "INVALID_ARGUMENT")

	// Deleting the column leaves a stale alias that errors with a hint.
	code, out, _ = runCLI(t, dir, "", "columns", "rm", "3", "--yes", "--json")
	if code != 0 || mustJSON(t, out)["deleted_column"].(map[string]any)["id"] != float64(3) {
		t.Errorf("columns rm = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "alias", "list", "--json")
	al := mustJSON(t, out)["aliases"].([]any)
	if len(al) != 1 || al[0].(map[string]any)["stale"] != true {
		t.Errorf("alias list after delete = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "task", "move", strconv.Itoa(taskID), "done", "--json")
	expectErr(t, code, errb, 1, "ALIAS_STALE")
	code, _, errb = runCLI(t, dir, "", "alias", "rm", "done", "--json")
	expectErr(t, code, errb, 1, "CONFIRMATION_REQUIRED")
	code, out, _ = runCLI(t, dir, "", "alias", "rm", "done", "--yes", "--json")
	if code != 0 || mustJSON(t, out)["removed"] != "done" {
		t.Errorf("alias rm = %s", out)
	}

	// Rename preserves color, reorder validates complete list.
	code, out, _ = runCLI(t, dir, "", "columns", "rename", strconv.Itoa(revID), "QA", "--json")
	if code != 0 || mustJSON(t, out)["column"].(map[string]any)["name"] != "QA" {
		t.Errorf("columns rename = %s", out)
	}
	code, _, errb = runCLI(t, dir, "", "columns", "reorder", "1", "2", "--json")
	expectErr(t, code, errb, 1, "COLUMN_ORDER_INVALID")

	// Columns rm without --yes.
	code, _, errb = runCLI(t, dir, "", "columns", "rm", "2", "--json")
	expectErr(t, code, errb, 1, "CONFIRMATION_REQUIRED")
}

func TestDescriptionsRichText(t *testing.T) {
	dir := t.TempDir()
	if code, _, errb := runCLI(t, dir, "", "init", "--locale", "es", "--json"); code != 0 {
		t.Fatalf("init: %s", errb)
	}
	code, out, _ := runCLI(t, dir, "", "task", "add", "Doc", "--json")
	if code != 0 {
		t.Fatalf("task add exit %d", code)
	}
	taskID := strconv.Itoa(int(mustJSON(t, out)["task"].(map[string]any)["id"].(float64)))

	// Markdown via --text, then append/prepend.
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID,
		"--text", "Hola **mundo**\n\n- [ ] uno", "--json")
	if code != 0 || mustJSON(t, out)["blocks"] != float64(2) {
		t.Errorf("desc set md = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--json")
	show := mustJSON(t, out)
	html := show["html"].(string)
	if !strings.Contains(html, "<strong>mundo</strong>") || !strings.Contains(html, `class="pm-check-list"`) {
		t.Errorf("desc html = %s", html)
	}
	if !strings.Contains(show["markdown"].(string), "- [ ] uno") {
		t.Errorf("desc markdown = %v", show["markdown"])
	}
	if show["text"] != "Hola mundo uno" {
		t.Errorf("desc text = %v", show["text"])
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "append", taskID, "--text", "Pendiente de QA", "--json")
	if code != 0 || mustJSON(t, out)["blocks"] != float64(1) {
		t.Errorf("desc append = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "prepend", taskID, "--text", "URGENTE", "--json")
	if code != 0 {
		t.Errorf("desc prepend = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--format", "html")
	if code != 0 || !strings.HasPrefix(out, `<p data-pm-type="paragraph">URGENTE</p>`) {
		t.Errorf("desc prepend html = %s", out)
	}

	// Raw HTML requires --force and passes the strict sanitizer.
	complex := `<table class="pm-table" data-width="100" data-align="left"><tbody><tr><td colspan="2" data-pm-type="table_cell">x</td></tr></tbody></table>`
	code, _, errb := runCLI(t, dir, "", "task", "desc", "set", taskID, "--text", complex, "--format", "html", "--json")
	expectErr(t, code, errb, 1, "FORCE_REQUIRED")
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID, "--text", complex, "--format", "html", "--force", "--json")
	if code != 0 {
		t.Fatalf("desc set html --force failed: %s", out)
	}
	// append preserves the editor-only constructs untouched.
	code, out, _ = runCLI(t, dir, "", "task", "desc", "append", taskID, "--text", "nota", "--json")
	if code != 0 {
		t.Fatalf("append failed: %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--format", "html")
	if !strings.Contains(out, `colspan="2"`) || !strings.HasSuffix(strings.TrimSpace(out), "nota</p>") {
		t.Errorf("append did not preserve complex html: %s", out)
	}
	// set on complex content needs --force and keeps a backup.
	code, _, errb = runCLI(t, dir, "", "task", "desc", "set", taskID, "--text", "reemplazo", "--json")
	expectErr(t, code, errb, 1, "FORCE_REQUIRED")
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID, "--text", "reemplazo", "--force", "--json")
	if code != 0 {
		t.Fatalf("desc set force failed: %s", out)
	}
	backup := mustJSON(t, out)["backup"].(string)
	if backup == "" {
		t.Fatal("expected backup path")
	}
	data, rerr := os.ReadFile(backup)
	if rerr != nil || !strings.Contains(string(data), `colspan="2"`) {
		t.Errorf("backup missing/incorrect: %v %s", rerr, string(data))
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--format", "html")
	if strings.Contains(out, "colspan") || !strings.Contains(out, "reemplazo") {
		t.Errorf("desc set force result = %s", out)
	}

	// Sanitizer rejects scripts/events; markdown escapes raw HTML as text.
	code, _, errb = runCLI(t, dir, "", "task", "desc", "set", taskID,
		"--text", `<p>hola<script>alert(1)</script></p>`, "--format", "html", "--force", "--json")
	expectErr(t, code, errb, 1, "INVALID_HTML")
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID,
		"--text", `<script>alert(1)</script>`, "--json")
	if code != 0 {
		t.Fatalf("txt set exit %d", code)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--format", "html")
	if !strings.Contains(out, "&lt;script&gt;") || strings.Contains(out, "<script>") {
		t.Errorf("raw script was not escaped: %s", out)
	}

	// Input source validation and stdin.
	code, _, errb = runCLI(t, dir, "", "task", "desc", "set", taskID, "--json")
	expectErr(t, code, errb, 1, "INPUT_REQUIRED")
	code, _, errb = runCLI(t, dir, "", "task", "desc", "set", taskID, "--text", "a", "--file", "b", "--json")
	expectErr(t, code, errb, 1, "CONFLICTING_FLAGS")
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID, "--from", "-", "--json")
	if code != 0 {
		t.Fatalf("stdin set exit %d", code)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID, "--from", "-", "--json")
	_ = code
	_ = out

	// dry-run does not modify.
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID, "--text", "no guardar", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Errorf("desc dry-run = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--json")
	if strings.Contains(mustJSON(t, out)["html"].(string), "no guardar") {
		t.Errorf("dry-run desc changed the description: %s", out)
	}

	// clear needs --yes.
	code, _, errb = runCLI(t, dir, "", "task", "desc", "clear", taskID, "--json")
	expectErr(t, code, errb, 1, "CONFIRMATION_REQUIRED")
	code, out, _ = runCLI(t, dir, "", "task", "desc", "clear", taskID, "--yes", "--json")
	if code != 0 {
		t.Errorf("desc clear = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--format", "text")
	if !strings.Contains(out, "(no description)") {
		t.Errorf("desc clear show = %s", out)
	}
}

func TestImageAttachmentAndMarkdownFile(t *testing.T) {
	dir := t.TempDir()
	if code, _, errb := runCLI(t, dir, "", "init", "--locale", "es", "--json"); code != 0 {
		t.Fatalf("init: %s", errb)
	}
	code, out, _ := runCLI(t, dir, "", "task", "add", "Con imagen", "--json")
	if code != 0 {
		t.Fatalf("task add exit %d", code)
	}
	taskID := strconv.Itoa(int(mustJSON(t, out)["task"].(map[string]any)["id"].(float64)))

	imgDir := filepath.Join(dir, "docs", "img")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	pngData, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err := os.WriteFile(filepath.Join(imgDir, "foto.png"), pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	mdPath := filepath.Join(dir, "docs", "nota.md")
	if err := os.WriteFile(mdPath, []byte("Ver imagen:\n\n![foto](img/foto.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Dry-run must not write the attachment.
	code, out, _ = runCLI(t, dir, "", "task", "desc", "set", taskID, "--file", mdPath, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("desc dry-run exit %d: %s", code, out)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "attachments")); !os.IsNotExist(statErr) {
		t.Errorf("dry-run created attachments directory")
	}

	code, out, errb := runCLI(t, dir, "", "task", "desc", "set", taskID, "--file", mdPath, "--json")
	if code != 0 {
		t.Fatalf("desc set with image failed: %s", errb)
	}
	code, out, _ = runCLI(t, dir, "", "task", "desc", "show", taskID, "--format", "html")
	if !strings.Contains(out, `<img class="pm-block-image"`) || !strings.Contains(out, `/attachments/`) {
		t.Errorf("image html = %s", out)
	}
	if !strings.Contains(out, `alt="foto"`) {
		t.Errorf("image alt missing: %s", out)
	}
	entries, rerr := os.ReadDir(filepath.Join(dir, "attachments"))
	if rerr != nil || len(entries) != 1 {
		t.Errorf("attachments dir = %v (err %v)", entries, rerr)
	}

	// Invalid image path → INVALID_IMAGE.
	badMD := filepath.Join(dir, "docs", "bad.md")
	if err := os.WriteFile(badMD, []byte("![x](img/missing.png)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb = runCLI(t, dir, "", "task", "desc", "set", taskID, "--file", badMD, "--json")
	expectErr(t, code, errb, 1, "INVALID_IMAGE")
}

func TestRefreshCommand(t *testing.T) {
	dir := t.TempDir()

	// No app running → APP_NOT_RUNNING.
	code, _, errb := runCLI(t, dir, "", "refresh", "--json")
	expectErr(t, code, errb, 1, "APP_NOT_RUNNING")

	// Start the app-side control channel and trigger it from the CLI.
	var calls atomic.Int32
	srv, err := refresh.Start(dir, func() error {
		calls.Add(1)
		return nil
	})
	if err != nil {
		t.Fatalf("refresh.Start: %v", err)
	}
	defer srv.Stop()

	code, out, errb := runCLI(t, dir, "", "refresh", "--json")
	if code != 0 {
		t.Fatalf("refresh --json failed: %d %s", code, errb)
	}
	if mustJSON(t, out)["refreshed"] != true {
		t.Errorf("refresh json = %s", out)
	}
	if calls.Load() != 1 {
		t.Errorf("reload calls = %d, want 1", calls.Load())
	}

	code, out, errb = runCLI(t, dir, "", "refresh")
	if code != 0 || !strings.Contains(out, "Running app refreshed") {
		t.Errorf("refresh text failed: %d %q %q", code, out, errb)
	}
	if calls.Load() != 2 {
		t.Errorf("reload calls = %d, want 2", calls.Load())
	}

	// dry-run does not contact the app.
	code, out, _ = runCLI(t, dir, "", "refresh", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Errorf("refresh dry-run = %s", out)
	}
	if calls.Load() != 2 {
		t.Errorf("dry-run triggered refresh: %d", calls.Load())
	}

	// After the app closes, refresh reports not running again.
	srv.Stop()
	code, _, errb = runCLI(t, dir, "", "refresh", "--json")
	expectErr(t, code, errb, 1, "APP_NOT_RUNNING")
}

func TestInitDryRunAndErrors(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := runCLI(t, dir, "", "init", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["would_initialize"] != true {
		t.Errorf("init dry-run = %s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.db")); !os.IsNotExist(err) {
		t.Error("init --dry-run created app.db")
	}

	code, _, errb := runCLI(t, dir, "", "foo", "--json")
	expectErr(t, code, errb, 1, "UNKNOWN_COMMAND")
	code, _, errb = runCLI(t, dir, "", "board", "--nope", "--json")
	expectErr(t, code, errb, 1, "UNKNOWN_FLAG")
	code, _, errb = runCLI(t, dir, "", "task", "list", "--search", "--json")
	expectErr(t, code, errb, 1, "MISSING_FLAG_VALUE")
	code, _, errb = runCLI(t, dir, "", "help", "nope", "--json")
	expectErr(t, code, errb, 1, "UNKNOWN_COMMAND")

	// Non-interactive: move without destination lists choices.
	if code, _, errb := runCLI(t, dir, "", "init", "--locale", "es", "--json"); code != 0 {
		t.Fatalf("init: %s", errb)
	}
	code, out, _ = runCLI(t, dir, "", "task", "add", "T", "--json")
	if code != 0 {
		t.Fatalf("task add exit %d", code)
	}
	code, _, errb = runCLI(t, dir, "", "task", "move", "1", "--json")
	expectErr(t, code, errb, 1, "DESTINATION_REQUIRED")
	m := mustJSON(t, errb)
	e := m["error"].(map[string]any)
	choices, _ := e["choices"].([]any)
	if len(choices) != 3 {
		t.Errorf("DESTINATION_REQUIRED choices = %v", e["choices"])
	}
	code, _, errb = runCLI(t, dir, "", "task", "move", "1", "--left", "--right", "--json")
	expectErr(t, code, errb, 1, "CONFLICTING_FLAGS")
	// Unknown task → exit 2.
	code, _, errb = runCLI(t, dir, "", "task", "show", "99", "--json")
	expectErr(t, code, errb, 2, "NOT_FOUND")

	// Completion script.
	code, out, _ = runCLI(t, dir, "", "completion", "bash")
	if code != 0 || !strings.Contains(out, "complete") {
		t.Errorf("completion output = %q", out)
	}
}
