package db

import (
	"database/sql"
	"errors"
	"fmt"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

// GetColumns returns all columns ordered by position ascending.
func (d *DB) GetColumns() ([]models.Column, error) {
	rows, err := d.conn.Query(
		"SELECT id, name, position, color, sort_default, created_at FROM columns ORDER BY position ASC",
	)
	if err != nil {
		return nil, fmt.Errorf("query columns: %w", err)
	}
	defer rows.Close()

	cols := make([]models.Column, 0)
	for rows.Next() {
		var c models.Column
		if err := rows.Scan(&c.ID, &c.Name, &c.Position, &c.Color, &c.SortDefault, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan column: %w", err)
		}
		cols = append(cols, c)
	}
	return cols, rows.Err()
}

// CreateColumn adds a new column at the end of the existing list.
func (d *DB) CreateColumn(name, color, sortDefault string) (models.Column, error) {
	name, color, err := validateColumn(name, color, sortDefault)
	if err != nil {
		return models.Column{}, err
	}
	var maxPos int
	err = d.conn.QueryRow("SELECT COALESCE(MAX(position), -1) FROM columns").Scan(&maxPos)
	if err != nil {
		return models.Column{}, fmt.Errorf("get max position: %w", err)
	}

	result, err := d.conn.Exec(
		"INSERT INTO columns (name, position, color, sort_default) VALUES (?, ?, ?, ?)",
		name, maxPos+1, color, sortDefault,
	)
	if err != nil {
		return models.Column{}, fmt.Errorf("insert column: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Column{}, fmt.Errorf("get last insert id: %w", err)
	}

	return models.Column{
		ID:          id,
		Name:        name,
		Position:    maxPos + 1,
		Color:       color,
		SortDefault: sortDefault,
	}, nil
}

// UpdateColumn modifies an existing column's name, color, and sort_default.
func (d *DB) UpdateColumn(id int64, name, color, sortDefault string) error {
	name, color, err := validateColumn(name, color, sortDefault)
	if err != nil {
		return err
	}
	result, err := d.conn.Exec(
		"UPDATE columns SET name=?, color=?, sort_default=? WHERE id=?",
		name, color, sortDefault, id,
	)
	if err != nil {
		return fmt.Errorf("update column %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update column %d rows affected: %w", id, err)
	}
	if affected == 0 {
		return apperr.New(apperr.CodeNotFound, "column %d not found", id)
	}
	return nil
}

// DeleteColumn removes a column by ID, including the last remaining column.
// Tasks in the deleted column are moved to the end of the backlog and every
// move is recorded in the audit log.
func (d *DB) DeleteColumn(id int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		var columnName string
		err := tx.QueryRow("SELECT name FROM columns WHERE id=?", id).Scan(&columnName)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.CodeNotFound, "column %d not found", id)
		}
		if err != nil {
			return fmt.Errorf("get column %d: %w", id, err)
		}

		// Append to the active backlog so the moved tasks do not interleave with
		// existing ones (archived tasks do not take part in the visible order).
		var nextPosition int
		if err := tx.QueryRow(
			"SELECT COALESCE(MAX(position), -1) + 1 FROM tasks WHERE in_backlog=1 AND column_id IS NULL AND archived=0",
		).Scan(&nextPosition); err != nil {
			return fmt.Errorf("get backlog max position: %w", err)
		}

		rows, err := tx.Query("SELECT id FROM tasks WHERE column_id=? ORDER BY position ASC, id ASC", id)
		if err != nil {
			return fmt.Errorf("list tasks of column %d: %w", id, err)
		}
		var taskIDs []int64
		for rows.Next() {
			var taskID int64
			if err := rows.Scan(&taskID); err != nil {
				rows.Close()
				return fmt.Errorf("scan task of column %d: %w", id, err)
			}
			taskIDs = append(taskIDs, taskID)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		for _, taskID := range taskIDs {
			if _, err := tx.Exec(
				"UPDATE tasks SET column_id=NULL, in_backlog=1, position=?, updated_at=datetime('now') WHERE id=?",
				nextPosition, taskID,
			); err != nil {
				return fmt.Errorf("move task %d to backlog: %w", taskID, err)
			}
			nextPosition++
			if err := logChange(tx, d.actor, taskID, "move", "column_id", columnName, "Backlog"); err != nil {
				return err
			}
		}

		result, err := tx.Exec("DELETE FROM columns WHERE id=?", id)
		if err != nil {
			return fmt.Errorf("delete column %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("delete column %d rows affected: %w", id, err)
		}
		if affected == 0 {
			return apperr.New(apperr.CodeNotFound, "column %d not found", id)
		}
		return nil
	})
}

// ReorderColumns batch-updates column positions based on the provided ID order.
// The list must contain every existing column exactly once.
func (d *DB) ReorderColumns(ids []int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		rows, err := tx.Query("SELECT id FROM columns")
		if err != nil {
			return fmt.Errorf("list columns: %w", err)
		}
		existing := map[int64]bool{}
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return fmt.Errorf("scan column: %w", err)
			}
			existing[id] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()

		seen := map[int64]bool{}
		if len(ids) != len(existing) {
			return apperr.New(apperr.CodeColumnOrderInvalid, "column order must contain every column exactly once")
		}
		for _, id := range ids {
			if !existing[id] || seen[id] {
				return apperr.New(apperr.CodeColumnOrderInvalid, "column order must contain every column exactly once")
			}
			seen[id] = true
		}

		stmt, err := tx.Prepare("UPDATE columns SET position=? WHERE id=?")
		if err != nil {
			return fmt.Errorf("prepare: %w", err)
		}
		defer stmt.Close()

		for i, id := range ids {
			if _, err := stmt.Exec(i, id); err != nil {
				return fmt.Errorf("set position %d for col %d: %w", i, id, err)
			}
		}
		return nil
	})
}
