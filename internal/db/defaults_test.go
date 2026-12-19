package db

import "testing"

func newMigratedDB(t *testing.T) *DB {
	t.Helper()
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return d
}

func TestEnsureDefaults_Localized(t *testing.T) {
	cases := []struct {
		locale   string
		category string
		columns  []string
	}{
		{locale: "es", category: "Sin categoría", columns: []string{"Pendiente", "En curso", "Hecho"}},
		{locale: "es_MX", category: "Sin categoría", columns: []string{"Pendiente", "En curso", "Hecho"}},
		{locale: "en", category: "No category", columns: []string{"Pending", "In progress", "Done"}},
		{locale: "pt-BR", category: "Sem categoria", columns: []string{"Pendente", "Em andamento", "Concluído"}},
		// Unsupported locales fall back to English, matching the UI locale.
		{locale: "fr-FR", category: "No category", columns: []string{"Pending", "In progress", "Done"}},
		{locale: "", category: "No category", columns: []string{"Pending", "In progress", "Done"}},
	}

	for _, tc := range cases {
		t.Run(tc.locale, func(t *testing.T) {
			d := newMigratedDB(t)
			if err := d.EnsureDefaults(tc.locale); err != nil {
				t.Fatalf("EnsureDefaults: %v", err)
			}

			cats, err := d.GetCategories()
			if err != nil {
				t.Fatalf("GetCategories: %v", err)
			}
			if len(cats) != 1 {
				t.Fatalf("categories = %d, want 1", len(cats))
			}
			if cats[0].ID != 1 || cats[0].Name != tc.category {
				t.Errorf("category = (id=%d, %q), want (1, %q)", cats[0].ID, cats[0].Name, tc.category)
			}

			cols, err := d.GetColumns()
			if err != nil {
				t.Fatalf("GetColumns: %v", err)
			}
			if len(cols) != len(tc.columns) {
				t.Fatalf("columns = %d, want %d", len(cols), len(tc.columns))
			}
			for i, want := range tc.columns {
				if cols[i].Name != want || cols[i].Position != i {
					t.Errorf("col[%d] = (%q, pos=%d), want (%q, pos=%d)",
						i, cols[i].Name, cols[i].Position, want, i)
				}
			}
		})
	}
}

func TestEmptyCollectionsAreNonNil(t *testing.T) {
	d := newMigratedDB(t)

	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns: %v", err)
	}
	if cols == nil {
		t.Error("GetColumns returned nil slice")
	}
	cats, err := d.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories: %v", err)
	}
	if cats == nil {
		t.Error("GetCategories returned nil slice")
	}
	changes, err := d.GetTaskChanges(1, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	if changes == nil {
		t.Error("GetTaskChanges returned nil slice")
	}
	stats, err := d.GetTaskStats("2025-01-01", "2025-01-02", true)
	if err != nil {
		t.Fatalf("GetTaskStats: %v", err)
	}
	if stats.DailyBreakdown == nil || stats.CategoryDist == nil || stats.Top5 == nil ||
		stats.ExcessTasks == nil || stats.ExcessDays == nil {
		t.Error("GetTaskStats returned nil slices")
	}
}

func TestEnsureDefaults_IdempotentAndDoesNotOverwrite(t *testing.T) {
	d := newMigratedDB(t)
	if err := d.EnsureDefaults("es"); err != nil {
		t.Fatalf("first EnsureDefaults: %v", err)
	}
	// A later startup with another locale must not rename existing data.
	if err := d.EnsureDefaults("en"); err != nil {
		t.Fatalf("second EnsureDefaults: %v", err)
	}

	cats, err := d.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories: %v", err)
	}
	if len(cats) != 1 || cats[0].Name != "Sin categoría" {
		t.Errorf("categories after second ensure = %+v, want one 'Sin categoría'", cats)
	}
	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns: %v", err)
	}
	if len(cols) != 3 || cols[0].Name != "Pendiente" {
		t.Errorf("columns after second ensure = %+v, want Spanish defaults", cols)
	}
}

func TestEnsureDefaults_DoesNotReseedAfterDeletingAllColumns(t *testing.T) {
	d := newMigratedDB(t)
	if err := d.EnsureDefaults("es"); err != nil {
		t.Fatalf("first EnsureDefaults: %v", err)
	}
	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns: %v", err)
	}
	for _, col := range cols {
		if err := d.DeleteColumn(col.ID); err != nil {
			t.Fatalf("DeleteColumn(%d): %v", col.ID, err)
		}
	}

	// Next startup with another locale must not resurrect default columns.
	if err := d.EnsureDefaults("en"); err != nil {
		t.Fatalf("second EnsureDefaults: %v", err)
	}
	cols, err = d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns after restart: %v", err)
	}
	if len(cols) != 0 {
		t.Errorf("columns after restart = %+v, want none", cols)
	}
	cats, err := d.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories: %v", err)
	}
	if len(cats) != 1 || cats[0].Name != "Sin categoría" {
		t.Errorf("categories after restart = %+v, want one 'Sin categoría'", cats)
	}
}

func TestEnsureDefaults_RespectsExistingColumns(t *testing.T) {
	d := newMigratedDB(t)
	// An existing database with user-customised columns is left untouched.
	if _, err := d.CreateColumn("Custom", "#000000", ""); err != nil {
		t.Fatalf("CreateColumn: %v", err)
	}
	if err := d.EnsureDefaults("en"); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}
	cols, err := d.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns: %v", err)
	}
	if len(cols) != 1 || cols[0].Name != "Custom" {
		t.Errorf("columns = %+v, want only the existing custom column", cols)
	}
	cats, err := d.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories: %v", err)
	}
	if len(cats) != 1 || cats[0].Name != "No category" {
		t.Errorf("categories = %+v, want one English default", cats)
	}
}
