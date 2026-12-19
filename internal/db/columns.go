package db

import (
	"database/sql"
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
	name, color, err := validateColumn(name, color)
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
	name, color, err := validateColumn(name, color)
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
// Tasks in the deleted column are moved to the backlog (column_id = NULL).
func (d *DB) DeleteColumn(id int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		// Set tasks in this column to backlog
		if _, err := tx.Exec("UPDATE tasks SET column_id=NULL, in_backlog=1 WHERE column_id=?", id); err != nil {
			return fmt.Errorf("unlink tasks: %w", err)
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
func (d *DB) ReorderColumns(ids []int64) error {
	return d.withTx(func(tx *sql.Tx) error {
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
