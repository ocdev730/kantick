package cli

import (
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"task-todo/internal/refresh"
)

// showTask returns the enriched task payload (assignee, column_name, etc.).
func showTask(t *testing.T, dir, id string) map[string]any {
	t.Helper()
	return runOK(t, dir, "task", "show", id)
}

func assigneeOf(t *testing.T, dir, id string) string {
	t.Helper()
	a, _ := showTask(t, dir, id)["assignee"].(string)
	return a
}

func columnOf(t *testing.T, dir, id string) string {
	t.Helper()
	c, _ := showTask(t, dir, id)["column_name"].(string)
	return c
}

func taskAudit(t *testing.T, dir, id string) []map[string]any {
	t.Helper()
	payload := runOK(t, dir, "task", "log", id, "--limit", "200")
	raw, _ := payload["changes"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		entry, _ := item.(map[string]any)
		out = append(out, entry)
	}
	return out
}

func countAudit(changes []map[string]any, changeType string) int {
	n := 0
	for _, c := range changes {
		if c["change_type"] == changeType {
			n++
		}
	}
	return n
}

// TestFullWorkflowIterations defines a custom multi-agent flow and drives it
// through several iterations: planner creates work, coder implements, reviewer
// accepts or sends back for changes, QA finishes. Every step goes through the
// CLI and the audit trail must reflect the whole exchange.
func TestFullWorkflowIterations(t *testing.T) {
	dir := initCLIDir(t)
	for _, col := range []string{"Review", "QA"} {
		runOK(t, dir, "columns", "add", col)
	}

	// Planner enqueues 6 tasks in Pending; two of them will bounce back once.
	ids := make([]string, 0, 6)
	for i := 1; i <= 6; i++ {
		title := "Task " + strconv.Itoa(i)
		if i == 2 || i == 5 {
			title += " needs-changes"
		}
		ids = append(ids, taskIDFrom(t, runOK(t, dir, "task", "add", title, "--actor", "planner")))
	}

	// Iteration 1: coder takes every Pending task in order, implements and
	// hands off to Review.
	for {
		out := runOK(t, dir, "task", "next", "--column", "Pending", "--actor", "coder")
		if out["task"] == nil {
			break
		}
		task, _ := out["task"].(map[string]any)
		id := strconv.FormatInt(int64(task["id"].(float64)), 10)
		runOK(t, dir, "task", "desc", "append", id, "--text", "Implementation notes.", "--actor", "coder")
		runOK(t, dir, "task", "move", id, "--column", "Review", "--actor", "coder")
		runOK(t, dir, "task", "release", id, "--actor", "coder")
	}

	// Reviewer round 1: rejects the "needs-changes" tasks back to In progress,
	// approves the rest to QA.
	rejected := 0
	for {
		out := runOK(t, dir, "task", "next", "--column", "Review", "--actor", "reviewer")
		if out["task"] == nil {
			break
		}
		task, _ := out["task"].(map[string]any)
		id := strconv.FormatInt(int64(task["id"].(float64)), 10)
		title, _ := task["title"].(string)
		if strings.Contains(title, "needs-changes") {
			runOK(t, dir, "task", "desc", "append", id, "--text", "Please add tests.", "--actor", "reviewer")
			runOK(t, dir, "task", "move", id, "--column", "In progress", "--actor", "reviewer")
			rejected++
		} else {
			runOK(t, dir, "task", "desc", "append", id, "--text", "LGTM.", "--actor", "reviewer")
			runOK(t, dir, "task", "move", id, "--column", "QA", "--actor", "reviewer")
		}
		runOK(t, dir, "task", "release", id, "--actor", "reviewer")
	}
	if rejected != 2 {
		t.Fatalf("reviewer rejected %d tasks, want 2", rejected)
	}

	// Iteration 2: coder fixes the rejected tasks, hands them back to Review.
	fixed := 0
	for {
		out := runOK(t, dir, "task", "next", "--column", "In progress", "--actor", "coder")
		if out["task"] == nil {
			break
		}
		task, _ := out["task"].(map[string]any)
		id := strconv.FormatInt(int64(task["id"].(float64)), 10)
		runOK(t, dir, "task", "desc", "append", id, "--text", "Tests added.", "--actor", "coder")
		runOK(t, dir, "task", "move", id, "--column", "Review", "--actor", "coder")
		runOK(t, dir, "task", "release", id, "--actor", "coder")
		fixed++
	}
	if fixed != 2 {
		t.Fatalf("coder fixed %d tasks, want 2", fixed)
	}

	// Reviewer round 2 approves everything left in Review.
	for {
		out := runOK(t, dir, "task", "next", "--column", "Review", "--actor", "reviewer")
		if out["task"] == nil {
			break
		}
		task, _ := out["task"].(map[string]any)
		id := strconv.FormatInt(int64(task["id"].(float64)), 10)
		runOK(t, dir, "task", "move", id, "--column", "QA", "--actor", "reviewer")
		runOK(t, dir, "task", "release", id, "--actor", "reviewer")
	}

	// Iteration 3: QA closes every task in QA -> Done.
	closed := 0
	for {
		out := runOK(t, dir, "task", "next", "--column", "QA", "--actor", "qa")
		if out["task"] == nil {
			break
		}
		task, _ := out["task"].(map[string]any)
		id := strconv.FormatInt(int64(task["id"].(float64)), 10)
		runOK(t, dir, "task", "move", id, "--column", "Done", "--actor", "qa")
		runOK(t, dir, "task", "release", id, "--actor", "qa")
		closed++
	}
	if closed != 6 {
		t.Fatalf("QA closed %d tasks, want 6", closed)
	}

	// Every task is Done, unassigned, and carries the expected actor trail.
	for _, id := range ids {
		if col := columnOf(t, dir, id); col != "Done" {
			t.Errorf("task %s column = %q, want Done", id, col)
		}
		if a := assigneeOf(t, dir, id); a != "" {
			t.Errorf("task %s assignee = %q, want empty", id, a)
		}
		changes := taskAudit(t, dir, id)
		actors := map[string]bool{}
		for _, c := range changes {
			actor, _ := c["actor"].(string)
			actors[actor] = true
		}
		for _, want := range []string{"PLANNER", "CODER", "REVIEWER", "QA"} {
			if !actors[want] {
				t.Errorf("task %s audit missing actor %s", id, want)
			}
		}
	}

	// The whole board has no free task left in any intermediate column.
	board := runOK(t, dir, "board")
	cols, _ := board["columns"].([]any)
	for _, raw := range cols {
		col, _ := raw.(map[string]any)
		name, _ := col["name"].(string)
		if name == "Done" {
			continue
		}
		out := runOK(t, dir, "task", "next", "--column", name, "--actor", "probe", "--dry-run")
		if out["task"] != nil {
			t.Errorf("column %s still has a free task after the flow", name)
		}
	}
}

// TestMatrixCombinations probes 30 different flag/state combinations.
func TestMatrixCombinations(t *testing.T) {
	t.Run("01 next picks tasks by column then task position", func(t *testing.T) {
		dir := initCLIDir(t)
		first := addCLITask(t, dir, "A pending")
		runOK(t, dir, "columns", "add", "Review")
		other := taskIDFrom(t, runOK(t, dir, "task", "add", "B review", "--column", "Review"))
		second := addCLITask(t, dir, "C pending")
		got1 := runOK(t, dir, "task", "next", "--actor", "w")["task"].(map[string]any)
		got2 := runOK(t, dir, "task", "next", "--actor", "w")["task"].(map[string]any)
		got3 := runOK(t, dir, "task", "next", "--actor", "w")["task"].(map[string]any)
		want := []string{first, second, other}
		got := []float64{got1["id"].(float64), got2["id"].(float64), got3["id"].(float64)}
		for i, id := range want {
			n, _ := strconv.ParseFloat(id, 64)
			if got[i] != n {
				t.Errorf("next order[%d] = %v, want %s", i, got[i], id)
			}
		}
	})

	t.Run("02 next skips backlog tasks", func(t *testing.T) {
		dir := initCLIDir(t)
		backlog := taskIDFrom(t, runOK(t, dir, "task", "add", "Backlog item", "--backlog"))
		board := addCLITask(t, dir, "Board item")
		got := runOK(t, dir, "task", "next", "--actor", "w")["task"].(map[string]any)
		if got["id"].(float64) != parseNumber(t, board) {
			t.Errorf("next claimed %v, want board task %s", got["id"], board)
		}
		if out := runOK(t, dir, "task", "next", "--actor", "w"); out["task"] != nil {
			t.Errorf("next claimed backlog task %s: %v", backlog, out["task"])
		}
	})

	t.Run("03 next skips archived tasks", func(t *testing.T) {
		dir := initCLIDir(t)
		archived := addCLITask(t, dir, "Archived item")
		runOK(t, dir, "task", "archive", archived)
		live := addCLITask(t, dir, "Live item")
		got := runOK(t, dir, "task", "next", "--actor", "w")["task"].(map[string]any)
		if got["id"].(float64) != parseNumber(t, live) {
			t.Errorf("next claimed %v, want live task %s", got["id"], live)
		}
		if out := runOK(t, dir, "task", "next", "--actor", "w"); out["task"] != nil {
			t.Errorf("next claimed archived task: %v", out["task"])
		}
	})

	t.Run("04 next respects --column filter", func(t *testing.T) {
		dir := initCLIDir(t)
		addCLITask(t, dir, "Pending item")
		done := taskIDFrom(t, runOK(t, dir, "task", "add", "Done item", "--column", "Done"))
		got := runOK(t, dir, "task", "next", "--column", "Done", "--actor", "w")["task"].(map[string]any)
		if got["id"].(float64) != parseNumber(t, done) {
			t.Errorf("next --column Done got %v, want %s", got["id"], done)
		}
	})

	t.Run("05 next dry-run previews without claiming", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Preview me")
		out1 := runOK(t, dir, "task", "next", "--actor", "w", "--dry-run")
		out2 := runOK(t, dir, "task", "next", "--actor", "w", "--dry-run")
		if out1["dry_run"] != true || out1["task"] == nil {
			t.Fatalf("dry-run payload = %v", out1)
		}
		if assigneeOf(t, dir, id) != "" {
			t.Errorf("dry-run changed assignee")
		}
		if out1["task"].(map[string]any)["id"].(float64) != out2["task"].(map[string]any)["id"].(float64) {
			t.Errorf("dry-run candidates differ")
		}
	})

	t.Run("06 next unknown column fails and claims nothing", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Untouched")
		code, _, errb := runCLI(t, dir, "", "task", "next", "--column", "NoSuch", "--actor", "w", "--json")
		expectErr(t, code, errb, 2, "COLUMN_NOT_FOUND")
		if assigneeOf(t, dir, id) != "" {
			t.Errorf("failed next claimed a task")
		}
	})

	t.Run("07 next without actor is rejected", func(t *testing.T) {
		dir := initCLIDir(t)
		addCLITask(t, dir, "Nobody")
		code, _, errb := runCLI(t, dir, "", "task", "next", "--json")
		expectErr(t, code, errb, 1, "ACTOR_REQUIRED")
	})

	t.Run("08 next supports repeated --column in column order", func(t *testing.T) {
		dir := initCLIDir(t)
		pending := addCLITask(t, dir, "P")
		progress := taskIDFrom(t, runOK(t, dir, "task", "add", "I", "--column", "In progress"))
		got1 := runOK(t, dir, "task", "next", "--column", "In progress", "--column", "Pending", "--actor", "w")["task"].(map[string]any)
		if got1["id"].(float64) != parseNumber(t, pending) {
			t.Errorf("repeated columns first = %v, want pending %s (column order)", got1["id"], pending)
		}
		got2 := runOK(t, dir, "task", "next", "--column", "In progress", "--column", "Pending", "--actor", "w")["task"].(map[string]any)
		if got2["id"].(float64) != parseNumber(t, progress) {
			t.Errorf("repeated columns second = %v, want progress %s", got2["id"], progress)
		}
	})

	t.Run("09 next with no free task returns task null", func(t *testing.T) {
		dir := initCLIDir(t)
		code, out, errb := runCLI(t, dir, "", "task", "next", "--actor", "w", "--json")
		if code != 0 {
			t.Fatalf("next empty exit %d: %s", code, errb)
		}
		if mustJSON(t, out)["task"] != nil {
			t.Errorf("task = %v, want null", mustJSON(t, out)["task"])
		}
	})

	t.Run("10 claim after admin assign to same actor is idempotent", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Assigned")
		runOK(t, dir, "task", "assign", id, "coder", "--actor", "planner")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee = %q, want CODER", a)
		}
	})

	t.Run("11 claim after assign to another actor conflicts", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Assigned to coder")
		runOK(t, dir, "task", "assign", id, "coder", "--actor", "planner")
		code, _, errb := runCLI(t, dir, "", "task", "claim", id, "--actor", "reviewer", "--json")
		expectErr(t, code, errb, 1, "TASK_CLAIMED")
	})

	t.Run("12 claim is case-insensitive and idempotent", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Case")
		runOK(t, dir, "task", "claim", id, "--actor", "codex-1")
		runOK(t, dir, "task", "claim", id, "--actor", "CODEX-1")
		runOK(t, dir, "task", "claim", id, "--actor", "Codex-1")
		changes := taskAudit(t, dir, id)
		if n := countAudit(changes, "claim"); n != 1 {
			t.Errorf("claim entries = %d, want 1", n)
		}
	})

	t.Run("13 release --force is idempotent on unassigned", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Free")
		out := runOK(t, dir, "task", "release", id, "--actor", "admin", "--force")
		task := out["task"].(map[string]any)
		if task["assignee"] != "" {
			t.Errorf("assignee = %v, want empty", task["assignee"])
		}
	})

	t.Run("14 release without force fails for non-holder, force clears", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Held")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		code, _, errb := runCLI(t, dir, "", "task", "release", id, "--actor", "other", "--json")
		expectErr(t, code, errb, 1, "TASK_CLAIMED")
		runOK(t, dir, "task", "release", id, "--actor", "admin", "--force")
		if a := assigneeOf(t, dir, id); a != "" {
			t.Errorf("assignee after force release = %q", a)
		}
	})

	t.Run("15 assign overrides holder and records old/new values", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Override")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "assign", id, "reviewer", "--actor", "planner")
		if a := assigneeOf(t, dir, id); a != "REVIEWER" {
			t.Errorf("assignee = %q, want REVIEWER", a)
		}
		changes := taskAudit(t, dir, id)
		found := false
		for _, c := range changes {
			if c["change_type"] == "assign" && c["old_value"] == "CODER" && c["new_value"] == "REVIEWER" && c["actor"] == "PLANNER" {
				found = true
			}
		}
		if !found {
			t.Errorf("audit missing assign CODER -> REVIEWER by PLANNER")
		}
	})

	t.Run("16 assign same name twice does not duplicate audit", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Idem")
		runOK(t, dir, "task", "assign", id, "coder")
		runOK(t, dir, "task", "assign", id, "CODER")
		if n := countAudit(taskAudit(t, dir, id), "assign"); n != 1 {
			t.Errorf("assign entries = %d, want 1", n)
		}
	})

	t.Run("17 assign empty name is rejected", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Empty")
		code, _, errb := runCLI(t, dir, "", "task", "assign", id, "   ", "--json")
		expectErr(t, code, errb, 1, "ASSIGNEE_REQUIRED")
	})

	t.Run("18 assign/unassign missing task returns NOT_FOUND", func(t *testing.T) {
		dir := initCLIDir(t)
		code, _, errb := runCLI(t, dir, "", "task", "assign", "999", "coder", "--json")
		expectErr(t, code, errb, 2, "NOT_FOUND")
		code, _, errb = runCLI(t, dir, "", "task", "unassign", "999", "--json")
		expectErr(t, code, errb, 2, "NOT_FOUND")
	})

	t.Run("19 unassign is idempotent and audited once", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Unassign")
		runOK(t, dir, "task", "assign", id, "coder", "--actor", "planner")
		runOK(t, dir, "task", "unassign", id)
		runOK(t, dir, "task", "unassign", id)
		if a := assigneeOf(t, dir, id); a != "" {
			t.Errorf("assignee = %q, want empty", a)
		}
		if n := countAudit(taskAudit(t, dir, id), "unassign"); n != 1 {
			t.Errorf("unassign entries = %d, want 1", n)
		}
	})

	t.Run("20 list --assignee filter is case-insensitive", func(t *testing.T) {
		dir := initCLIDir(t)
		addCLITask(t, dir, "One")
		addCLITask(t, dir, "Two")
		list := runOK(t, dir, "task", "list", "--json")
		tasks := list["tasks"].([]any)
		firstID := strconv.FormatInt(int64(tasks[0].(map[string]any)["id"].(float64)), 10)
		runOK(t, dir, "task", "claim", firstID, "--actor", "codex-1")
		out := runOK(t, dir, "task", "list", "--assignee", "CoDeX-1", "--json")
		if out["total"] != float64(1) {
			t.Errorf("list filter total = %v, want 1", out["total"])
		}
	})

	t.Run("21 list --assignee none combined with --column", func(t *testing.T) {
		dir := initCLIDir(t)
		pending := addCLITask(t, dir, "Pending free")
		progress := taskIDFrom(t, runOK(t, dir, "task", "add", "Progress held", "--column", "In progress"))
		runOK(t, dir, "task", "claim", progress, "--actor", "coder")
		out := runOK(t, dir, "task", "list", "--column", "Pending", "--assignee", "none", "--json")
		if out["total"] != float64(1) {
			t.Errorf("none+pending total = %v, want 1", out["total"])
		}
		task := out["tasks"].([]any)[0].(map[string]any)
		if task["id"].(float64) != parseNumber(t, pending) {
			t.Errorf("wrong task %v", task["id"])
		}
	})

	t.Run("22 list --assignee none works uppercase and on archived scope", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Archive me")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "archive", id)
		out := runOK(t, dir, "task", "list", "--scope", "archived", "--assignee", "CODER", "--json")
		if out["total"] != float64(1) {
			t.Errorf("archived assignee total = %v, want 1", out["total"])
		}
		out = runOK(t, dir, "task", "list", "--scope", "archived", "--assignee", "NONE", "--json")
		if out["total"] != float64(0) {
			t.Errorf("archived NONE total = %v, want 0", out["total"])
		}
	})

	t.Run("23 list --assignee combines with --search", func(t *testing.T) {
		dir := initCLIDir(t)
		one := addCLITask(t, dir, "Alpha work")
		addCLITask(t, dir, "Beta work")
		runOK(t, dir, "task", "claim", one, "--actor", "coder")
		out := runOK(t, dir, "task", "list", "--assignee", "coder", "--search", "Alpha", "--json")
		if out["total"] != float64(1) {
			t.Errorf("assignee+search total = %v, want 1", out["total"])
		}
		out = runOK(t, dir, "task", "list", "--assignee", "coder", "--search", "Beta", "--json")
		if out["total"] != float64(0) {
			t.Errorf("assignee+wrong search total = %v, want 0", out["total"])
		}
	})

	t.Run("24 task edit preserves assignee and records actor", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Edit me")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "edit", id, "--title", "Edited", "--actor", "coder")
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee after edit = %q, want CODER", a)
		}
		changes := taskAudit(t, dir, id)
		if changes[0]["actor"] != "CODER" || changes[0]["change_type"] != "update" {
			t.Errorf("edit audit entry = %v", changes[0])
		}
	})

	t.Run("25 move preserves assignee and records actor", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Move me")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "move", id, "--column", "Done", "--actor", "coder")
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee after move = %q, want CODER", a)
		}
		changes := taskAudit(t, dir, id)
		if changes[0]["change_type"] != "move" || changes[0]["actor"] != "CODER" {
			t.Errorf("move audit entry = %v", changes[0])
		}
	})

	t.Run("26 duplicate does not inherit assignee", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Original")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		out := runOK(t, dir, "task", "duplicate", id)
		dup := out["task"].(map[string]any)
		if dup["assignee"] != "" {
			t.Errorf("duplicate assignee = %v, want empty", dup["assignee"])
		}
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("original assignee = %q, want CODER", a)
		}
	})

	t.Run("27 desc append and time add preserve assignee", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Work log")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "desc", "append", id, "--text", "Progress note.", "--actor", "coder")
		runOK(t, dir, "time", "add", id, "30m", "--actor", "coder")
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee after desc/time = %q, want CODER", a)
		}
		changes := taskAudit(t, dir, id)
		for _, want := range []string{"claim", "update"} {
			if countAudit(changes, want) == 0 {
				t.Errorf("audit missing %s", want)
			}
		}
	})

	t.Run("28 archive keeps assignee and unarchive restores it", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Archive holder")
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "archive", id)
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee after archive = %q, want CODER", a)
		}
		runOK(t, dir, "task", "unarchive", id)
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee after unarchive = %q, want CODER", a)
		}
	})

	t.Run("29 claim on archived task is allowed (documented behavior)", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Archived claim")
		runOK(t, dir, "task", "archive", id)
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee = %q, want CODER", a)
		}
	})

	t.Run("30 column removal moves task to backlog preserving assignee", func(t *testing.T) {
		dir := initCLIDir(t)
		runOK(t, dir, "columns", "add", "Temp")
		id := taskIDFrom(t, runOK(t, dir, "task", "add", "Temp task", "--column", "Temp"))
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "columns", "rm", "Temp", "--yes")
		show := showTask(t, dir, id)
		if show["assignee"] != "CODER" {
			t.Errorf("assignee after column rm = %v, want CODER", show["assignee"])
		}
		if show["column_name"] != "Backlog" {
			t.Errorf("column after column rm = %v, want Backlog", show["column_name"])
		}
	})

	t.Run("31 category removal preserves assignee", func(t *testing.T) {
		dir := initCLIDir(t)
		runOK(t, dir, "categories", "add", "TempCat")
		id := taskIDFrom(t, runOK(t, dir, "task", "add", "TempCat task", "--category", "TempCat"))
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "categories", "rm", "TempCat", "--yes")
		if a := assigneeOf(t, dir, id); a != "CODER" {
			t.Errorf("assignee after category rm = %q, want CODER", a)
		}
	})

	t.Run("32 dry-run writes never change assignee or audit", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Dry")
		before := len(taskAudit(t, dir, id))
		cmds := [][]string{
			{"task", "claim", id, "--actor", "coder", "--dry-run"},
			{"task", "assign", id, "coder", "--dry-run"},
			{"task", "unassign", id, "--dry-run"},
			{"task", "release", id, "--actor", "admin", "--force", "--dry-run"},
			{"task", "next", "--actor", "coder", "--dry-run"},
		}
		for _, args := range cmds {
			full := append([]string{"--json"}, args...)
			code, out, errb := runCLI(t, dir, "", full...)
			if code != 0 {
				t.Fatalf("dry-run %v: %s", args, errb)
			}
			if mustJSON(t, out)["dry_run"] != true {
				t.Errorf("dry-run %v missing dry_run flag: %s", args, out)
			}
		}
		if a := assigneeOf(t, dir, id); a != "" {
			t.Errorf("assignee after dry-runs = %q, want empty", a)
		}
		if after := len(taskAudit(t, dir, id)); after != before {
			t.Errorf("audit entries %d -> %d after dry-runs", before, after)
		}
	})

	t.Run("33 auto-refresh fires on writes (next/claim/assign) and not reads", func(t *testing.T) {
		dir := initCLIDir(t)
		id := addCLITask(t, dir, "Refresh target")
		var calls atomic.Int32
		srv, err := refresh.Start(dir, func() error {
			calls.Add(1)
			return nil
		})
		if err != nil {
			t.Fatalf("refresh.Start: %v", err)
		}
		defer srv.Stop()
		runOK(t, dir, "task", "claim", id, "--actor", "coder")
		runOK(t, dir, "task", "assign", id, "reviewer")
		runOK(t, dir, "task", "unassign", id)
		runOK(t, dir, "task", "next", "--actor", "coder")
		if calls.Load() != 4 {
			t.Errorf("refresh calls after 4 writes = %d, want 4", calls.Load())
		}
		runOK(t, dir, "task", "list", "--json")
		runOK(t, dir, "task", "show", id)
		if calls.Load() != 4 {
			t.Errorf("reads triggered refresh: calls = %d", calls.Load())
		}
	})

	t.Run("34 release --force on missing task returns NOT_FOUND", func(t *testing.T) {
		dir := initCLIDir(t)
		code, _, errb := runCLI(t, dir, "", "task", "release", "999", "--actor", "admin", "--force", "--json")
		expectErr(t, code, errb, 2, "NOT_FOUND")
	})
}

func parseNumber(t *testing.T, s string) float64 {
	t.Helper()
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatalf("not a number: %q", s)
	}
	return n
}
