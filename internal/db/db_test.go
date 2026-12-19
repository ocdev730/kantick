package db

import (
	"testing"
)

func TestNewAndClose(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New(':memory:') failed: %v", err)
	}
	defer d.Close()

	// Verify the connection is alive
	if d.conn == nil {
		t.Fatal("expected non-nil connection")
	}
}

func TestNew_InvalidPath(t *testing.T) {
	_, err := New("/nonexistent/path/db.sqlite")
	if err == nil {
		t.Fatal("expected error for invalid path, got nil")
	}
}

func TestMigrationsRun(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer d.Close()

	// Run initial migrations
	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	// Verify schema_version has the correct version
	var version int
	err = d.conn.QueryRow("SELECT version FROM schema_version ORDER BY version DESC LIMIT 1").Scan(&version)
	if err != nil {
		t.Fatalf("query schema_version failed: %v", err)
	}
	if version < 1 {
		t.Fatalf("expected version >= 1, got %d", version)
	}
}

func TestSchemaTablesCreated(t *testing.T) {
	d, err := New(":memory:")
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	defer d.Close()
	if err := d.Migrate(); err != nil {
		t.Fatalf("Migrate failed: %v", err)
	}

	tables := []string{"columns", "categories", "settings", "tasks", "task_changes"}
	for _, table := range tables {
		var count int
		err := d.conn.QueryRow(
			"SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?",
			table,
		).Scan(&count)
		if err != nil {
			t.Fatalf("check table %s failed: %v", table, err)
		}
		if count == 0 {
			t.Errorf("table %s not found in schema", table)
		}
	}
}
