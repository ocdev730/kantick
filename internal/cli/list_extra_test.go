package cli

import (
	"strconv"
	"testing"
)

func TestListIncludesColumnNameAndUnassignedFlag(t *testing.T) {
	dir := initCLIDir(t)
	pending := addCLITask(t, dir, "Pending task")
	progress := taskIDFrom(t, runOK(t, dir, "task", "add", "Progress task", "--column", "In progress"))
	runOK(t, dir, "task", "claim", progress, "--actor", "coder")

	out := runOK(t, dir, "task", "list", "--json")
	tasks, _ := out["tasks"].([]any)
	if len(tasks) != 2 {
		t.Fatalf("tasks = %d, want 2", len(tasks))
	}
	byID := map[string]map[string]any{}
	for _, raw := range tasks {
		task, _ := raw.(map[string]any)
		id := formatID(task["id"].(float64))
		byID[id] = task
	}
	if byID[pending]["column_name"] != "Pending" {
		t.Errorf("pending column_name = %v, want Pending", byID[pending]["column_name"])
	}
	if byID[progress]["column_name"] != "In progress" {
		t.Errorf("progress column_name = %v, want In progress", byID[progress]["column_name"])
	}

	free := runOK(t, dir, "task", "list", "--unassigned", "--json")
	if free["total"] != float64(1) {
		t.Errorf("--unassigned total = %v, want 1", free["total"])
	}
	freeTask := free["tasks"].([]any)[0].(map[string]any)
	if freeTask["id"].(float64) != parseNumber(t, pending) {
		t.Errorf("--unassigned returned wrong task %v", freeTask["id"])
	}

	code, _, errb := runCLI(t, dir, "", "task", "list", "--unassigned", "--assignee", "coder", "--json")
	expectErr(t, code, errb, 1, "CONFLICTING_FLAGS")
}

func formatID(f float64) string {
	return strconv.FormatInt(int64(f), 10)
}
