package db

import "testing"

// TestMigrate_V1CreatesBaselineSchema checks that a fresh database is created
// directly with the consolidated v1 schema: seconds-based durations, default
// settings and no legacy settings. Default columns/category are seeded at
// startup by EnsureDefaults.
func TestMigrate_V1CreatesBaselineSchema(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { d.Close() })

	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	// Migrate must be idempotent.
	if err := d.Migrate(); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	var version int
	if err := d.conn.QueryRow("SELECT MAX(version) FROM schema_version").Scan(&version); err != nil {
		t.Fatalf("query schema_version: %v", err)
	}
	if version != 2 {
		t.Errorf("schema version = %d, want 2", version)
	}

	for _, table := range []string{"columns", "categories", "settings", "tasks", "task_changes", "task_time_entries"} {
		var count int
		if err := d.conn.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&count); err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if count != 1 {
			t.Errorf("table %s missing", table)
		}
	}

	// Durations are stored in seconds from the start.
	if _, err := d.conn.Exec("SELECT total_seconds FROM tasks LIMIT 1"); err != nil {
		t.Errorf("total_seconds missing: %v", err)
	}
	if _, err := d.conn.Exec("SELECT total_minutes FROM tasks LIMIT 1"); err == nil {
		t.Error("legacy total_minutes column should not exist")
	}

	// The migration must not seed locale-dependent data.
	var columns, categories int
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM columns").Scan(&columns); err != nil {
		t.Fatalf("count columns: %v", err)
	}
	if columns != 0 {
		t.Errorf("columns after migrate = %d, want 0", columns)
	}
	if err := d.conn.QueryRow("SELECT COUNT(*) FROM categories").Scan(&categories); err != nil {
		t.Fatalf("count categories: %v", err)
	}
	if categories != 0 {
		t.Errorf("categories after migrate = %d, want 0", categories)
	}

	for _, key := range []string{"hours_per_day", "duration_format", "theme"} {
		var count int
		if err := d.conn.QueryRow("SELECT COUNT(*) FROM settings WHERE key = ?", key).Scan(&count); err != nil {
			t.Fatalf("count setting %s: %v", key, err)
		}
		if count != 1 {
			t.Errorf("default setting %s missing", key)
		}
	}
	var legacySettings int
	if err := d.conn.QueryRow(
		"SELECT COUNT(*) FROM settings WHERE key IN ('user_name', 'window_width', 'window_height')",
	).Scan(&legacySettings); err != nil {
		t.Fatalf("count legacy settings: %v", err)
	}
	if legacySettings != 0 {
		t.Errorf("legacy settings rows = %d, want 0", legacySettings)
	}

	// Defaults are created at startup, once the initial locale is known.
	if err := d.EnsureDefaults("es"); err != nil {
		t.Fatalf("EnsureDefaults: %v", err)
	}

	// Foreign keys are enforced and defaults allow inserting a minimal task.
	if _, err := d.conn.Exec(
		"INSERT INTO tasks (title, start_date, end_date, category_id) VALUES ('bad', '2025-01-01', '2025-01-02', 999)",
	); err == nil {
		t.Error("expected foreign key error for unknown category")
	}
	if _, err := d.conn.Exec(
		"INSERT INTO tasks (title, start_date, end_date) VALUES ('ok', '2025-01-01', '2025-01-02')",
	); err != nil {
		t.Errorf("insert minimal task: %v", err)
	}
}
