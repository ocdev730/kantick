package db

import (
	"errors"
	"testing"

	"task-todo/internal/models"
)

func TestNotFoundSentinels(t *testing.T) {
	d := setupTestDB(t)

	if err := d.UpdateColumn(999, "X", "#000", ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateColumn(999) error = %v, want ErrNotFound", err)
	}
	if err := d.DeleteColumn(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteColumn(999) error = %v, want ErrNotFound", err)
	}
	if err := d.UpdateCategory(999, "X", "#000", "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateCategory(999) error = %v, want ErrNotFound", err)
	}
	if err := d.DeleteCategory(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteCategory(999) error = %v, want ErrNotFound", err)
	}
	if err := d.DeleteCategory(1); !errors.Is(err, ErrDefaultCategory) {
		t.Errorf("DeleteCategory(1) error = %v, want ErrDefaultCategory", err)
	}

	task := models.Task{
		Title:      "X",
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-02",
	}
	if err := d.UpdateTask(999, task); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateTask(999) error = %v, want ErrNotFound", err)
	}
	if err := d.DeleteTask(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("DeleteTask(999) error = %v, want ErrNotFound", err)
	}
	if err := d.ArchiveTask(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("ArchiveTask(999) error = %v, want ErrNotFound", err)
	}
	if err := d.UnarchiveTask(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("UnarchiveTask(999) error = %v, want ErrNotFound", err)
	}
	if err := d.MoveTask(999, nil, 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("MoveTask(999) error = %v, want ErrNotFound", err)
	}
	if _, err := d.DuplicateTask(999); !errors.Is(err, ErrNotFound) {
		t.Errorf("DuplicateTask(999) error = %v, want ErrNotFound", err)
	}
}
