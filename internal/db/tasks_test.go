package db

import (
	"database/sql"
	"fmt"
	"testing"

	"task-todo/internal/models"
)

func setupTestDBWithData(t *testing.T) *DB {
	t.Helper()
	d := setupTestDB(t)

	// Create a test task
	task := models.Task{
		Title:        "Test task",
		Description:  "A test task",
		ColumnID:     int64Ptr(1),
		CategoryID:   1,
		StartDate:    "2025-01-01",
		EndDate:      "2025-01-10",
		TotalSeconds: 28800,
		Position:     0,
	}
	if _, err := d.CreateTask(task); err != nil {
		t.Fatalf("CreateTask setup: %v", err)
	}
	return d
}

func int64Ptr(v int64) *int64 { return &v }

func TestCreateTask(t *testing.T) {
	d := setupTestDB(t)

	task := models.Task{
		Title:        "New task",
		Description:  "Description",
		ColumnID:     int64Ptr(1),
		CategoryID:   1,
		StartDate:    "2025-06-01",
		EndDate:      "2025-06-05",
		TotalSeconds: 18000,
	}
	created, err := d.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	if created.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if created.Title != "New task" {
		t.Errorf("Title = %q, want %q", created.Title, "New task")
	}
	if created.Position != 0 {
		t.Errorf("Position = %d, want 0", created.Position)
	}
	if created.ColumnID == nil || *created.ColumnID != 1 {
		t.Errorf("ColumnID = %v, want 1", created.ColumnID)
	}
}

func TestGetBoardTasks(t *testing.T) {
	d := setupTestDBWithData(t)

	tasks, total, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks failed: %v", err)
	}

	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Title != "Test task" {
		t.Errorf("Title = %q, want 'Test task'", tasks[0].Title)
	}
	if tasks[0].CategoryName != "Sin categoría" {
		t.Errorf("CategoryName = %q, want 'Sin categoría'", tasks[0].CategoryName)
	}
}

func TestGetBoardTasks_Empty(t *testing.T) {
	d := setupTestDB(t)

	tasks, total, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks failed: %v", err)
	}

	if total != 0 {
		t.Errorf("total = %d, want 0", total)
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestGetBoardTasks_ArchivedFiltered(t *testing.T) {
	d := setupTestDB(t)

	// Create a non-archived task in a column
	task := models.Task{
		Title:      "Active task",
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-10",
	}
	_, err := d.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	// Archive it
	if err := d.ArchiveTask(1); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}

	// Should not appear in board tasks
	tasks, total, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	if total != 0 {
		t.Errorf("expected 0 board tasks (archived hidden), got %d", total)
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestGetBacklogTasks(t *testing.T) {
	d := setupTestDB(t)

	// Create a backlog task (no column_id, in_backlog=true)
	task := models.Task{
		Title:      "Backlog task",
		CategoryID: 1,
		InBacklog:  true,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-10",
	}
	if _, err := d.CreateTask(task); err != nil {
		t.Fatalf("CreateTask backlog: %v", err)
	}

	tasks, total, err := d.GetBacklogTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBacklogTasks: %v", err)
	}

	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 backlog task, got %d", len(tasks))
	}
	if tasks[0].Title != "Backlog task" {
		t.Errorf("Title = %q, want 'Backlog task'", tasks[0].Title)
	}
}

func TestUpdateTask(t *testing.T) {
	d := setupTestDBWithData(t)

	updated := models.Task{
		Title:        "Updated task",
		Description:  "Updated desc",
		ColumnID:     int64Ptr(2),
		CategoryID:   1,
		StartDate:    "2025-02-01",
		EndDate:      "2025-02-10",
		TotalSeconds: 36000,
	}
	if err := d.UpdateTask(1, updated); err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}

	tasks, _, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks failed: %v", err)
	}

	if len(tasks) != 1 {
		t.Fatalf("expected 1 task, got %d", len(tasks))
	}
	if tasks[0].Title != "Updated task" {
		t.Errorf("Title = %q, want 'Updated task'", tasks[0].Title)
	}
	if tasks[0].Description != "Updated desc" {
		t.Errorf("Description = %q, want 'Updated desc'", tasks[0].Description)
	}
}

func TestDescriptionAuditDoesNotStoreHTML(t *testing.T) {
	d := setupTestDBWithData(t)
	task := models.Task{
		Title:       "HTML audit",
		Description: "<p>old <strong>html</strong></p>",
		ColumnID:    int64Ptr(1),
		CategoryID:  1,
		StartDate:   "2025-01-01",
		EndDate:     "2025-01-02",
	}
	created, err := d.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	task.ID = created.ID
	task.Description = "<p>new <em>html</em></p>"
	if err := d.UpdateTask(task.ID, task); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}

	changes, err := d.GetTaskChanges(task.ID, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	found := false
	for _, change := range changes {
		if change.ChangeType == "update" && change.Field == "description" {
			found = true
			if change.OldValue != "" || change.NewValue != "" {
				t.Errorf("description audit stored values: old=%q new=%q", change.OldValue, change.NewValue)
			}
		}
	}
	if !found {
		t.Error("expected a description update audit entry")
	}
}

func TestDeleteTask(t *testing.T) {
	d := setupTestDBWithData(t)

	if err := d.DeleteTask(1); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	tasks, total, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks failed: %v", err)
	}

	if total != 0 {
		t.Errorf("total = %d, want 0", total)
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}
}

func TestArchiveTask(t *testing.T) {
	d := setupTestDBWithData(t)

	if err := d.ArchiveTask(1); err != nil {
		t.Fatalf("ArchiveTask failed: %v", err)
	}

	// Verify by checking changes
	changes, err := d.GetTaskChanges(1, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges failed: %v", err)
	}

	found := false
	for _, ch := range changes {
		if ch.ChangeType == "archive" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'archive' change type in audit log")
	}
}

func TestDuplicateTask(t *testing.T) {
	d := setupTestDBWithData(t)

	dup, err := d.DuplicateTask(1)
	if err != nil {
		t.Fatalf("DuplicateTask failed: %v", err)
	}

	if dup.Title != "Copia de Test task" {
		t.Errorf("Title = %q, want 'Copia de Test task'", dup.Title)
	}
	if dup.ID == 0 {
		t.Error("expected non-zero ID for duplicate")
	}

	// Verify both tasks exist
	tasks, total, _ := d.GetBoardTasks(models.TaskFilter{})
	if total != 2 {
		t.Errorf("total = %d, want 2", total)
	}
	if len(tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(tasks))
	}
}

func TestMoveTask(t *testing.T) {
	d := setupTestDB(t)

	// Create 2 tasks in column 1
	t1 := models.Task{Title: "Task A", ColumnID: int64Ptr(1), CategoryID: 1, StartDate: "2025-01-01", EndDate: "2025-01-10"}
	t2 := models.Task{Title: "Task B", ColumnID: int64Ptr(1), CategoryID: 1, StartDate: "2025-01-01", EndDate: "2025-01-10"}
	if _, err := d.CreateTask(t1); err != nil {
		t.Fatalf("CreateTask A: %v", err)
	}
	if _, err := d.CreateTask(t2); err != nil {
		t.Fatalf("CreateTask B: %v", err)
	}

	// Move task 1 to column 2 at position 0
	if err := d.MoveTask(1, int64Ptr(2), 0); err != nil {
		t.Fatalf("MoveTask failed: %v", err)
	}

	// Verify the move
	// Task 1 should now be in column 2
	tasks, _, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}

	var found bool
	for _, tsk := range tasks {
		if tsk.ID == 1 {
			found = true
			if tsk.ColumnID == nil || *tsk.ColumnID != 2 {
				t.Errorf("Task 1 ColumnID = %v, want 2", tsk.ColumnID)
			}
		}
	}
	if !found {
		t.Error("task 1 not found after move")
	}

	// The move must be recorded in the audit log.
	changes, err := d.GetTaskChanges(1, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	var logged bool
	for _, ch := range changes {
		if ch.ChangeType == "move" && ch.Field == "column_id" {
			logged = true
			if ch.OldValue != "Pendiente" || ch.NewValue != "En curso" {
				t.Errorf("move log = %q -> %q, want 'Pendiente' -> 'En curso'", ch.OldValue, ch.NewValue)
			}
		}
	}
	if !logged {
		t.Error("move change not logged in task_changes")
	}
}

func TestMoveTask_UpdatesInBacklog(t *testing.T) {
	d := setupTestDB(t)

	// Backlog task (column nil, in_backlog = true) moved to a column.
	if _, err := d.CreateTask(models.Task{
		Title: "Backlog task", CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10", InBacklog: true,
	}); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if err := d.MoveTask(1, int64Ptr(1), 0); err != nil {
		t.Fatalf("MoveTask to column: %v", err)
	}

	var columnID sql.NullInt64
	var inBacklog bool
	if err := d.conn.QueryRow("SELECT column_id, in_backlog FROM tasks WHERE id=1").Scan(&columnID, &inBacklog); err != nil {
		t.Fatalf("query task: %v", err)
	}
	if !columnID.Valid || columnID.Int64 != 1 {
		t.Errorf("column_id = %v, want 1", columnID)
	}
	if inBacklog {
		t.Error("in_backlog = true after moving to column, want false")
	}

	// Board task moved back to backlog (column nil).
	if err := d.MoveTask(1, nil, 0); err != nil {
		t.Fatalf("MoveTask to backlog: %v", err)
	}
	if err := d.conn.QueryRow("SELECT column_id, in_backlog FROM tasks WHERE id=1").Scan(&columnID, &inBacklog); err != nil {
		t.Fatalf("query task: %v", err)
	}
	if columnID.Valid {
		t.Errorf("column_id = %v, want NULL", columnID)
	}
	if !inBacklog {
		t.Error("in_backlog = false after moving to backlog, want true")
	}
}

func TestGetTaskStats(t *testing.T) {
	d := setupTestDB(t)

	task, err := d.CreateTask(models.Task{
		Title: "Stats task", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	for i := 0; i < 10; i++ {
		day := fmt.Sprintf("2025-01-%02d", i+1)
		if _, err := d.AddTaskTime(task.ID, 28800, day, "manual"); err != nil {
			t.Fatalf("AddTaskTime day %d: %v", i+1, err)
		}
	}

	stats, err := d.GetTaskStats("2025-01-01", "2025-01-10", false)
	if err != nil {
		t.Fatalf("GetTaskStats failed: %v", err)
	}
	if stats.Total != 80.0 {
		t.Errorf("Total = %f, want 80", stats.Total)
	}
	if len(stats.Top5) != 1 {
		t.Errorf("Top5 len = %d, want 1", len(stats.Top5))
	}
	if len(stats.DailyBreakdown) != 10 {
		t.Errorf("DailyBreakdown len = %d, want 10", len(stats.DailyBreakdown))
	}
	for _, day := range stats.DailyBreakdown {
		if day.Hours != 8.0 {
			t.Errorf("day %s hours = %f, want 8", day.Date, day.Hours)
		}
	}
	if len(stats.ExcessDays) != 0 || len(stats.ExcessTasks) != 0 {
		t.Errorf("expected no excess at exactly 8h/day, got tasks=%d days=%d",
			len(stats.ExcessTasks), len(stats.ExcessDays))
	}
}

func TestGetTaskStats_FiltersBacklogAndUsesRealDays(t *testing.T) {
	d := setupTestDB(t)

	board, err := d.CreateTask(models.Task{
		Title: "Board", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-02",
	})
	if err != nil {
		t.Fatalf("CreateTask board: %v", err)
	}
	for _, day := range []string{"2025-01-01", "2025-01-02"} {
		if _, err := d.AddTaskTime(board.ID, 28800, day, "manual"); err != nil {
			t.Fatalf("AddTaskTime board: %v", err)
		}
	}
	backlog, err := d.CreateTask(models.Task{
		Title: "Backlog", CategoryID: 1, InBacklog: true,
		StartDate: "2025-01-01", EndDate: "2025-01-01",
	})
	if err != nil {
		t.Fatalf("CreateTask backlog: %v", err)
	}
	if _, err := d.AddTaskTime(backlog.ID, 72000, "2025-01-01", "manual"); err != nil {
		t.Fatalf("AddTaskTime backlog: %v", err)
	}

	boardStats, err := d.GetTaskStats("2025-01-01", "2025-01-10", false)
	if err != nil {
		t.Fatalf("GetTaskStats board: %v", err)
	}
	if boardStats.Total != 16.0 {
		t.Errorf("board total = %f, want 16", boardStats.Total)
	}
	if len(boardStats.DailyBreakdown) != 10 || boardStats.DailyBreakdown[0].Hours != 8.0 || boardStats.DailyBreakdown[1].Hours != 8.0 {
		t.Errorf("board daily = %+v, want 10 days with two 8h days", boardStats.DailyBreakdown)
	}
	for _, day := range boardStats.DailyBreakdown[2:] {
		if day.Hours != 0 {
			t.Errorf("empty board day %s = %f h, want 0", day.Date, day.Hours)
		}
	}
	if len(boardStats.ExcessTasks) != 0 || len(boardStats.ExcessDays) != 0 {
		t.Errorf("board should have no excess: tasks=%d days=%d", len(boardStats.ExcessTasks), len(boardStats.ExcessDays))
	}

	all, err := d.GetTaskStats("2025-01-01", "2025-01-10", true)
	if err != nil {
		t.Fatalf("GetTaskStats all: %v", err)
	}
	if all.Total != 36.0 {
		t.Errorf("all total = %f, want 36", all.Total)
	}
	if len(all.ExcessTasks) != 1 || all.ExcessTasks[0].Title != "Backlog" {
		t.Errorf("all excess tasks = %+v, want backlog task", all.ExcessTasks)
	}
	if len(all.ExcessDays) != 1 || all.ExcessDays[0].Date != "2025-01-01" || all.ExcessDays[0].Excess != 20.0 {
		t.Errorf("all excess days = %+v, want 20h on 2025-01-01", all.ExcessDays)
	}
}

func TestGetTaskStats_ExcessUsesWorkedDays(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Heavy", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	entries := []struct {
		day     string
		seconds int
	}{
		{"2025-01-01", 16 * 3600},
		{"2025-01-02", 12 * 3600},
		{"2025-01-03", 12 * 3600},
	}
	for _, e := range entries {
		if _, err := d.AddTaskTime(task.ID, e.seconds, e.day, "manual"); err != nil {
			t.Fatalf("AddTaskTime %s: %v", e.day, err)
		}
	}

	stats, err := d.GetTaskStats("2025-01-01", "2025-01-10", false)
	if err != nil {
		t.Fatalf("GetTaskStats: %v", err)
	}
	if len(stats.DailyBreakdown) != 10 {
		t.Fatalf("DailyBreakdown len = %d, want 10", len(stats.DailyBreakdown))
	}
	if stats.DailyBreakdown[0].Hours != 16.0 || stats.DailyBreakdown[1].Hours != 12.0 ||
		stats.DailyBreakdown[2].Hours != 12.0 || stats.DailyBreakdown[3].Hours != 0 {
		t.Errorf("DailyBreakdown = %+v, want 16/12/12/0...", stats.DailyBreakdown[:4])
	}
	if len(stats.Top5) != 1 || stats.Top5[0].Hours != 40.0 {
		t.Errorf("Top5 = %+v, want 40h", stats.Top5)
	}
	if len(stats.ExcessTasks) != 1 {
		t.Fatalf("excess tasks = %+v, want 1", stats.ExcessTasks)
	}
	if stats.ExcessTasks[0].DailyAvg < 13.33 || stats.ExcessTasks[0].DailyAvg > 13.34 {
		t.Errorf("excess task daily avg = %f, want ~13.33", stats.ExcessTasks[0].DailyAvg)
	}
	if stats.ExcessTasks[0].Excess < 15.9 || stats.ExcessTasks[0].Excess > 16.1 {
		t.Errorf("excess tasks = %+v, want ~16h excess", stats.ExcessTasks)
	}
	if len(stats.ExcessDays) != 3 {
		t.Errorf("excess days = %+v, want 3 days", stats.ExcessDays)
	}
}

func TestGetTaskChanges(t *testing.T) {
	d := setupTestDBWithData(t)

	changes, err := d.GetTaskChanges(1, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges failed: %v", err)
	}

	if len(changes) == 0 {
		t.Fatal("expected at least 1 change entry")
	}
	if changes[0].ChangeType != "create" {
		t.Errorf("ChangeType = %q, want 'create'", changes[0].ChangeType)
	}
	if changes[0].TaskID != 1 {
		t.Errorf("TaskID = %d, want 1", changes[0].TaskID)
	}
}

func TestGetTaskChanges_Pagination(t *testing.T) {
	d := setupTestDBWithData(t)

	// Get first page (limit=1)
	changes, err := d.GetTaskChanges(1, 1, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges failed: %v", err)
	}
	if len(changes) != 1 {
		t.Errorf("len(changes) = %d, want 1", len(changes))
	}
}
