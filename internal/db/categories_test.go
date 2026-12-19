package db

import (
	"errors"
	"testing"
)

func TestGetCategories_Initial(t *testing.T) {
	d := setupTestDB(t)

	cats, err := d.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories failed: %v", err)
	}

	if len(cats) != 1 {
		t.Fatalf("expected 1 default category, got %d", len(cats))
	}
	if cats[0].Name != "Sin categoría" {
		t.Errorf("Name = %q, want 'Sin categoría'", cats[0].Name)
	}
}

func TestCreateCategory(t *testing.T) {
	d := setupTestDB(t)

	cat, err := d.CreateCategory("Work", "#FF0000", "💼")
	if err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	if cat.Name != "Work" {
		t.Errorf("Name = %q, want %q", cat.Name, "Work")
	}
	if cat.Color != "#FF0000" {
		t.Errorf("Color = %q, want %q", cat.Color, "#FF0000")
	}
	if cat.Icon != "💼" {
		t.Errorf("Icon = %q, want %q", cat.Icon, "💼")
	}
	if cat.ID == 0 {
		t.Error("expected non-zero ID")
	}
}

func TestUpdateCategory(t *testing.T) {
	d := setupTestDB(t)

	if err := d.UpdateCategory(1, "Updated", "#00FF00", "🔄"); err != nil {
		t.Fatalf("UpdateCategory failed: %v", err)
	}

	cats, err := d.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories failed: %v", err)
	}

	for _, c := range cats {
		if c.ID == 1 {
			if c.Name != "Updated" {
				t.Errorf("Name = %q, want %q", c.Name, "Updated")
			}
			if c.Color != "#00FF00" {
				t.Errorf("Color = %q, want %q", c.Color, "#00FF00")
			}
			if c.Icon != "🔄" {
				t.Errorf("Icon = %q, want %q", c.Icon, "🔄")
			}
		}
	}
}

func TestDeleteCategory(t *testing.T) {
	d := setupTestDB(t)

	// Create a category, then delete it
	cat, err := d.CreateCategory("Temp", "#FFF", "🗑️")
	if err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	if err := d.DeleteCategory(cat.ID); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}

	cats, _ := d.GetCategories()
	// Should still have the default category
	if len(cats) != 1 {
		t.Errorf("expected 1 category, got %d", len(cats))
	}
}

func TestDeleteCategory_Default(t *testing.T) {
	d := setupTestDB(t)

	err := d.DeleteCategory(1)
	if !errors.Is(err, ErrDefaultCategory) {
		t.Fatalf("DeleteCategory(1) error = %v, want ErrDefaultCategory", err)
	}
}
