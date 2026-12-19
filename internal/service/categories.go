package service

import "task-todo/internal/models"

// GetCategories returns all categories ordered by creation.
func (s *Service) GetCategories() ([]models.Category, error) {
	return s.db.GetCategories()
}

// CreateCategory creates a new category and returns it.
func (s *Service) CreateCategory(name, color, icon string) (models.Category, error) {
	return s.db.CreateCategory(name, color, icon)
}

// UpdateCategory updates an existing category.
func (s *Service) UpdateCategory(id int64, name, color, icon string) error {
	return s.db.UpdateCategory(id, name, color, icon)
}

// DeleteCategory removes a category, reassigning its tasks to the default one.
func (s *Service) DeleteCategory(id int64) error {
	return s.db.DeleteCategory(id)
}
