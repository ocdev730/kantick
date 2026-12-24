package service

import "task-todo/internal/models"

// AddTaskTime records a manual or timer time increment on a task.
func (s *Service) AddTaskTime(taskID int64, seconds int, workDate, source string) (models.TimeEntry, error) {
	return s.db.AddTaskTime(taskID, seconds, workDate, source)
}

// PreviewTimerSession calculates a timer session split by local calendar day.
func (s *Service) PreviewTimerSession(taskID int64, segments []models.TimerSegment) (models.TimerSessionPreview, error) {
	return s.db.PreviewTimerSession(taskID, segments)
}

// SaveTimerSession records the active segments of a completed timer session.
func (s *Service) SaveTimerSession(taskID int64, segments []models.TimerSegment) ([]models.TimeEntry, error) {
	return s.db.SaveTimerSession(taskID, segments)
}

// AddTimerSession records a completed continuous timer run, split by local calendar day.
func (s *Service) AddTimerSession(taskID int64, startedAt, endedAt string) ([]models.TimeEntry, error) {
	return s.db.AddTimerSession(taskID, startedAt, endedAt)
}

// GetTaskTimeEntries returns all time entries for a task.
func (s *Service) GetTaskTimeEntries(taskID int64) ([]models.TimeEntry, error) {
	return s.db.GetTaskTimeEntries(taskID)
}

// GetTimeEntry returns a single time entry by ID.
func (s *Service) GetTimeEntry(id int64) (models.TimeEntry, error) {
	return s.db.GetTimeEntry(id)
}

// UpdateTaskTime edits an existing time entry.
func (s *Service) UpdateTaskTime(id int64, seconds int, workDate string) error {
	return s.db.UpdateTaskTime(id, seconds, workDate)
}

// DeleteTaskTime removes a time entry and updates the task total.
func (s *Service) DeleteTaskTime(id int64) error {
	return s.db.DeleteTaskTime(id)
}
