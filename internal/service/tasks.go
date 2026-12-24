package service

import "task-todo/internal/models"

// newTaskListResult avoids serializing a nil slice as JSON null.
func newTaskListResult(tasks []models.BoardTask, total int) models.TaskListResult {
	if tasks == nil {
		tasks = []models.BoardTask{}
	}
	return models.TaskListResult{Tasks: tasks, Total: total}
}

// GetBoardTasks returns board (column) tasks with filtering and pagination.
func (s *Service) GetBoardTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	tasks, total, err := s.db.GetBoardTasks(filter)
	if err != nil {
		return models.TaskListResult{}, err
	}
	return newTaskListResult(tasks, total), nil
}

// GetBacklogTasks returns backlog tasks with filtering and pagination.
func (s *Service) GetBacklogTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	tasks, total, err := s.db.GetBacklogTasks(filter)
	if err != nil {
		return models.TaskListResult{}, err
	}
	return newTaskListResult(tasks, total), nil
}

// GetArchivedTasks returns archived tasks with filtering and pagination.
func (s *Service) GetArchivedTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	tasks, total, err := s.db.GetArchivedTasks(filter)
	if err != nil {
		return models.TaskListResult{}, err
	}
	return newTaskListResult(tasks, total), nil
}

// GetAllTasks returns every task (board, backlog and archived) with
// filtering and pagination.
func (s *Service) GetAllTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	tasks, total, err := s.db.GetAllTasks(filter)
	if err != nil {
		return models.TaskListResult{}, err
	}
	return newTaskListResult(tasks, total), nil
}

// GetTask returns a single task by ID.
func (s *Service) GetTask(id int64) (models.Task, error) {
	return s.db.GetTaskByID(id)
}

// ListActiveTaskSummaries returns lightweight ID + title rows for active tasks.
func (s *Service) ListActiveTaskSummaries() ([]models.TaskSummary, error) {
	return s.db.ListActiveTaskSummaries()
}

// CreateTask creates a new task and returns it.
func (s *Service) CreateTask(task models.Task) (models.Task, error) {
	return s.db.CreateTask(task)
}

// UpdateTask updates an existing task.
func (s *Service) UpdateTask(id int64, task models.Task) error {
	return s.db.UpdateTask(id, task)
}

// DeleteTask deletes a task by ID.
func (s *Service) DeleteTask(id int64) error {
	return s.db.DeleteTask(id)
}

// DuplicateTask duplicates a task and returns the copy.
func (s *Service) DuplicateTask(id int64) (models.Task, error) {
	return s.db.DuplicateTask(id)
}

// ArchiveTask archives a task by ID.
func (s *Service) ArchiveTask(id int64) error {
	return s.db.ArchiveTask(id)
}

// UnarchiveTask restores an archived task.
func (s *Service) UnarchiveTask(id int64) error {
	return s.db.UnarchiveTask(id)
}

// MoveTask moves a task to a different column and position.
func (s *Service) MoveTask(id int64, columnID *int64, position int) error {
	return s.db.MoveTask(id, columnID, position)
}

// GetTaskChanges returns the audit log for a specific task.
func (s *Service) GetTaskChanges(taskID int64, limit, offset int) ([]models.TaskChange, error) {
	return s.db.GetTaskChanges(taskID, limit, offset)
}

// GetMetrics returns aggregated metrics for the given date range.
func (s *Service) GetMetrics(dateFrom, dateTo string, includeBacklog bool) (models.MetricsResponse, error) {
	return s.db.GetTaskStats(dateFrom, dateTo, includeBacklog)
}

// EnsureDefaults seeds the initial columns and default category on a fresh DB.
func (s *Service) EnsureDefaults(locale string) error {
	return s.db.EnsureDefaults(locale)
}
