package db

import (
	"testing"

	"task-todo/internal/models"
)

// GetAllTasks has no scope restriction, so the generated query must omit the
// WHERE clause when there are no filters (regression for `scope all`).
func TestGetAllTasksWithoutFilters(t *testing.T) {
	d := setupTestDB(t)

	col := int64(1)
	if _, err := d.CreateTask(models.Task{Title: "board", ColumnID: &col, CategoryID: 1, StartDate: "2025-01-01", EndDate: "2025-01-02"}); err != nil {
		t.Fatalf("create board task: %v", err)
	}
	if _, err := d.CreateTask(models.Task{Title: "backlog", CategoryID: 1, StartDate: "2025-01-01", EndDate: "2025-01-02"}); err != nil {
		t.Fatalf("create backlog task: %v", err)
	}
	archived, err := d.CreateTask(models.Task{Title: "archived", ColumnID: &col, CategoryID: 1, StartDate: "2025-01-01", EndDate: "2025-01-02"})
	if err != nil {
		t.Fatalf("create archived task: %v", err)
	}
	if err := d.ArchiveTask(archived.ID); err != nil {
		t.Fatalf("archive task: %v", err)
	}

	tasks, total, err := d.GetAllTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetAllTasks: %v", err)
	}
	if total != 3 || len(tasks) != 3 {
		t.Fatalf("GetAllTasks returned total=%d len=%d, want 3", total, len(tasks))
	}

	// Filters still apply with scope all.
	filtered, filteredTotal, err := d.GetAllTasks(models.TaskFilter{Search: "backlog"})
	if err != nil {
		t.Fatalf("GetAllTasks filtered: %v", err)
	}
	if filteredTotal != 1 || len(filtered) != 1 || filtered[0].Title != "backlog" {
		t.Fatalf("GetAllTasks filtered = %+v total=%d", filtered, filteredTotal)
	}
}
