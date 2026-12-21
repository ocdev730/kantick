package db

import (
	"errors"
	"testing"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

func TestGetColumns_Initial(t *testing.T) {
	d := setupTestDB(t)

	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns failed: %v", err)
	}

	if len(cols) != 3 {
		t.Fatalf("expected 3 initial columns, got %d", len(cols))
	}

	expected := []struct {
		name string
		pos  int
	}{
		{"Pendiente", 0},
		{"En curso", 1},
		{"Hecho", 2},
	}
	for i, exp := range expected {
		if cols[i].Name != exp.name {
			t.Errorf("col[%d].Name = %q, want %q", i, cols[i].Name, exp.name)
		}
		if cols[i].Position != exp.pos {
			t.Errorf("col[%d].Position = %d, want %d", i, cols[i].Position, exp.pos)
		}
	}
}

func TestCreateColumn(t *testing.T) {
	d := setupTestDB(t)

	col, err := d.CreateColumn("Test", "#FF0000", "recent")
	if err != nil {
		t.Fatalf("CreateColumn failed: %v", err)
	}

	if col.Name != "Test" {
		t.Errorf("Name = %q, want %q", col.Name, "Test")
	}
	if col.Color != "#FF0000" {
		t.Errorf("Color = %q, want %q", col.Color, "#FF0000")
	}
	if col.SortDefault != "recent" {
		t.Errorf("SortDefault = %q, want %q", col.SortDefault, "recent")
	}
	if col.Position != 3 {
		t.Errorf("Position = %d, want %d (at end)", col.Position, 3)
	}
	if col.ID == 0 {
		t.Error("expected non-zero ID")
	}

	// Verify total count is 4
	cols, _ := d.GetColumns()
	if len(cols) != 4 {
		t.Errorf("expected 4 columns total, got %d", len(cols))
	}
}

func TestUpdateColumn(t *testing.T) {
	d := setupTestDB(t)

	if err := d.UpdateColumn(1, "Updated", "#00FF00", "oldest"); err != nil {
		t.Fatalf("UpdateColumn failed: %v", err)
	}

	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns failed: %v", err)
	}

	found := false
	for _, c := range cols {
		if c.ID == 1 {
			found = true
			if c.Name != "Updated" {
				t.Errorf("Name = %q, want %q", c.Name, "Updated")
			}
			if c.Color != "#00FF00" {
				t.Errorf("Color = %q, want %q", c.Color, "#00FF00")
			}
			if c.SortDefault != "oldest" {
				t.Errorf("SortDefault = %q, want %q", c.SortDefault, "oldest")
			}
		}
	}
	if !found {
		t.Error("column ID 1 not found after update")
	}
}

func TestDeleteColumn(t *testing.T) {
	d := setupTestDB(t)

	col, err := d.CreateColumn("Temp", "#FFF", "")
	if err != nil {
		t.Fatalf("CreateColumn failed: %v", err)
	}

	if err := d.DeleteColumn(col.ID); err != nil {
		t.Fatalf("DeleteColumn failed: %v", err)
	}

	cols, _ := d.GetColumns()
	if len(cols) != 3 {
		t.Errorf("expected 3 columns after delete, got %d", len(cols))
	}
}

func TestDeleteColumn_LastColumn(t *testing.T) {
	d := setupTestDBWithData(t)

	// Delete 2 columns, leaving 1
	if err := d.DeleteColumn(3); err != nil {
		t.Fatalf("delete col 3: %v", err)
	}
	if err := d.DeleteColumn(2); err != nil {
		t.Fatalf("delete col 2: %v", err)
	}

	// The last remaining column can be deleted too.
	if err := d.DeleteColumn(1); err != nil {
		t.Fatalf("delete last column: %v", err)
	}

	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns: %v", err)
	}
	if len(cols) != 0 {
		t.Errorf("expected 0 columns, got %d", len(cols))
	}

	// Its tasks fall back to the backlog instead of being deleted.
	tasks, total, err := d.GetBacklogTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBacklogTasks: %v", err)
	}
	if total != 1 || len(tasks) != 1 {
		t.Errorf("backlog tasks = %d (total %d), want 1", len(tasks), total)
	}
}

func TestReorderColumns(t *testing.T) {
	d := setupTestDB(t)

	// Reverse the order
	if err := d.ReorderColumns([]int64{3, 2, 1}); err != nil {
		t.Fatalf("ReorderColumns failed: %v", err)
	}

	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns failed: %v", err)
	}

	if len(cols) != 3 {
		t.Fatalf("expected 3 columns, got %d", len(cols))
	}
	if cols[0].ID != 3 {
		t.Errorf("cols[0].ID = %d, want 3", cols[0].ID)
	}
	if cols[1].ID != 2 {
		t.Errorf("cols[1].ID = %d, want 2", cols[1].ID)
	}
	if cols[2].ID != 1 {
		t.Errorf("cols[2].ID = %d, want 1", cols[2].ID)
	}
}

func TestGetColumns_OrderByPosition(t *testing.T) {
	d := setupTestDB(t)

	// Create a new column at the end (position 3)
	_, err := d.CreateColumn("New", "#000", "")
	if err != nil {
		t.Fatalf("CreateColumn failed: %v", err)
	}

	cols, _ := d.GetColumns()
	if len(cols) != 4 {
		t.Fatalf("expected 4 columns, got %d", len(cols))
	}

	// Verify ascending position order
	for i := 1; i < len(cols); i++ {
		if cols[i].Position <= cols[i-1].Position {
			t.Errorf("columns not in position order: cols[%d].Position=%d <= cols[%d].Position=%d",
				i, cols[i].Position, i-1, cols[i-1].Position)
		}
	}
}

func TestCreateColumn_RejectsInvalidSort(t *testing.T) {
	d := setupTestDB(t)
	wantErr := apperr.New(apperr.CodeColumnSortInvalid, "")

	if _, err := d.CreateColumn("Col", "#fff", "bogus"); !errors.Is(err, wantErr) {
		t.Errorf("CreateColumn invalid sort error = %v, want column_sort_invalid", err)
	}
	if err := d.UpdateColumn(1, "Pendiente", "#EF4444", "bogus"); !errors.Is(err, wantErr) {
		t.Errorf("UpdateColumn invalid sort error = %v, want column_sort_invalid", err)
	}
}

func TestReorderColumns_RejectsInvalidOrders(t *testing.T) {
	d := setupTestDB(t)
	wantErr := apperr.New(apperr.CodeColumnOrderInvalid, "")

	for _, ids := range [][]int64{{1, 1, 2}, {1, 2}, {1, 2, 3, 99}} {
		if err := d.ReorderColumns(ids); !errors.Is(err, wantErr) {
			t.Errorf("ReorderColumns(%v) error = %v, want column_order_invalid", ids, err)
		}
	}

	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns: %v", err)
	}
	for i, c := range cols {
		if c.ID != int64(i+1) || c.Position != i {
			t.Errorf("column %d = {id:%d pos:%d}, want {id:%d pos:%d} (unchanged)", i, c.ID, c.Position, i+1, i)
		}
	}
}
