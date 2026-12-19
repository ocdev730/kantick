package main

import (
	"testing"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

func TestAppArchiveUnarchiveBindings(t *testing.T) {
	app := setupTestApp(t)
	if _, err := app.CreateTask(models.Task{
		Title:      "Archivable",
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-02",
	}); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if err := app.ArchiveTask(1); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}
	archived, err := app.GetArchivedTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetArchivedTasks: %v", err)
	}
	if archived.Total != 1 {
		t.Errorf("archived total = %d, want 1", archived.Total)
	}
	if err := app.UnarchiveTask(1); err != nil {
		t.Fatalf("UnarchiveTask: %v", err)
	}
	board, err := app.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	if board.Total != 1 {
		t.Errorf("board total after unarchive = %d, want 1", board.Total)
	}
}

func TestAppBindingsFailGracefullyWithoutDatabase(t *testing.T) {
	app := NewApp()
	if app.GetStartupError() != "" {
		t.Errorf("GetStartupError() = %q, want empty", app.GetStartupError())
	}
	app.setStartupError(apperr.CodeDBUnavailable, "db down", errDBUnavailable)
	if app.GetStartupError() == "" {
		t.Error("GetStartupError() should report the startup failure")
	}
	if _, err := app.GetColumns(); err == nil {
		t.Error("GetColumns should return an error when db is unavailable")
	}
	if _, err := app.GetSettings(); err == nil {
		t.Error("GetSettings should return an error when db is unavailable")
	}
	if err := app.UpdateSetting("theme", "dark"); err == nil {
		t.Error("UpdateSetting should return an error when db is unavailable")
	}
	if err := app.ArchiveTask(1); err == nil {
		t.Error("ArchiveTask should return an error when db is unavailable")
	}
}
