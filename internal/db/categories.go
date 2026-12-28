package db

import (
	"database/sql"
	"errors"
	"fmt"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

// GetCategories returns all categories ordered by ID.
func (d *DB) GetCategories() ([]models.Category, error) {
	rows, err := d.conn.Query("SELECT id, name, color, icon, created_at FROM categories ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("query categories: %w", err)
	}
	defer rows.Close()

	cats := make([]models.Category, 0)
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Color, &c.Icon, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

// CreateCategory adds a new category.
func (d *DB) CreateCategory(name, color, icon string) (models.Category, error) {
	name, color, icon, err := validateCategory(name, color, icon)
	if err != nil {
		return models.Category{}, err
	}
	result, err := d.conn.Exec(
		"INSERT INTO categories (name, color, icon) VALUES (?, ?, ?)",
		name, color, icon,
	)
	if err != nil {
		return models.Category{}, fmt.Errorf("insert category: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return models.Category{}, fmt.Errorf("get last insert id: %w", err)
	}

	return models.Category{
		ID:    id,
		Name:  name,
		Color: color,
		Icon:  icon,
	}, nil
}

// UpdateCategory modifies an existing category's name, color, and icon.
func (d *DB) UpdateCategory(id int64, name, color, icon string) error {
	name, color, icon, err := validateCategory(name, color, icon)
	if err != nil {
		return err
	}
	result, err := d.conn.Exec(
		"UPDATE categories SET name=?, color=?, icon=? WHERE id=?",
		name, color, icon, id,
	)
	if err != nil {
		return fmt.Errorf("update category %d: %w", id, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update category %d rows affected: %w", id, err)
	}
	if affected == 0 {
		return apperr.New(apperr.CodeNotFound, "category %d not found", id)
	}
	return nil
}

// DeleteCategory removes a category by ID and reassigns its tasks to the
// default category (ID 1), recording the category change per task. It refuses
// to delete the default category itself.
func (d *DB) DeleteCategory(id int64) error {
	if id == 1 {
		return ErrDefaultCategory
	}

	return d.withTx(func(tx *sql.Tx) error {
		var oldName string
		err := tx.QueryRow("SELECT name FROM categories WHERE id=?", id).Scan(&oldName)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.New(apperr.CodeNotFound, "category %d not found", id)
		}
		if err != nil {
			return fmt.Errorf("get category %d: %w", id, err)
		}
		var newName string
		if err := tx.QueryRow("SELECT name FROM categories WHERE id=1").Scan(&newName); err != nil {
			return fmt.Errorf("get default category: %w", err)
		}

		rows, err := tx.Query("SELECT id FROM tasks WHERE category_id=? ORDER BY id ASC", id)
		if err != nil {
			return fmt.Errorf("list tasks of category %d: %w", id, err)
		}
		var taskIDs []int64
		for rows.Next() {
			var taskID int64
			if err := rows.Scan(&taskID); err != nil {
				rows.Close()
				return fmt.Errorf("scan task of category %d: %w", id, err)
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
				"UPDATE tasks SET category_id=1, updated_at=datetime('now') WHERE id=?", taskID,
			); err != nil {
				return fmt.Errorf("reassign task %d: %w", taskID, err)
			}
			if err := logChange(tx, d.actor, taskID, "update", "category_id", oldName, newName); err != nil {
				return err
			}
		}

		result, err := tx.Exec("DELETE FROM categories WHERE id=?", id)
		if err != nil {
			return fmt.Errorf("delete category %d: %w", id, err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("delete category %d rows affected: %w", id, err)
		}
		if affected == 0 {
			return apperr.New(apperr.CodeNotFound, "category %d not found", id)
		}
		return nil
	})
}
