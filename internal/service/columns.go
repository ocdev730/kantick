package service

import "task-todo/internal/models"

// GetColumns returns all columns ordered by position.
func (s *Service) GetColumns() ([]models.Column, error) {
	return s.db.GetColumns()
}

// CreateColumn creates a new column and returns it.
func (s *Service) CreateColumn(name, color, sortDefault string) (models.Column, error) {
	return s.db.CreateColumn(name, color, sortDefault)
}

// UpdateColumn updates an existing column.
func (s *Service) UpdateColumn(id int64, name, color, sortDefault string) error {
	return s.db.UpdateColumn(id, name, color, sortDefault)
}

// DeleteColumn removes a column by ID; its tasks move to the backlog.
func (s *Service) DeleteColumn(id int64) error {
	return s.db.DeleteColumn(id)
}

// ReorderColumns batch-updates column positions.
func (s *Service) ReorderColumns(ids []int64) error {
	return s.db.ReorderColumns(ids)
}
