package cli

import (
	"sync/atomic"
	"testing"

	"task-todo/internal/refresh"
)

func TestTaskNextCLI(t *testing.T) {
	dir := initCLIDir(t)
	first := addCLITask(t, dir, "First pending")
	second := addCLITask(t, dir, "Second pending")

	// next requires --actor.
	code, _, errb := runCLI(t, dir, "", "task", "next", "--column", "Pending", "--json")
	expectErr(t, code, errb, 1, "ACTOR_REQUIRED")

	// dry-run previews without claiming.
	code, out, errb := runCLI(t, dir, "", "task", "next", "--column", "Pending", "--actor", "codex-1", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Fatalf("next dry-run: code=%d out=%s err=%s", code, out, errb)
	}
	show := runOK(t, dir, "task", "show", first)
	if show["assignee"] != "" {
		t.Errorf("dry-run claimed the task: %v", show["assignee"])
	}

	// Two workers get one task each, in column/task order.
	got1 := runOK(t, dir, "task", "next", "--column", "Pending", "--actor", "codex-1")
	task1, _ := got1["task"].(map[string]any)
	if task1["id"] != float64(1) && task1["id"] != parseFloat(t, first) {
		t.Fatalf("first next got task id %v, want %s", task1["id"], first)
	}
	if task1["assignee"] != "CODEX-1" {
		t.Errorf("first next assignee = %v, want CODEX-1", task1["assignee"])
	}
	got2 := runOK(t, dir, "task", "next", "--column", "Pending", "--actor", "claude-2")
	task2, _ := got2["task"].(map[string]any)
	if task2["id"] != parseFloat(t, second) {
		t.Fatalf("second next got task id %v, want %s", task2["id"], second)
	}
	if task2["assignee"] != "CLAUDE-2" {
		t.Errorf("second next assignee = %v, want CLAUDE-2", task2["assignee"])
	}

	// No free tasks left: exit 0 with task null.
	code, out, errb = runCLI(t, dir, "", "task", "next", "--column", "Pending", "--actor", "third", "--json")
	if code != 0 {
		t.Fatalf("next empty: %s", errb)
	}
	if mustJSON(t, out)["task"] != nil {
		t.Errorf("next empty task = %v, want null", mustJSON(t, out)["task"])
	}

	// Unknown column is reported.
	code, _, errb = runCLI(t, dir, "", "task", "next", "--column", "Nope", "--actor", "third", "--json")
	expectErr(t, code, errb, 2, "COLUMN_NOT_FOUND")
}

func parseFloat(t *testing.T, s string) float64 {
	t.Helper()
	var f float64
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			t.Fatalf("not an integer: %q", s)
		}
		f = f*10 + float64(ch-'0')
	}
	return f
}

func TestTaskAssignUnassignForceCLI(t *testing.T) {
	dir := initCLIDir(t)
	id := addCLITask(t, dir, "Assigned task")

	// Assign with free-form lowercase name stores UPPERCASE and logs the actor.
	out := runOK(t, dir, "task", "assign", id, "codex-1", "--actor", "planner")
	task, _ := out["task"].(map[string]any)
	if task["assignee"] != "CODEX-1" {
		t.Errorf("assignee = %v, want CODEX-1", task["assignee"])
	}

	// Empty name is rejected.
	code, _, errb := runCLI(t, dir, "", "task", "assign", id, "  ", "--json")
	expectErr(t, code, errb, 1, "ASSIGNEE_REQUIRED")

	// Release by a non-holder fails; --force overrides the holder.
	code, _, errb = runCLI(t, dir, "", "task", "release", id, "--actor", "admin", "--json")
	expectErr(t, code, errb, 1, "TASK_CLAIMED")
	out = runOK(t, dir, "task", "release", id, "--actor", "admin", "--force")
	task, _ = out["task"].(map[string]any)
	if task["assignee"] != "" {
		t.Errorf("assignee after --force = %v, want empty", task["assignee"])
	}

	// Unassign clears the task too.
	runOK(t, dir, "task", "assign", id, "claude-2")
	out = runOK(t, dir, "task", "unassign", id, "--actor", "planner")
	task, _ = out["task"].(map[string]any)
	if task["assignee"] != "" {
		t.Errorf("assignee after unassign = %v, want empty", task["assignee"])
	}

	// Audit trail has the admin actions with uppercase actors.
	changes, _ := runOK(t, dir, "task", "log", id, "--limit", "50")["changes"].([]any)
	types := map[string]string{}
	for _, raw := range changes {
		entry, _ := raw.(map[string]any)
		actType, _ := entry["change_type"].(string)
		actor, _ := entry["actor"].(string)
		types[actType] = actor
	}
	if types["assign"] != "PLANNER" {
		t.Errorf("assign actor = %q, want PLANNER", types["assign"])
	}
	if types["unassign"] != "PLANNER" {
		t.Errorf("unassign actor = %q, want PLANNER", types["unassign"])
	}
	if types["release"] != "ADMIN" {
		t.Errorf("force release actor = %q, want ADMIN", types["release"])
	}
}

func TestAutoRefreshBestEffortCLI(t *testing.T) {
	dir := initCLIDir(t)

	// No running app: writes still succeed (refresh ignored).
	if code, _, errb := runCLI(t, dir, "", "task", "add", "No window", "--json"); code != 0 {
		t.Fatalf("write without app failed: %s", errb)
	}

	var calls atomic.Int32
	srv, err := refresh.Start(dir, func() error {
		calls.Add(1)
		return nil
	})
	if err != nil {
		t.Fatalf("refresh.Start: %v", err)
	}
	defer srv.Stop()

	// A write with a running app triggers the reload automatically.
	if code, _, errb := runCLI(t, dir, "", "task", "add", "With window", "--json"); code != 0 {
		t.Fatalf("write with app failed: %s", errb)
	}
	if calls.Load() != 1 {
		t.Errorf("refresh calls after write = %d, want 1", calls.Load())
	}
	// Reads do not trigger refresh.
	if code, _, errb := runCLI(t, dir, "", "task", "list", "--json"); code != 0 {
		t.Fatalf("list failed: %s", errb)
	}
	if calls.Load() != 1 {
		t.Errorf("refresh calls after read = %d, want still 1", calls.Load())
	}
	// Dry-run does not trigger refresh.
	code, out, errb := runCLI(t, dir, "", "task", "add", "Dry", "--dry-run", "--json")
	if code != 0 || mustJSON(t, out)["dry_run"] != true {
		t.Fatalf("dry-run add: %s %s", out, errb)
	}
	if calls.Load() != 1 {
		t.Errorf("refresh calls after dry-run = %d, want still 1", calls.Load())
	}
}
