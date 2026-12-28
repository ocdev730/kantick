package cli

import (
	"strconv"
	"testing"
)

func initCLIDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if code, _, errb := runCLI(t, dir, "", "init", "--locale", "en", "--json"); code != 0 {
		t.Fatalf("init: %s", errb)
	}
	return dir
}

func addCLITask(t *testing.T, dir, title string) string {
	t.Helper()
	code, out, errb := runCLI(t, dir, "", "task", "add", title, "--json")
	if code != 0 {
		t.Fatalf("task add: %s", errb)
	}
	task, _ := mustJSON(t, out)["task"].(map[string]any)
	id, ok := task["id"].(float64)
	if !ok {
		t.Fatalf("task add JSON missing id: %s", out)
	}
	return strconv.FormatInt(int64(id), 10)
}

func TestTaskClaimReleaseCLI(t *testing.T) {
	dir := initCLIDir(t)
	id := addCLITask(t, dir, "Worker task")

	// claim requires --actor.
	code, _, errb := runCLI(t, dir, "", "task", "claim", id, "--json")
	expectErr(t, code, errb, 1, "ACTOR_REQUIRED")

	// dry-run does not write.
	code, out, errb := runCLI(t, dir, "", "task", "claim", id, "--actor", "codex-1", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Fatalf("claim dry-run: code=%d out=%s err=%s", code, out, errb)
	}
	code, out, _ = runCLI(t, dir, "", "task", "show", id, "--json")
	if mustJSON(t, out)["assignee"] != "" {
		t.Errorf("dry-run changed assignee: %s", out)
	}

	// claim succeeds and stores the actor UPPERCASE.
	code, out, errb = runCLI(t, dir, "", "task", "claim", id, "--actor", "codex-1", "--json")
	if code != 0 {
		t.Fatalf("claim: %s", errb)
	}
	task, _ := mustJSON(t, out)["task"].(map[string]any)
	if task["assignee"] != "CODEX-1" {
		t.Errorf("assignee = %v, want CODEX-1", task["assignee"])
	}

	// Same actor in another case is idempotent; another actor fails with TASK_CLAIMED.
	if code, _, errb = runCLI(t, dir, "", "task", "claim", id, "--actor", "Codex-1", "--json"); code != 0 {
		t.Errorf("idempotent claim failed: %s", errb)
	}
	code, _, errb = runCLI(t, dir, "", "task", "claim", id, "--actor", "claude-2", "--json")
	expectErr(t, code, errb, 1, "TASK_CLAIMED")

	// Filters are case-insensitive and support unassigned.
	code, out, _ = runCLI(t, dir, "", "task", "list", "--assignee", "codex-1", "--json")
	if code != 0 || mustJSON(t, out)["total"] != float64(1) {
		t.Errorf("list --assignee codex-1 = %s", out)
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--assignee", "none", "--json")
	if code != 0 || mustJSON(t, out)["total"] != float64(0) {
		t.Errorf("list --assignee none = %s", out)
	}

	// Only the owner can release (any casing of the owner works).
	code, _, errb = runCLI(t, dir, "", "task", "release", id, "--actor", "claude-2", "--json")
	expectErr(t, code, errb, 1, "TASK_CLAIMED")
	code, out, errb = runCLI(t, dir, "", "task", "release", id, "--actor", "CODEX-1", "--json")
	if code != 0 {
		t.Fatalf("release: %s", errb)
	}
	task, _ = mustJSON(t, out)["task"].(map[string]any)
	if task["assignee"] != "" {
		t.Errorf("assignee after release = %v, want empty", task["assignee"])
	}
	code, out, _ = runCLI(t, dir, "", "task", "list", "--assignee", "none", "--json")
	if code != 0 || mustJSON(t, out)["total"] != float64(1) {
		t.Errorf("list --assignee none after release = %s", out)
	}
}

func TestTaskActorRecordedInAuditCLI(t *testing.T) {
	dir := initCLIDir(t)
	id := addCLITask(t, dir, "Audit me")

	code, out, errb := runCLI(t, dir, "", "task", "edit", id, "--title", "Audit edited", "--actor", "codex-1", "--json")
	if code != 0 {
		t.Fatalf("task edit: %s", errb)
	}
	code, out, errb = runCLI(t, dir, "", "task", "log", id, "--json")
	if code != 0 {
		t.Fatalf("task log: %s", errb)
	}
	changes, _ := mustJSON(t, out)["changes"].([]any)
	if len(changes) == 0 {
		t.Fatalf("no changes: %s", out)
	}
	first, _ := changes[0].(map[string]any)
	if first["actor"] != "CODEX-1" {
		t.Errorf("edit actor = %v, want CODEX-1", first["actor"])
	}
	// The default actor for writes without --actor is "cli" (stored UPPERCASE).
	last, _ := changes[len(changes)-1].(map[string]any)
	if last["change_type"] != "create" || last["actor"] != "CLI" {
		t.Errorf("create entry = %v, want actor CLI", last)
	}
}
