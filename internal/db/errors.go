package db

import "task-todo/internal/apperr"

// ErrNotFound is returned when a requested task, column or category does not exist.
var ErrNotFound = apperr.New(apperr.CodeNotFound, "not found")

// ErrDefaultCategory is returned when attempting to delete the default category.
var ErrDefaultCategory = apperr.New(apperr.CodeDefaultCategory, "cannot delete the default category")
