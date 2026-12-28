package db

import (
	"database/sql"
	"fmt"
	"time"
)

// migration represents a single versioned schema or data change.
type migration struct {
	version int
	sql     string
}

// migrations is the ordered list of all database migrations.
// Add new migrations at the end. Never modify existing migrations.
//
// v1 is the normalized baseline for fresh databases: there are no released
// databases from the previous incremental migrations, so the schema already
// stores seconds-based durations and has no legacy user_name or window
// geometry settings. The default settings are seeded here; the default columns
// and category are created at startup by EnsureDefaults, localized to the
// initial UI language.
var migrations = []migration{
	{
		version: 1,
		sql: `
		CREATE TABLE columns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			position INTEGER NOT NULL DEFAULT 0,
			color TEXT NOT NULL DEFAULT '#6B7280',
			sort_default TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);

		CREATE TABLE categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			color TEXT NOT NULL DEFAULT '#6B7280',
			icon TEXT NOT NULL DEFAULT '📋',
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);

		CREATE TABLE settings (
			key TEXT PRIMARY KEY NOT NULL,
			value TEXT NOT NULL DEFAULT ''
		);

		CREATE TABLE tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			column_id INTEGER,
			category_id INTEGER NOT NULL DEFAULT 1,
			start_date TEXT NOT NULL,
			end_date TEXT NOT NULL,
			total_seconds INTEGER NOT NULL DEFAULT 0,
			position INTEGER NOT NULL DEFAULT 0,
			in_backlog INTEGER NOT NULL DEFAULT 0,
			archived INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (column_id) REFERENCES columns(id) ON DELETE SET NULL,
			FOREIGN KEY (category_id) REFERENCES categories(id)
		);

		CREATE TABLE task_changes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL,
			change_type TEXT NOT NULL,
			field TEXT,
			old_value TEXT,
			new_value TEXT,
			changed_at TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
		);

		CREATE INDEX idx_tasks_column ON tasks(column_id);
		CREATE INDEX idx_tasks_category ON tasks(category_id);
		CREATE INDEX idx_tasks_archived ON tasks(archived);
		CREATE INDEX idx_tasks_backlog ON tasks(in_backlog, archived);
		CREATE INDEX idx_tasks_dates ON tasks(start_date, end_date);
		CREATE INDEX idx_tasks_position ON tasks(position);
		CREATE INDEX idx_tasks_title ON tasks(title);
		CREATE INDEX idx_tasks_search_cover ON tasks(title, description);
		CREATE INDEX idx_task_changes_task ON task_changes(task_id);

		INSERT INTO settings (key, value) VALUES
			('hours_per_day', '8'),
			('duration_format', '1h 30min'),
			('theme', 'system');`,
	},
	{
		version: 2,
		sql: `
		CREATE TABLE task_time_entries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			task_id INTEGER NOT NULL,
			seconds INTEGER NOT NULL CHECK (seconds > 0),
			work_date TEXT NOT NULL,
			recorded_at TEXT NOT NULL,
			source TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'timer')),
			FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
		);

		CREATE INDEX idx_time_entries_task ON task_time_entries(task_id, work_date);
		CREATE INDEX idx_time_entries_date ON task_time_entries(work_date);

		UPDATE tasks SET total_seconds = 0;`,
	},
	{
		version: 3,
		sql: `
		ALTER TABLE tasks ADD COLUMN assignee TEXT NOT NULL DEFAULT '';
		ALTER TABLE task_changes ADD COLUMN actor TEXT NOT NULL DEFAULT '';

		CREATE INDEX idx_tasks_assignee ON tasks(assignee);`,
	},
}

// Migrate runs all pending migrations in order.
func (d *DB) Migrate() error {
	// Create the schema_version table if it doesn't exist
	_, err := d.conn.Exec(`CREATE TABLE IF NOT EXISTS schema_version (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL
	)`)
	if err != nil {
		return fmt.Errorf("create schema_version: %w", err)
	}

	// Get the current version
	var currentVersion int
	err = d.conn.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("get current version: %w", err)
	}

	// Apply pending migrations
	for _, m := range migrations {
		if m.version <= currentVersion {
			continue
		}

		err := d.withTx(func(tx *sql.Tx) error {
			if _, err := tx.Exec(m.sql); err != nil {
				return fmt.Errorf("migration %d: %w", m.version, err)
			}
			if _, err := tx.Exec(
				"INSERT INTO schema_version (version, applied_at) VALUES (?, ?)",
				m.version, time.Now().UTC().Format(time.RFC3339),
			); err != nil {
				return fmt.Errorf("record migration %d: %w", m.version, err)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	return nil
}
