package db

import (
	"errors"
	"testing"
	"time"

	"task-todo/internal/models"
)

func TestAddUpdateDeleteTaskTime(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Timed", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-05",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	first, err := d.AddTaskTime(task.ID, 3600, "2025-01-01", "manual")
	if err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}
	if first.Seconds != 3600 || first.WorkDate != "2025-01-01" || first.Source != "manual" {
		t.Errorf("entry = %+v, unexpected fields", first)
	}
	second, err := d.AddTaskTime(task.ID, 1800, "2025-01-02", "manual")
	if err != nil {
		t.Fatalf("AddTaskTime second: %v", err)
	}

	var total int
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total: %v", err)
	}
	if total != 5400 {
		t.Errorf("total_seconds = %d, want 5400", total)
	}

	entries, err := d.GetTaskTimeEntries(task.ID)
	if err != nil {
		t.Fatalf("GetTaskTimeEntries: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
	if entries[0].ID != second.ID || entries[0].WorkDate != "2025-01-02" {
		t.Errorf("entries not sorted newest-first: %+v", entries)
	}

	if err := d.UpdateTaskTime(second.ID, 2700, "2025-01-03"); err != nil {
		t.Fatalf("UpdateTaskTime: %v", err)
	}
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total after update: %v", err)
	}
	if total != 6300 {
		t.Errorf("total_seconds after update = %d, want 6300", total)
	}

	if err := d.DeleteTaskTime(first.ID); err != nil {
		t.Fatalf("DeleteTaskTime: %v", err)
	}
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total after delete: %v", err)
	}
	if total != 2700 {
		t.Errorf("total_seconds after delete = %d, want 2700", total)
	}

	changes, err := d.GetTaskChanges(task.ID, 100, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	foundTotalChange := false
	for _, change := range changes {
		if change.Field == "total_seconds" {
			foundTotalChange = true
			break
		}
	}
	if !foundTotalChange {
		t.Error("expected total_seconds audit entries for time changes")
	}
}

func TestTaskTimeValidationAndNotFound(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Timed", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-05",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	if _, err := d.AddTaskTime(task.ID, 0, "2025-01-01", "manual"); err == nil {
		t.Error("expected error for zero seconds")
	}
	if _, err := d.AddTaskTime(task.ID, -10, "2025-01-01", "manual"); err == nil {
		t.Error("expected error for negative seconds")
	}
	if _, err := d.AddTaskTime(task.ID, 60, "2025-01-01", "other"); err == nil {
		t.Error("expected error for invalid source")
	}
	if _, err := d.AddTaskTime(task.ID, 60, "invalid", "manual"); err == nil {
		t.Error("expected error for invalid work date")
	}
	if _, err := d.AddTaskTime(999, 60, "2025-01-01", "manual"); !errors.Is(err, ErrNotFound) {
		t.Errorf("AddTaskTime missing task error = %v, want ErrNotFound", err)
	}
	if err := d.UpdateTaskTime(999, 60, "2025-01-01"); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateTaskTime missing entry error = %v, want ErrNotFound", err)
	}
	if err := d.DeleteTaskTime(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteTaskTime missing entry error = %v, want ErrNotFound", err)
	}
}

func TestAddTimerSessionSplitsAcrossLocalMidnight(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Timer", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-02",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	start := time.Date(2025, 1, 1, 23, 30, 0, 0, time.Local)
	end := time.Date(2025, 1, 2, 0, 30, 0, 0, time.Local)
	entries, err := d.AddTimerSession(
		task.ID,
		start.Format(time.RFC3339),
		end.Format(time.RFC3339),
	)
	if err != nil {
		t.Fatalf("AddTimerSession: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(entries))
	}
	if entries[0].WorkDate != "2025-01-01" || entries[0].Seconds != 1800 {
		t.Errorf("first segment = %+v, want 2025-01-01 1800s", entries[0])
	}
	if entries[1].WorkDate != "2025-01-02" || entries[1].Seconds != 1800 {
		t.Errorf("second segment = %+v, want 2025-01-02 1800s", entries[1])
	}
	if entries[0].Source != "timer" || entries[1].Source != "timer" {
		t.Errorf("source = %q/%q, want timer", entries[0].Source, entries[1].Source)
	}

	var total int
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total: %v", err)
	}
	if total != 3600 {
		t.Errorf("total_seconds = %d, want 3600", total)
	}

	// Same-day sessions create a single entry.
	sameDayStart := time.Date(2025, 1, 3, 10, 0, 0, 0, time.Local)
	sameDayEnd := time.Date(2025, 1, 3, 10, 20, 0, 0, time.Local)
	sameDay, err := d.AddTimerSession(
		task.ID,
		sameDayStart.Format(time.RFC3339),
		sameDayEnd.Format(time.RFC3339),
	)
	if err != nil {
		t.Fatalf("AddTimerSession same day: %v", err)
	}
	if len(sameDay) != 1 || sameDay[0].WorkDate != "2025-01-03" || sameDay[0].Seconds != 1200 {
		t.Errorf("same-day entries = %+v, want one 1200s on 2025-01-03", sameDay)
	}

	if _, err := d.AddTimerSession(
		task.ID,
		end.Format(time.RFC3339),
		start.Format(time.RFC3339),
	); err == nil {
		t.Error("expected error when timer end is before start")
	}
}

func TestDuplicateTaskCopiesTimeEntries(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Original", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-05",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if _, err := d.AddTaskTime(task.ID, 3600, "2025-01-01", "manual"); err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}

	dup, err := d.DuplicateTask(task.ID)
	if err != nil {
		t.Fatalf("DuplicateTask: %v", err)
	}
	if dup.TotalSeconds != 3600 {
		t.Errorf("duplicated total = %d, want 3600", dup.TotalSeconds)
	}
	entries, err := d.GetTaskTimeEntries(dup.ID)
	if err != nil {
		t.Fatalf("GetTaskTimeEntries dup: %v", err)
	}
	if len(entries) != 1 || entries[0].Seconds != 3600 {
		t.Errorf("duplicated entries = %+v, want one 3600s entry", entries)
	}
}

func TestDeleteTaskCascadesTimeEntries(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "To delete", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-05",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if _, err := d.AddTaskTime(task.ID, 3600, "2025-01-01", "manual"); err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}
	if err := d.DeleteTask(task.ID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	entries, err := d.GetTaskTimeEntries(task.ID)
	if err != nil {
		t.Fatalf("GetTaskTimeEntries: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries after task delete = %+v, want none", entries)
	}
}

func TestCreateTaskStartsAtZeroAndUpdatePreservesTotal(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Timed", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-05", TotalSeconds: 9999,
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if task.TotalSeconds != 0 {
		t.Errorf("created total = %d, want 0", task.TotalSeconds)
	}
	if _, err := d.AddTaskTime(task.ID, 1800, "2025-01-01", "manual"); err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}
	edit := task
	edit.Title = "Edited"
	edit.TotalSeconds = 9999
	if err := d.UpdateTask(task.ID, edit); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	var total int
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total: %v", err)
	}
	if total != 1800 {
		t.Errorf("total after UpdateTask = %d, want 1800 (ignored client value)", total)
	}
}

func TestMigrateV2ResetsLegacyTotals(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { d.Close() })

	if _, err := d.conn.Exec(`CREATE TABLE schema_version (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("create schema_version: %v", err)
	}
	if _, err := d.conn.Exec(migrations[0].sql); err != nil {
		t.Fatalf("apply v1 sql: %v", err)
	}
	if _, err := d.conn.Exec(
		"INSERT INTO schema_version (version, applied_at) VALUES (1, '2025-01-01T00:00:00Z')",
	); err != nil {
		t.Fatalf("record v1: %v", err)
	}
	if _, err := d.conn.Exec(
		"INSERT INTO categories (id, name) VALUES (1, 'Default')",
	); err != nil {
		t.Fatalf("insert default category: %v", err)
	}
	if _, err := d.conn.Exec(
		"INSERT INTO tasks (title, start_date, end_date, total_seconds) VALUES ('Legacy', '2025-01-01', '2025-01-02', 12345)",
	); err != nil {
		t.Fatalf("insert legacy task: %v", err)
	}

	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate to v2: %v", err)
	}
	var total int
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE title='Legacy'").Scan(&total); err != nil {
		t.Fatalf("query legacy total: %v", err)
	}
	if total != 0 {
		t.Errorf("legacy total = %d, want 0 after v2", total)
	}
}
