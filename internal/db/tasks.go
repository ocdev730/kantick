package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

func taskNotFound(id int64) error {
	return apperr.New(apperr.CodeNotFound, "task %d not found", id)
}

// createTaskTx inserts a normalized task and its creation audit entry inside tx.
func createTaskTx(tx *sql.Tx, task models.Task) (models.Task, error) {
	task.InBacklog = task.ColumnID == nil

	// Set default position to max+1 for the column (backlog tasks stay at 0).
	if task.ColumnID != nil {
		var maxPos int
		err := tx.QueryRow(
			"SELECT COALESCE(MAX(position), -1) FROM tasks WHERE column_id = ?", *task.ColumnID,
		).Scan(&maxPos)
		if err != nil {
			return models.Task{}, fmt.Errorf("get max position: %w", err)
		}
		task.Position = maxPos + 1
	} else {
		task.Position = 0
	}

	task.TotalSeconds = 0
	result, err := tx.Exec(
		`INSERT INTO tasks (title, description, column_id, category_id, start_date, end_date,
		                    total_seconds, position, in_backlog, archived)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.Title, task.Description, task.ColumnID, task.CategoryID,
		task.StartDate, task.EndDate, 0, task.Position,
		task.InBacklog, task.Archived,
	)
	if err != nil {
		return models.Task{}, fmt.Errorf("insert task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Task{}, fmt.Errorf("get last insert id: %w", err)
	}

	task.ID = id
	task.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	task.UpdatedAt = task.CreatedAt

	if err := logChange(tx, id, "create", "", "", task.Title); err != nil {
		return models.Task{}, err
	}
	return task, nil
}

// CreateTask inserts a new task and logs the creation audit entry atomically.
func (d *DB) CreateTask(task models.Task) (models.Task, error) {
	if err := normalizeTask(&task); err != nil {
		return models.Task{}, err
	}

	var created models.Task
	err := d.withTx(func(tx *sql.Tx) error {
		var err error
		created, err = createTaskTx(tx, task)
		return err
	})
	if err != nil {
		return models.Task{}, err
	}
	return created, nil
}

// UpdateTask modifies an existing task and logs field-level changes. The task
// position is only changed when the task moves to a different column (appended
// to the target column); editing fields in place preserves the manual order.
// The update and its audit entries are committed atomically.
func (d *DB) UpdateTask(id int64, task models.Task) error {
	if err := normalizeTask(&task); err != nil {
		return err
	}

	// Get old values for audit log and change detection.
	var old models.Task
	err := d.conn.QueryRow(
		`SELECT title, description, column_id, category_id, start_date, end_date,
		        total_seconds, position, in_backlog, archived
		 FROM tasks WHERE id = ?`, id,
	).Scan(&old.Title, &old.Description, &old.ColumnID, &old.CategoryID,
		&old.StartDate, &old.EndDate, &old.TotalSeconds, &old.Position,
		&old.InBacklog, &old.Archived)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return taskNotFound(id)
		}
		return fmt.Errorf("get old task %d: %w", id, err)
	}

	columnChanged := !sameColumn(old.ColumnID, task.ColumnID)
	inBacklog := task.ColumnID == nil

	// Resolve names before opening the transaction (the pool has one connection,
	// so querying through d.conn inside a tx would deadlock).
	oldColumnName := d.columnName(old.ColumnID)
	newColumnName := d.columnName(task.ColumnID)
	oldCategoryName := d.categoryName(old.CategoryID)
	newCategoryName := d.categoryName(task.CategoryID)

	return d.withTx(func(tx *sql.Tx) error {
		// Editing fields in place keeps the manual order; changing columns appends
		// the task to the target column (or moves it to the backlog position 0).
		newPos := old.Position
		if columnChanged {
			newPos = 0
			if task.ColumnID != nil {
				var maxPos int
				if err := tx.QueryRow(
					"SELECT COALESCE(MAX(position), -1) FROM tasks WHERE column_id = ?", *task.ColumnID,
				).Scan(&maxPos); err != nil {
					return fmt.Errorf("get max position: %w", err)
				}
				newPos = maxPos + 1
			}
		}

		result, err := tx.Exec(
			`UPDATE tasks SET title=?, description=?, column_id=?, category_id=?,
			                   start_date=?, end_date=?, position=?,
			                   in_backlog=?, updated_at=datetime('now')
			 WHERE id=?`,
			task.Title, task.Description, task.ColumnID, task.CategoryID,
			task.StartDate, task.EndDate, newPos,
			inBacklog, id,
		)
		if err != nil {
			return fmt.Errorf("update task %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("task %d rows affected: %w", id, err)
		}
		if affected == 0 {
			return taskNotFound(id)
		}

		// Renumber the old column inside the same transaction so positions stay
		// contiguous even if logging fails and the update rolls back.
		if columnChanged && old.ColumnID != nil {
			ids, err := columnTaskIDs(tx, *old.ColumnID)
			if err != nil {
				return err
			}
			if err := renumberIDs(tx, ids); err != nil {
				return err
			}
		}

		log := func(changeType, field, oldVal, newVal string) error {
			return logChange(tx, id, changeType, field, oldVal, newVal)
		}
		if old.Title != task.Title {
			if err := log("update", "title", old.Title, task.Title); err != nil {
				return err
			}
		}
		if old.Description != task.Description {
			// Do not persist description HTML in the audit log: it is not shown
			// in the history view and would grow the database with full copies.
			if err := log("update", "description", "", ""); err != nil {
				return err
			}
		}
		if old.StartDate != task.StartDate {
			if err := log("update", "start_date", old.StartDate, task.StartDate); err != nil {
				return err
			}
		}
		if old.EndDate != task.EndDate {
			if err := log("update", "end_date", old.EndDate, task.EndDate); err != nil {
				return err
			}
		}
		if old.CategoryID != task.CategoryID {
			if err := log("update", "category_id", oldCategoryName, newCategoryName); err != nil {
				return err
			}
		}
		if columnChanged {
			if err := log("move", "column_id", oldColumnName, newColumnName); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteTask removes a task by ID. Its audit entries are removed by the
// task_changes foreign key cascade, so there is no point logging the delete.
func (d *DB) DeleteTask(id int64) error {
	result, err := d.conn.Exec("DELETE FROM tasks WHERE id=?", id)
	if err != nil {
		return fmt.Errorf("delete task %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete task %d rows affected: %w", id, err)
	}
	if affected == 0 {
		return taskNotFound(id)
	}
	return nil
}

// ArchiveTask sets a task's archived flag to true and logs the audit entry.
func (d *DB) ArchiveTask(id int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		result, err := tx.Exec("UPDATE tasks SET archived=1, updated_at=datetime('now') WHERE id=?", id)
		if err != nil {
			return fmt.Errorf("archive task %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("archive task %d rows affected: %w", id, err)
		}
		if affected == 0 {
			return taskNotFound(id)
		}
		return logChange(tx, id, "archive", "", "", "")
	})
}

// UnarchiveTask restores an archived task to the active lists and logs it.
func (d *DB) UnarchiveTask(id int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		result, err := tx.Exec("UPDATE tasks SET archived=0, updated_at=datetime('now') WHERE id=?", id)
		if err != nil {
			return fmt.Errorf("unarchive task %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("unarchive task %d rows affected: %w", id, err)
		}
		if affected == 0 {
			return taskNotFound(id)
		}
		return logChange(tx, id, "unarchive", "", "", "")
	})
}

// DuplicateTask creates a copy of a task with a modified title.
func (d *DB) DuplicateTask(id int64) (models.Task, error) {
	var original models.Task
	err := d.conn.QueryRow(
		`SELECT title, description, column_id, category_id, start_date, end_date,
		        total_seconds, position, in_backlog, archived
		 FROM tasks WHERE id=?`, id,
	).Scan(&original.Title, &original.Description, &original.ColumnID, &original.CategoryID,
		&original.StartDate, &original.EndDate, &original.TotalSeconds, &original.Position,
		&original.InBacklog, &original.Archived)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Task{}, taskNotFound(id)
		}
		return models.Task{}, fmt.Errorf("get original task %d: %w", id, err)
	}

	original.Title = "Copia de " + original.Title

	var dup models.Task
	err = d.withTx(func(tx *sql.Tx) error {
		var err error
		dup, err = createTaskTx(tx, original)
		if err != nil {
			return fmt.Errorf("duplicate task: %w", err)
		}
		// Copy the time entries and keep the cached total in sync.
		if _, err := tx.Exec(
			`INSERT INTO task_time_entries (task_id, seconds, work_date, recorded_at, source)
			 SELECT ?, seconds, work_date, recorded_at, source
			 FROM task_time_entries WHERE task_id = ?`,
			dup.ID, id,
		); err != nil {
			return fmt.Errorf("copy time entries: %w", err)
		}
		var copiedTotal int
		if err := tx.QueryRow(
			"SELECT COALESCE(SUM(seconds), 0) FROM task_time_entries WHERE task_id = ?", dup.ID,
		).Scan(&copiedTotal); err != nil {
			return fmt.Errorf("sum duplicated time entries: %w", err)
		}
		if _, err := tx.Exec("UPDATE tasks SET total_seconds = ? WHERE id = ?", copiedTotal, dup.ID); err != nil {
			return fmt.Errorf("update duplicated total: %w", err)
		}
		dup.TotalSeconds = copiedTotal
		return logChange(tx, dup.ID, "duplicate", "", "", fmt.Sprintf("from task %d", id))
	})
	if err != nil {
		return models.Task{}, err
	}
	return dup, nil
}

// MoveTask moves a task to a column (or backlog) and position, renumbering the
// affected columns so positions stay contiguous. position is the zero-based
// index in the target column; values out of range are clamped.
func (d *DB) MoveTask(id int64, targetColumnID *int64, position int) error {
	var oldColumnID sql.NullInt64
	var oldPosition int
	err := d.conn.QueryRow("SELECT column_id, position FROM tasks WHERE id=?", id).Scan(&oldColumnID, &oldPosition)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return taskNotFound(id)
		}
		return fmt.Errorf("get task %d: %w", id, err)
	}

	oldCol := nullableID(oldColumnID)
	columnChanged := !sameColumn(oldCol, targetColumnID)
	oldColName := d.columnName(oldCol)
	newColName := d.columnName(targetColumnID)

	return d.withTx(func(tx *sql.Tx) error {
		newPosition := 0
		if targetColumnID != nil {
			ids, err := columnTaskIDs(tx, *targetColumnID)
			if err != nil {
				return err
			}
			// Remove the task from the target list if it is already there so the
			// index is relative to the other siblings.
			filtered := make([]int64, 0, len(ids))
			for _, sibling := range ids {
				if sibling != id {
					filtered = append(filtered, sibling)
				}
			}
			if position < 0 {
				position = 0
			}
			if position > len(filtered) {
				position = len(filtered)
			}
			newPosition = position
			ordered := make([]int64, 0, len(filtered)+1)
			ordered = append(ordered, filtered[:position]...)
			ordered = append(ordered, id)
			ordered = append(ordered, filtered[position:]...)

			inBacklog := 0
			if _, err := tx.Exec(
				"UPDATE tasks SET column_id=?, in_backlog=?, updated_at=datetime('now') WHERE id=?",
				targetColumnID, inBacklog, id,
			); err != nil {
				return fmt.Errorf("move task %d: %w", id, err)
			}
			if err := renumberIDs(tx, ordered); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(
				"UPDATE tasks SET column_id=NULL, in_backlog=1, position=0, updated_at=datetime('now') WHERE id=?", id,
			); err != nil {
				return fmt.Errorf("move task %d to backlog: %w", id, err)
			}
		}

		// Renumber the old column after the task left it (fills the gap).
		if oldColumnID.Valid && (targetColumnID == nil || oldColumnID.Int64 != *targetColumnID) {
			ids, err := columnTaskIDs(tx, oldColumnID.Int64)
			if err != nil {
				return err
			}
			if err := renumberIDs(tx, ids); err != nil {
				return err
			}
		}

		if columnChanged {
			if err := logChange(tx, id, "move", "column_id", oldColName, newColName); err != nil {
				return err
			}
		} else {
			if err := logChange(tx, id, "reorder", "position", strconv.Itoa(oldPosition), strconv.Itoa(newPosition)); err != nil {
				return err
			}
		}
		return nil
	})
}

func nullableID(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	id := v.Int64
	return &id
}

func sameColumn(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func columnTaskIDs(tx *sql.Tx, columnID int64) ([]int64, error) {
	rows, err := tx.Query(
		"SELECT id FROM tasks WHERE column_id=? ORDER BY position ASC, id ASC", columnID,
	)
	if err != nil {
		return nil, fmt.Errorf("list column tasks: %w", err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan column task: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func renumberIDs(tx *sql.Tx, ids []int64) error {
	for i, id := range ids {
		if _, err := tx.Exec("UPDATE tasks SET position=? WHERE id=?", i, id); err != nil {
			return fmt.Errorf("renumber task %d: %w", id, err)
		}
	}
	return nil
}

func (d *DB) columnName(id *int64) string {
	if id == nil {
		return "Backlog"
	}
	var name string
	if err := d.conn.QueryRow("SELECT name FROM columns WHERE id=?", *id).Scan(&name); err != nil {
		return ""
	}
	return name
}

func (d *DB) categoryName(id int64) string {
	var name string
	if err := d.conn.QueryRow("SELECT name FROM categories WHERE id=?", id).Scan(&name); err != nil {
		return ""
	}
	return name
}
