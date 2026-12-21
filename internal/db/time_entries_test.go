package db

import (
	"encoding/json"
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
	var updateChange, deleteChange *models.TaskChange
	for i := range changes {
		change := &changes[i]
		if change.Field == "total_seconds" {
			foundTotalChange = true
		}
		if change.ChangeType == "time_update" && change.Field == "time_entry" {
			updateChange = change
		}
		if change.ChangeType == "time_delete" && change.Field == "time_entry" {
			deleteChange = change
		}
	}
	if !foundTotalChange {
		t.Error("expected total_seconds audit entries for time additions")
	}
	if updateChange == nil {
		t.Fatal("expected an explicit time_update audit entry")
	}
	var oldUpdate, newUpdate struct {
		Seconds  int    `json:"seconds"`
		WorkDate string `json:"work_date"`
		Source   string `json:"source"`
	}
	if err := json.Unmarshal([]byte(updateChange.OldValue), &oldUpdate); err != nil {
		t.Fatalf("unmarshal old update value: %v", err)
	}
	if err := json.Unmarshal([]byte(updateChange.NewValue), &newUpdate); err != nil {
		t.Fatalf("unmarshal new update value: %v", err)
	}
	if oldUpdate.Seconds != 1800 || oldUpdate.WorkDate != "2025-01-02" || oldUpdate.Source != "manual" {
		t.Errorf("old update audit = %+v", oldUpdate)
	}
	if newUpdate.Seconds != 2700 || newUpdate.WorkDate != "2025-01-03" || newUpdate.Source != "manual" {
		t.Errorf("new update audit = %+v", newUpdate)
	}
	if deleteChange == nil {
		t.Fatal("expected an explicit time_delete audit entry")
	}
	var deleted struct {
		Seconds  int    `json:"seconds"`
		WorkDate string `json:"work_date"`
		Source   string `json:"source"`
	}
	if err := json.Unmarshal([]byte(deleteChange.OldValue), &deleted); err != nil {
		t.Fatalf("unmarshal deleted value: %v", err)
	}
	if deleted.Seconds != 3600 || deleted.WorkDate != "2025-01-01" || deleted.Source != "manual" {
		t.Errorf("deleted audit = %+v", deleted)
	}
	if deleteChange.NewValue != "" {
		t.Errorf("deleted audit new value = %q, want empty", deleteChange.NewValue)
	}
}

func TestUpdateTaskTimeAuditsDateOnlyChanges(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Date edit", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-05",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	entry, err := d.AddTaskTime(task.ID, 900, "2025-01-01", "timer")
	if err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}
	if err := d.UpdateTaskTime(entry.ID, 900, "2025-01-02"); err != nil {
		t.Fatalf("UpdateTaskTime date only: %v", err)
	}
	changes, err := d.GetTaskChanges(task.ID, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	if len(changes) == 0 || changes[0].ChangeType != "time_update" || changes[0].Field != "time_entry" {
		t.Fatalf("latest change = %+v, want time_update on time_entry", changes)
	}
	if changes[0].OldValue == changes[0].NewValue {
		t.Errorf("date-only update audit did not change: %+v", changes[0])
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

func TestPreviewAndSaveTimerSessionWithPauseAcrossMidnight(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Timer paused", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-02",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	segments := []models.TimerSegment{
		{
			StartedAtMs: time.Date(2025, 1, 1, 23, 40, 0, 250*int(time.Millisecond), time.Local).UnixMilli(),
			EndedAtMs:   time.Date(2025, 1, 1, 23, 55, 10, 750*int(time.Millisecond), time.Local).UnixMilli(),
		},
		{
			StartedAtMs: time.Date(2025, 1, 2, 0, 5, 0, 500*int(time.Millisecond), time.Local).UnixMilli(),
			EndedAtMs:   time.Date(2025, 1, 2, 0, 20, 30, 900*int(time.Millisecond), time.Local).UnixMilli(),
		},
	}

	preview, err := d.PreviewTimerSession(task.ID, segments)
	if err != nil {
		t.Fatalf("PreviewTimerSession: %v", err)
	}
	if preview.TotalMs != 1_840_900 || preview.TotalSeconds != 1840 {
		t.Fatalf("preview total = %d ms/%d s, want 1840900 ms/1840 s", preview.TotalMs, preview.TotalSeconds)
	}
	if len(preview.Days) != 2 {
		t.Fatalf("preview days = %+v, want 2 days", preview.Days)
	}
	if preview.Days[0].WorkDate != "2025-01-01" || preview.Days[0].ActiveMs != 910_500 || preview.Days[0].Seconds != 910 {
		t.Errorf("first preview day = %+v, want 2025-01-01 910500ms 910s", preview.Days[0])
	}
	if preview.Days[1].WorkDate != "2025-01-02" || preview.Days[1].ActiveMs != 930_400 || preview.Days[1].Seconds != 930 {
		t.Errorf("second preview day = %+v, want 2025-01-02 930400ms 930s", preview.Days[1])
	}

	var total int
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total after preview: %v", err)
	}
	if total != 0 {
		t.Errorf("total after preview = %d, want 0", total)
	}
	entries, err := d.GetTaskTimeEntries(task.ID)
	if err != nil {
		t.Fatalf("GetTaskTimeEntries after preview: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("entries after preview = %+v, want none", entries)
	}

	entries, err = d.SaveTimerSession(task.ID, segments)
	if err != nil {
		t.Fatalf("SaveTimerSession: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("saved entries = %d, want 2", len(entries))
	}
	if entries[0].WorkDate != "2025-01-01" || entries[0].Seconds != 910 || entries[0].Source != "timer" {
		t.Errorf("first saved entry = %+v", entries[0])
	}
	if entries[1].WorkDate != "2025-01-02" || entries[1].Seconds != 930 || entries[1].Source != "timer" {
		t.Errorf("second saved entry = %+v", entries[1])
	}
	if err := d.conn.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", task.ID).Scan(&total); err != nil {
		t.Fatalf("query total after save: %v", err)
	}
	if total != 1840 {
		t.Errorf("total after save = %d, want 1840", total)
	}
}

func TestTimerSessionRoundsAcrossMidnightAndSkipsZeroSecondDays(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Timer rounding", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-02-10", EndDate: "2025-02-11",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	segments := []models.TimerSegment{{
		StartedAtMs: time.Date(2025, 2, 10, 23, 59, 58, 600*int(time.Millisecond), time.Local).UnixMilli(),
		EndedAtMs:   time.Date(2025, 2, 11, 0, 0, 3, 900*int(time.Millisecond), time.Local).UnixMilli(),
	}}
	preview, err := d.PreviewTimerSession(task.ID, segments)
	if err != nil {
		t.Fatalf("PreviewTimerSession: %v", err)
	}
	if preview.TotalMs != 5300 || preview.TotalSeconds != 5 {
		t.Fatalf("preview total = %d ms/%d s, want 5300 ms/5 s", preview.TotalMs, preview.TotalSeconds)
	}
	if len(preview.Days) != 2 {
		t.Fatalf("preview days = %+v, want 2 days", preview.Days)
	}
	if preview.Days[0].ActiveMs != 1400 || preview.Days[0].Seconds != 1 {
		t.Errorf("first preview day = %+v, want 1400ms/1s", preview.Days[0])
	}
	if preview.Days[1].ActiveMs != 3900 || preview.Days[1].Seconds != 4 {
		t.Errorf("second preview day = %+v, want 3900ms/4s", preview.Days[1])
	}

	entries, err := d.SaveTimerSession(task.ID, []models.TimerSegment{{
		StartedAtMs: time.Date(2025, 2, 12, 23, 59, 59, 800*int(time.Millisecond), time.Local).UnixMilli(),
		EndedAtMs:   time.Date(2025, 2, 13, 0, 0, 0, 800*int(time.Millisecond), time.Local).UnixMilli(),
	}})
	if err != nil {
		t.Fatalf("SaveTimerSession tiny midnight: %v", err)
	}
	if len(entries) != 1 || entries[0].WorkDate != "2025-02-13" || entries[0].Seconds != 1 {
		t.Fatalf("tiny midnight entries = %+v, want one 1s entry on 2025-02-13", entries)
	}

	if _, err := d.PreviewTimerSession(task.ID, []models.TimerSegment{{
		StartedAtMs: 2000, EndedAtMs: 1000,
	}}); err == nil {
		t.Error("expected error when timer segment end is before start")
	}
	if _, err := d.PreviewTimerSession(999, segments); !errors.Is(err, ErrNotFound) {
		t.Errorf("preview missing task error = %v, want ErrNotFound", err)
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
