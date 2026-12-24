package cli

import (
	"archive/zip"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readZipEntries(t *testing.T, path string) map[string][]byte {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer zr.Close()
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open entry %s: %v", f.Name, err)
		}
		buf, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("read entry %s: %v", f.Name, err)
		}
		out[f.Name] = buf
	}
	return out
}

func TestExportImportZip(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	runA := func(args ...string) (int, string, string) { return runCLI(t, dirA, "", args...) }
	runB := func(args ...string) (int, string, string) { return runCLI(t, dirB, "", args...) }
	if code, _, errb := runA("init", "--locale", "es", "--json"); code != 0 {
		t.Fatalf("init A: %s", errb)
	}
	if code, _, errb := runB("init", "--locale", "es", "--json"); code != 0 {
		t.Fatalf("init B: %s", errb)
	}

	// Source data: image attachment, extra column/category, tasks, time, archived.
	pngData, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	if err := os.WriteFile(filepath.Join(dirA, "img.png"), pngData, 0o644); err != nil {
		t.Fatal(err)
	}
	md := "Nota **con** imagen\n\n![foto](img.png)\n"
	notePath := filepath.Join(dirA, "nota.md")
	if err := os.WriteFile(notePath, []byte(md), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runA("categories", "add", "Backend", "--json"); code != 0 {
		t.Fatalf("cat: %s", errb)
	}
	if code, _, errb := runA("columns", "add", "Revisión", "--json"); code != 0 {
		t.Fatalf("column: %s", errb)
	}
	if code, _, errb := runA("task", "add", "Uno", "--column", "Revisión", "--category", "Backend",
		"--desc-file", notePath, "--start", "2026-08-03", "--end", "2026-08-04", "--json"); code != 0 {
		t.Fatalf("task 1: %s", errb)
	}
	if code, _, errb := runA("task", "add", "Dos", "--column", "En curso",
		"--start", "2026-08-03", "--end", "2026-08-03", "--json"); code != 0 {
		t.Fatalf("task 2: %s", errb)
	}
	if code, _, errb := runA("task", "add", "Archivada", "--column", "Pendiente", "--json"); code != 0 {
		t.Fatalf("task 3: %s", errb)
	}
	if code, _, errb := runA("task", "archive", "3", "--json"); code != 0 {
		t.Fatalf("archive: %s", errb)
	}
	if code, _, errb := runA("time", "add", "1", "3h", "--date", "2026-08-03", "--json"); code != 0 {
		t.Fatalf("time 1: %s", errb)
	}
	if code, _, errb := runA("time", "add", "2", "1h", "--date", "2026-08-03", "--json"); code != 0 {
		t.Fatalf("time 2: %s", errb)
	}

	zipPathA := filepath.Join(dirA, "export.zip")

	// Selection validations.
	code, _, errb := runA("export", "--output", zipPathA, "--json")
	expectErr(t, code, errb, 1, "SELECTION_REQUIRED")
	code, _, errb = runA("export", "--tasks", "3", "--output", zipPathA, "--json")
	expectErr(t, code, errb, 1, "ARCHIVED_TASK")
	code, _, errb = runA("export", "--tasks", "1", "--search", "Uno", "--output", zipPathA, "--json")
	expectErr(t, code, errb, 1, "CONFLICTING_FLAGS")
	code, out, errb := runA("export", "--tasks", "1,2", "--output", zipPathA, "--json")
	if code != 0 {
		t.Fatalf("export failed: %s", errb)
	}
	exp := mustJSON(t, out)
	if exp["tasks"] != float64(2) || exp["attachments"] != float64(1) {
		t.Fatalf("export summary = %v", exp)
	}

	// Inspect archive: no column/category, no time/id/archived fields.
	entries := readZipEntries(t, zipPathA)
	if _, ok := entries["manifest.json"]; !ok {
		t.Error("missing manifest.json")
	}
	if _, ok := entries["tasks.json"]; !ok {
		t.Error("missing tasks.json")
	}
	var manifest map[string]any
	if err := json.Unmarshal(entries["manifest.json"], &manifest); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if manifest["format"] != "kantick-tasks" || manifest["version"] != float64(1) || manifest["task_count"] != float64(2) {
		t.Errorf("manifest = %v", manifest)
	}
	var exportedTasks []map[string]any
	if err := json.Unmarshal(entries["tasks.json"], &exportedTasks); err != nil {
		t.Fatalf("tasks.json: %v", err)
	}
	if len(exportedTasks) != 2 {
		t.Fatalf("exported tasks = %d", len(exportedTasks))
	}
	attachmentsCount := 0
	for name := range entries {
		if strings.HasPrefix(name, "attachments/") {
			attachmentsCount++
		}
	}
	if attachmentsCount != 1 {
		t.Errorf("attachments in zip = %d, want 1", attachmentsCount)
	}
	for _, et := range exportedTasks {
		if et["total_seconds"] != float64(0) {
			t.Errorf("exported task %v has total_seconds %v, want 0", et["title"], et["total_seconds"])
		}
		for _, forbidden := range []string{
			"id", "time_entries", "column", "column_color", "column_sort_default",
			"category", "category_color", "category_icon", "in_backlog", "archived",
		} {
			if _, has := et[forbidden]; has {
				t.Errorf("exported task %v should not contain %q", et["title"], forbidden)
			}
		}
	}
	if exportedTasks[0]["title"] != "Uno" || exportedTasks[0]["start_date"] != "2026-08-03" ||
		exportedTasks[0]["end_date"] != "2026-08-04" {
		t.Errorf("exported task 1 = %v", exportedTasks[0])
	}
	if !strings.Contains(exportedTasks[0]["description"].(string), "/attachments/") {
		t.Errorf("exported description lost attachment: %v", exportedTasks[0]["description"])
	}

	// Filter-based export excludes archived tasks.
	selZip := filepath.Join(dirA, "sel.zip")
	code, out, errb = runA("export", "--search", "Dos", "--output", selZip, "--json")
	if code != 0 {
		t.Fatalf("export by search: %s", errb)
	}
	if mustJSON(t, out)["tasks"] != float64(1) {
		t.Errorf("export by search = %s", out)
	}

	// Dry-run does not write the file.
	dryZip := filepath.Join(dirA, "dry.zip")
	code, out, errb = runA("export", "--tasks", "1", "--output", dryZip, "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Fatalf("export dry-run: %s %s", out, errb)
	}
	if _, statErr := os.Stat(dryZip); !os.IsNotExist(statErr) {
		t.Error("export --dry-run wrote the zip file")
	}

	// Import into B: dry-run first.
	code, out, errb = runB("import", "--file", zipPathA, "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("import dry-run failed: %s", errb)
	}
	dry := mustJSON(t, out)
	if dry["tasks_created"] != float64(2) || dry["attachments_copied"] != float64(1) ||
		dry["dry_run"] != true {
		t.Errorf("import dry-run = %v", dry)
	}
	code, out, _ = runB("task", "list", "--scope", "all", "--json")
	if mustJSON(t, out)["total"] != float64(0) {
		t.Errorf("dry-run created tasks: %s", out)
	}
	if _, statErr := os.Stat(filepath.Join(dirB, "attachments")); !os.IsNotExist(statErr) {
		t.Error("dry-run copied attachments")
	}

	// Real import: unassigned tasks in backlog, default category, total 0, no time.
	code, out, errb = runB("import", "--file", zipPathA, "--json")
	if code != 0 {
		t.Fatalf("import failed: %s", errb)
	}
	imp := mustJSON(t, out)
	if imp["tasks_created"] != float64(2) || imp["attachments_copied"] != float64(1) {
		t.Errorf("import summary = %v", imp)
	}
	if _, has := imp["columns_created"]; has {
		t.Errorf("import should not report created columns: %v", imp)
	}
	if _, has := imp["categories_created"]; has {
		t.Errorf("import should not report created categories: %v", imp)
	}
	code, out, _ = runB("task", "list", "--scope", "backlog", "--json")
	backlog := mustJSON(t, out)
	if backlog["total"] != float64(2) {
		t.Fatalf("imported backlog count = %v", backlog["total"])
	}
	code, out, _ = runB("task", "list", "--scope", "board", "--json")
	if mustJSON(t, out)["total"] != float64(0) {
		t.Errorf("imported tasks should not be on the board: %s", out)
	}
	for _, it := range backlog["tasks"].([]any) {
		task := it.(map[string]any)
		if task["total_seconds"] != float64(0) {
			t.Errorf("imported task total_seconds = %v, want 0", task["total_seconds"])
		}
		if task["category_id"] != float64(1) {
			t.Errorf("imported task category_id = %v, want default 1", task["category_id"])
		}
		if _, has := task["column_id"]; has {
			t.Errorf("imported task should not have column_id: %v", task["column_id"])
		}
		id := int(task["id"].(float64))
		code, out, _ = runB("time", "list", itoaID(id), "--json")
		if code != 0 || len(mustJSON(t, out)["entries"].([]any)) != 0 {
			t.Errorf("imported task %d has time entries: %s", id, out)
		}
	}
	// No extra columns/categories were created in B.
	code, out, _ = runB("columns", "list", "--json")
	if len(mustJSON(t, out)["columns"].([]any)) != 3 {
		t.Errorf("import created columns: %s", out)
	}
	code, out, _ = runB("categories", "list", "--json")
	if len(mustJSON(t, out)["categories"].([]any)) != 1 {
		t.Errorf("import created categories: %s", out)
	}
	code, out, _ = runB("task", "desc", "show", "1", "--format", "html")
	if !strings.Contains(out, "/attachments/") {
		t.Errorf("imported description missing attachment URL: %s", out)
	}
	entriesDir, rerr := os.ReadDir(filepath.Join(dirB, "attachments"))
	if rerr != nil || len(entriesDir) != 1 {
		t.Errorf("imported attachments = %v (err %v)", entriesDir, rerr)
	}

	// Importing the same archive again duplicates tasks and reuses attachments.
	code, out, errb = runB("import", "--file", zipPathA, "--json")
	if code != 0 {
		t.Fatalf("second import failed: %s", errb)
	}
	imp2 := mustJSON(t, out)
	if imp2["tasks_created"] != float64(2) || imp2["attachments_copied"] != float64(0) ||
		imp2["attachments_skipped"] != float64(1) {
		t.Errorf("second import summary = %v", imp2)
	}
	code, out, _ = runB("task", "list", "--scope", "backlog", "--json")
	if mustJSON(t, out)["total"] != float64(4) {
		t.Errorf("duplicate import should create new tasks: %s", out)
	}
	entriesDir, _ = os.ReadDir(filepath.Join(dirB, "attachments"))
	if len(entriesDir) != 1 {
		t.Errorf("duplicate import duplicated attachment files: %d", len(entriesDir))
	}
	code, out, _ = runB("task", "desc", "show", "1", "--format", "html")
	html1 := out
	code, out, _ = runB("task", "desc", "show", "3", "--format", "html")
	if html1 != out {
		t.Errorf("duplicated tasks should reference the same attachment HTML")
	}

	// Invalid/missing files.
	badFile := filepath.Join(dirB, "bad.zip")
	if err := os.WriteFile(badFile, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb = runB("import", "--file", badFile, "--json")
	expectErr(t, code, errb, 1, "IMPORT_FAILED")
	code, _, errb = runB("import", "--file", filepath.Join(dirB, "nope.zip"), "--json")
	expectErr(t, code, errb, 1, "INPUT_REQUIRED")
}
