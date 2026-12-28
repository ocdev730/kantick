package db

import (
	"errors"
	"testing"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

func newAgentTask(t *testing.T, d *DB, title string) models.Task {
	t.Helper()
	task, err := d.CreateTask(models.Task{
		Title:      title,
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-01",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	return task
}

func TestClaimAndReleaseTask(t *testing.T) {
	d := setupTestDB(t)
	task := newAgentTask(t, d, "Agent task")

	// Claiming without an actor is rejected.
	if _, err := d.ClaimTask(task.ID, "  "); !errors.Is(err, apperr.New(apperr.CodeActorRequired, "")) {
		t.Fatalf("ClaimTask empty actor err = %v, want actor_required", err)
	}

	claimed, err := d.ClaimTask(task.ID, "codex-1")
	if err != nil {
		t.Fatalf("ClaimTask: %v", err)
	}
	if claimed.Assignee != "CODEX-1" {
		t.Errorf("Assignee = %q, want CODEX-1", claimed.Assignee)
	}

	// Same actor (any case) is idempotent and does not duplicate audit entries.
	if _, err := d.ClaimTask(task.ID, "Codex-1"); err != nil {
		t.Fatalf("idempotent ClaimTask: %v", err)
	}
	changes, err := d.GetTaskChanges(task.ID, 50, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	claims := 0
	for _, c := range changes {
		if c.ChangeType == "claim" {
			claims++
			if c.Actor != "CODEX-1" {
				t.Errorf("claim actor = %q, want CODEX-1", c.Actor)
			}
		}
	}
	if claims != 1 {
		t.Errorf("claim audit entries = %d, want 1", claims)
	}

	// Another actor cannot claim or release it.
	if _, err := d.ClaimTask(task.ID, "claude-2"); !errors.Is(err, apperr.New(apperr.CodeTaskClaimed, "")) {
		t.Errorf("second claim err = %v, want task_claimed", err)
	}
	if _, err := d.ReleaseTask(task.ID, "claude-2"); !errors.Is(err, apperr.New(apperr.CodeTaskClaimed, "")) {
		t.Errorf("foreign release err = %v, want task_claimed", err)
	}

	// Release by owner works with any casing.
	released, err := d.ReleaseTask(task.ID, "CODEX-1")
	if err != nil {
		t.Fatalf("ReleaseTask: %v", err)
	}
	if released.Assignee != "" {
		t.Errorf("Assignee after release = %q, want empty", released.Assignee)
	}
	// Releasing an already unassigned task is idempotent.
	if _, err := d.ReleaseTask(task.ID, "codex-1"); err != nil {
		t.Fatalf("idempotent ReleaseTask: %v", err)
	}

	// After release another actor can claim it.
	second, err := d.ClaimTask(task.ID, "claude-2")
	if err != nil {
		t.Fatalf("ClaimTask after release: %v", err)
	}
	if second.Assignee != "CLAUDE-2" {
		t.Errorf("Assignee = %q, want CLAUDE-2", second.Assignee)
	}
}

func TestClaimMissingTask(t *testing.T) {
	d := setupTestDB(t)
	if _, err := d.ClaimTask(9999, "codex-1"); !errors.Is(err, apperr.New(apperr.CodeNotFound, "")) {
		t.Errorf("ClaimTask missing err = %v, want not_found", err)
	}
	if _, err := d.ReleaseTask(9999, "codex-1"); !errors.Is(err, apperr.New(apperr.CodeNotFound, "")) {
		t.Errorf("ReleaseTask missing err = %v, want not_found", err)
	}
}

func TestUpdateTaskPreservesAssignee(t *testing.T) {
	d := setupTestDB(t)
	task := newAgentTask(t, d, "Before")
	if _, err := d.ClaimTask(task.ID, "codex-1"); err != nil {
		t.Fatalf("ClaimTask: %v", err)
	}

	// A regular edit carries no assignee (the GUI/CLI edit form does not send
	// one): it must not clear the claim.
	task.Title = "After"
	if err := d.UpdateTask(task.ID, task); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	updated, err := d.GetTaskByID(task.ID)
	if err != nil {
		t.Fatalf("GetTaskByID: %v", err)
	}
	if updated.Title != "After" {
		t.Errorf("Title = %q, want After", updated.Title)
	}
	if updated.Assignee != "CODEX-1" {
		t.Errorf("Assignee after edit = %q, want CODEX-1", updated.Assignee)
	}
}

func TestTaskFilterByAssignee(t *testing.T) {
	d := setupTestDB(t)
	claimed := newAgentTask(t, d, "Claimed task")
	free := newAgentTask(t, d, "Free task")
	if _, err := d.ClaimTask(claimed.ID, "codex-1"); err != nil {
		t.Fatalf("ClaimTask: %v", err)
	}

	// The filter is case-insensitive (normalized UPPERCASE before comparing).
	byName, total, err := d.GetBoardTasks(models.TaskFilter{Assignee: "Codex-1"})
	if err != nil {
		t.Fatalf("GetBoardTasks assignee: %v", err)
	}
	if total != 1 || len(byName) != 1 || byName[0].ID != claimed.ID {
		t.Errorf("assignee filter = %d rows (total %d), want just task %d", len(byName), total, claimed.ID)
	}
	if byName[0].Assignee != "CODEX-1" {
		t.Errorf("filtered task assignee = %q, want CODEX-1", byName[0].Assignee)
	}

	unassigned, total, err := d.GetBoardTasks(models.TaskFilter{Unassigned: true})
	if err != nil {
		t.Fatalf("GetBoardTasks unassigned: %v", err)
	}
	if total != 1 || len(unassigned) != 1 || unassigned[0].ID != free.ID {
		t.Errorf("unassigned filter = %d rows (total %d), want just task %d", len(unassigned), total, free.ID)
	}

	_, total, err = d.GetBoardTasks(models.TaskFilter{Assignee: "nobody"})
	if err != nil {
		t.Fatalf("GetBoardTasks unknown assignee: %v", err)
	}
	if total != 0 {
		t.Errorf("unknown assignee total = %d, want 0", total)
	}
}

func TestAuditActorRecorded(t *testing.T) {
	d := setupTestDB(t)
	d.SetActor("codex-1")

	task := newAgentTask(t, d, "Audited")
	task.Title = "Audited edit"
	if err := d.UpdateTask(task.ID, task); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}

	changes, err := d.GetTaskChanges(task.ID, 50, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	if len(changes) < 2 {
		t.Fatalf("changes = %d, want at least 2", len(changes))
	}
	for _, c := range changes {
		if c.Actor != "CODEX-1" {
			t.Errorf("change %s actor = %q, want CODEX-1", c.ChangeType, c.Actor)
		}
	}
}

func TestClaimNextTask(t *testing.T) {
	d := setupTestDB(t)
	first := newAgentTask(t, d, "First")
	second := newAgentTask(t, d, "Second")
	claimedCol2, err := d.CreateTask(models.Task{
		Title: "Other column", ColumnID: int64Ptr(2), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-01",
	})
	if err != nil {
		t.Fatalf("CreateTask col2: %v", err)
	}

	// Peek does not claim.
	peek, found, err := d.PeekNextTask([]int64{1})
	if err != nil || !found || peek.ID != first.ID {
		t.Fatalf("PeekNextTask = %v, %v, %v; want task %d", peek.ID, found, err, first.ID)
	}
	if check, _ := d.GetTaskByID(first.ID); check.Assignee != "" {
		t.Fatalf("PeekNextTask claimed the task")
	}

	// Two workers get different tasks in order.
	got1, found, err := d.ClaimNextTask("codex-1", []int64{1})
	if err != nil || !found || got1.ID != first.ID || got1.Assignee != "CODEX-1" {
		t.Fatalf("ClaimNextTask 1 = %+v, found=%v, err=%v", got1, found, err)
	}
	got2, found, err := d.ClaimNextTask("claude-2", []int64{1})
	if err != nil || !found || got2.ID != second.ID {
		t.Fatalf("ClaimNextTask 2 = %+v, found=%v, err=%v", got2, found, err)
	}
	if _, found, err = d.ClaimNextTask("third", []int64{1}); err != nil || found {
		t.Fatalf("ClaimNextTask 3 found=%v err=%v, want none", found, err)
	}

	// Column restriction: only column 2 has a free task now.
	if _, found, err = d.ClaimNextTask("third", []int64{1}); err != nil || found {
		t.Fatalf("ClaimNextTask restricted = found %v err %v, want none", found, err)
	}
	got3, found, err := d.ClaimNextTask("third", []int64{2})
	if err != nil || !found || got3.ID != claimedCol2.ID {
		t.Fatalf("ClaimNextTask col2 = %+v found=%v err=%v", got3, found, err)
	}
}

func TestAssignUnassignAndForceRelease(t *testing.T) {
	d := setupTestDB(t)
	task := newAgentTask(t, d, "Assigned task")

	if _, err := d.AssignTask(task.ID, "planner", "  "); !errors.Is(err, apperr.New(apperr.CodeAssigneeRequired, "")) {
		t.Fatalf("AssignTask empty name err = %v, want assignee_required", err)
	}

	assigned, err := d.AssignTask(task.ID, "planner", "codex-1")
	if err != nil {
		t.Fatalf("AssignTask: %v", err)
	}
	if assigned.Assignee != "CODEX-1" {
		t.Errorf("Assignee = %q, want CODEX-1", assigned.Assignee)
	}
	// Idempotent re-assign does not duplicate the audit entry.
	if _, err := d.AssignTask(task.ID, "planner", "CODEX-1"); err != nil {
		t.Fatalf("idempotent AssignTask: %v", err)
	}
	// Admin assign overrides the holder.
	if _, err := d.AssignTask(task.ID, "planner", "claude-2"); err != nil {
		t.Fatalf("override AssignTask: %v", err)
	}
	changes, err := d.GetTaskChanges(task.ID, 50, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	assigns := 0
	for _, c := range changes {
		if c.ChangeType == "assign" {
			assigns++
			if c.Actor != "PLANNER" {
				t.Errorf("assign actor = %q, want PLANNER", c.Actor)
			}
		}
	}
	if assigns != 2 {
		t.Errorf("assign entries = %d, want 2", assigns)
	}

	// Regular release by a non-holder fails; --force (ForceReleaseTask) works.
	if _, err := d.ReleaseTask(task.ID, "admin"); !errors.Is(err, apperr.New(apperr.CodeTaskClaimed, "")) {
		t.Errorf("foreign ReleaseTask err = %v, want task_claimed", err)
	}
	released, err := d.ForceReleaseTask(task.ID, "admin")
	if err != nil {
		t.Fatalf("ForceReleaseTask: %v", err)
	}
	if released.Assignee != "" {
		t.Errorf("Assignee after force release = %q, want empty", released.Assignee)
	}
	// Idempotent force release on an unassigned task.
	if _, err := d.ForceReleaseTask(task.ID, "admin"); err != nil {
		t.Fatalf("idempotent ForceReleaseTask: %v", err)
	}

	// UnassignTask clears an assigned task and is idempotent.
	if _, err := d.AssignTask(task.ID, "planner", "codex-1"); err != nil {
		t.Fatalf("AssignTask: %v", err)
	}
	cleared, err := d.UnassignTask(task.ID, "planner")
	if err != nil {
		t.Fatalf("UnassignTask: %v", err)
	}
	if cleared.Assignee != "" {
		t.Errorf("Assignee after unassign = %q, want empty", cleared.Assignee)
	}
	if _, err := d.UnassignTask(task.ID, "planner"); err != nil {
		t.Fatalf("idempotent UnassignTask: %v", err)
	}
}

func TestListAssignees(t *testing.T) {
	d := setupTestDB(t)
	a := newAgentTask(t, d, "A")
	b := newAgentTask(t, d, "B")
	c := newAgentTask(t, d, "C")
	if _, err := d.ClaimTask(a.ID, "codex-1"); err != nil {
		t.Fatalf("ClaimTask: %v", err)
	}
	if _, err := d.ClaimTask(b.ID, "claude-2"); err != nil {
		t.Fatalf("ClaimTask: %v", err)
	}
	if _, err := d.AssignTask(c.ID, "planner", "codex-1"); err != nil {
		t.Fatalf("AssignTask: %v", err)
	}
	names, err := d.ListAssignees()
	if err != nil {
		t.Fatalf("ListAssignees: %v", err)
	}
	if len(names) != 2 || names[0] != "CLAUDE-2" || names[1] != "CODEX-1" {
		t.Errorf("ListAssignees = %v, want [CLAUDE-2 CODEX-1]", names)
	}
}
