package db

import (
	"database/sql"
	"fmt"
	"time"

	"task-todo/internal/models"
)

// sqlExecer is satisfied by both *sql.DB and *sql.Tx so audit entries can be
// written in the same transaction as the task mutation they describe.
type sqlExecer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func logChange(exec sqlExecer, actor string, taskID int64, changeType, field, oldVal, newVal string) error {
	_, err := exec.Exec(
		`INSERT INTO task_changes (task_id, change_type, field, old_value, new_value, actor, changed_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		taskID, changeType, field, oldVal, newVal, actor, time.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("log change: %w", err)
	}
	return nil
}

// GetTaskChanges returns paginated audit log entries for a task, newest first.
func (d *DB) GetTaskChanges(taskID int64, limit, offset int) ([]models.TaskChange, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := d.conn.Query(
		`SELECT id, task_id, change_type, field, old_value, new_value, actor, changed_at
		 FROM task_changes WHERE task_id = ?
		 ORDER BY changed_at DESC, id DESC
		 LIMIT ? OFFSET ?`,
		taskID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query changes: %w", err)
	}
	defer rows.Close()

	changes := make([]models.TaskChange, 0)
	for rows.Next() {
		var tc models.TaskChange
		if err := rows.Scan(&tc.ID, &tc.TaskID, &tc.ChangeType,
			&tc.Field, &tc.OldValue, &tc.NewValue, &tc.Actor, &tc.ChangedAt); err != nil {
			return nil, fmt.Errorf("scan change: %w", err)
		}
		changes = append(changes, tc)
	}
	return changes, rows.Err()
}
