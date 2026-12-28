package cli

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// runOK runs a CLI command and fails the test on a non-zero exit code.
// It returns the parsed JSON payload.
func runOK(t *testing.T, dir string, args ...string) map[string]any {
	t.Helper()
	full := append([]string{"--json"}, args...)
	code, out, errb := runCLI(t, dir, "", full...)
	if code != 0 {
		t.Fatalf("kantick %s: exit %d: %s", strings.Join(args, " "), code, errb)
	}
	return mustJSON(t, out)
}

func taskIDFrom(t *testing.T, payload map[string]any) string {
	t.Helper()
	task, _ := payload["task"].(map[string]any)
	id, ok := task["id"].(float64)
	if !ok {
		t.Fatalf("payload missing task.id: %v", payload)
	}
	return strconv.FormatInt(int64(id), 10)
}

func taskAssignee(t *testing.T, dir, id string) (assignee, columnName string) {
	t.Helper()
	payload := runOK(t, dir, "task", "show", id)
	task, _ := payload["task"].(map[string]any)
	// show returns the enriched task at the top level (not nested under "task").
	if task == nil {
		task = payload
	}
	assignee, _ = task["assignee"].(string)
	columnName, _ = payload["column_name"].(string)
	if columnName == "" {
		columnName, _ = task["column_name"].(string)
	}
	return assignee, columnName
}

// TestThreeActorsExchangeTasksCLI drives a full custom workflow through the
// CLI only: three actors (planner, coder, reviewer) claim and release tasks,
// move them across user-defined columns and leave an auditable trail. Actor
// names are case-insensitive and stored UPPERCASE (see the mixed-case claim).
func TestThreeActorsExchangeTasksCLI(t *testing.T) {
	dir := initCLIDir(t)

	// The workflow is user-defined: add two columns without touching code.
	runOK(t, dir, "columns", "add", "Review")
	runOK(t, dir, "columns", "add", "QA")

	// planner creates two tasks and assigns nothing at creation.
	first := taskIDFrom(t, runOK(t, dir, "task", "add", "Implement parser", "--actor", "planner"))
	second := taskIDFrom(t, runOK(t, dir, "task", "add", "Write docs", "--actor", "planner"))
	if a, _ := taskAssignee(t, dir, first); a != "" {
		t.Fatalf("new task assignee = %q, want empty", a)
	}

	// planner claims task 1, documents the handoff and moves it to In progress.
	runOK(t, dir, "task", "claim", first, "--actor", "planner")
	runOK(t, dir, "task", "desc", "append", first, "--text", "Plan: parse dates first.", "--actor", "planner")
	runOK(t, dir, "task", "move", first, "--column", "In progress", "--actor", "planner")
	runOK(t, dir, "task", "release", first, "--actor", "planner")

	// coder and reviewer both see the free task; only coder gets it.
	code, out, _ := runCLI(t, dir, "", "task", "list", "--column", "In progress", "--assignee", "none", "--json")
	if code != 0 || mustJSON(t, out)["total"] != float64(1) {
		t.Fatalf("free task list in In progress = %s", out)
	}
	runOK(t, dir, "task", "claim", first, "--actor", "coder")
	// Same actor with different casing is idempotent (names are UPPERCASE).
	if code, _, errb := runCLI(t, dir, "", "task", "claim", first, "--actor", "Coder", "--json"); code != 0 {
		t.Errorf("case-insensitive idempotent claim failed: %s", errb)
	}
	code, _, errb := runCLI(t, dir, "", "task", "claim", first, "--actor", "reviewer", "--json")
	expectErr(t, code, errb, 1, "TASK_CLAIMED")

	// reviewer cannot release or steal coder's task; coder finishes and hands off.
	code, _, errb = runCLI(t, dir, "", "task", "release", first, "--actor", "reviewer", "--json")
	expectErr(t, code, errb, 1, "TASK_CLAIMED")
	runOK(t, dir, "task", "desc", "append", first, "--text", "Implemented and tests green.", "--actor", "coder")
	runOK(t, dir, "task", "move", first, "--column", "Review", "--actor", "coder")
	runOK(t, dir, "task", "release", first, "--actor", "coder")

	// reviewer takes it in Review, checks it, moves it to QA and releases.
	code, out, _ = runCLI(t, dir, "", "task", "list", "--column", "Review", "--assignee", "none", "--json")
	if code != 0 || mustJSON(t, out)["total"] != float64(1) {
		t.Fatalf("free task list in Review = %s", out)
	}
	runOK(t, dir, "task", "claim", first, "--actor", "reviewer")
	runOK(t, dir, "task", "desc", "append", first, "--text", "LGTM.", "--actor", "reviewer")
	runOK(t, dir, "task", "move", first, "--column", "QA", "--actor", "reviewer")
	runOK(t, dir, "task", "release", first, "--actor", "reviewer")

	if a, col := taskAssignee(t, dir, first); a != "" || col != "QA" {
		t.Fatalf("task 1 final state = assignee %q in %q, want unassigned in QA", a, col)
	}

	// In parallel planner moved task 2; coder picks it up while task 1 is done.
	runOK(t, dir, "task", "claim", second, "--actor", "planner")
	runOK(t, dir, "task", "move", second, "--column", "In progress", "--actor", "planner")
	runOK(t, dir, "task", "release", second, "--actor", "planner")
	runOK(t, dir, "task", "claim", second, "--actor", "coder")
	if a, col := taskAssignee(t, dir, second); a != "CODER" || col != "In progress" {
		t.Fatalf("task 2 state = assignee %q in %q, want CODER in In progress", a, col)
	}

	// The audit log reflects what happened: every actor and the handoff types.
	logPayload := runOK(t, dir, "task", "log", first, "--limit", "50")
	roundTrip, _ := json.Marshal(logPayload)
	changes, _ := logPayload["changes"].([]any)
	if len(changes) == 0 {
		t.Fatalf("empty task log: %s", roundTrip)
	}
	actors := map[string]bool{}
	types := map[string]bool{}
	seenHandoff := false
	for _, raw := range changes {
		entry, _ := raw.(map[string]any)
		actor, _ := entry["actor"].(string)
		actType, _ := entry["change_type"].(string)
		actors[actor] = true
		types[actType] = true
		if actType == "move" && entry["old_value"] == "Review" && entry["new_value"] == "QA" && actor == "REVIEWER" {
			seenHandoff = true
		}
	}
	for _, want := range []string{"PLANNER", "CODER", "REVIEWER"} {
		if !actors[want] {
			t.Errorf("audit log missing actor %q: %s", want, roundTrip)
		}
	}
	for _, want := range []string{"create", "claim", "release", "move"} {
		if !types[want] {
			t.Errorf("audit log missing change type %q: %s", want, roundTrip)
		}
	}
	if !seenHandoff {
		t.Errorf("audit log missing reviewer move Review -> QA: %s", roundTrip)
	}

	// Board map is intact: every column exists and task 1 sits in QA.
	board := runOK(t, dir, "board")
	cols, _ := board["columns"].([]any)
	names := map[string]bool{}
	for _, raw := range cols {
		col, _ := raw.(map[string]any)
		name, _ := col["name"].(string)
		names[name] = true
	}
	for _, want := range []string{"Pending", "In progress", "Review", "QA", "Done"} {
		if !names[want] {
			t.Errorf("board missing column %q", want)
		}
	}
}
