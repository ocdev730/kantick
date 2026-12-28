package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"task-todo/internal/appdir"
	"task-todo/internal/apperr"
	"task-todo/internal/db"
	"task-todo/internal/models"
	"task-todo/internal/parser"
	"task-todo/internal/service"
	"task-todo/internal/transfer"
)

// errDBUnavailable is returned by bindings when the database failed to start.
var errDBUnavailable = apperr.New(apperr.CodeDBUnavailable, "database unavailable")

// App is the main application struct exposed to the frontend via Wails bindings.
type App struct {
	svc          *service.Service
	startupError string
	mu           sync.RWMutex
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{}
}

// ServiceStartup is called by Wails when the application starts.
// It initializes the database connection and runs migrations. Startup errors
// are stored and surfaced to the frontend via GetStartupError instead of
// aborting the process, so the UI can display them.
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	dbDir, err := appdir.Dir()
	if err != nil {
		a.setStartupError(apperr.CodeStartupDataDir, "resolve data dir", err)
		return nil
	}
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		a.setStartupError(apperr.CodeStartupCreateDir, "create data dir", err)
		return nil
	}

	dbPath := filepath.Join(dbDir, "app.db")
	conn, err := db.New(dbPath)
	if err != nil {
		a.setStartupError(apperr.CodeStartupOpenDB, "open database", err)
		return nil
	}

	if err := conn.Migrate(); err != nil {
		_ = conn.Close()
		a.setStartupError(apperr.CodeStartupMigrateDB, "migrate database", err)
		return nil
	}

	svc, err := service.New(conn)
	if err != nil {
		_ = conn.Close()
		a.setStartupError(apperr.CodeStartupLoadSettings, "load settings", err)
		return nil
	}

	a.mu.Lock()
	a.svc = svc
	a.mu.Unlock()

	if err := svc.CleanupAttachments(); err != nil {
		slog.Error("cleanupAttachments failed", "error", err)
	}
	return nil
}

func (a *App) setStartupError(code apperr.Code, detail string, err error) {
	coded := apperr.New(code, "%s: %v", detail, err)
	slog.Error("startup failed", "code", code, "detail", detail, "error", err)
	a.mu.Lock()
	a.startupError = coded.Error()
	a.mu.Unlock()
}

// GetAppVersion returns the application version baked into the binary.
func (a *App) GetAppVersion() string {
	return version
}

// GetLicenses returns the project license and third-party notices embedded at build time.
func (a *App) GetLicenses() (map[string]string, error) {
	return map[string]string{
		"app":         appLicenseText,
		"third_party": thirdPartyNoticesText,
	}, nil
}

// GetStartupError returns a user-facing startup error, or "" when startup succeeded.
func (a *App) GetStartupError() string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.startupError
}

// ServiceShutdown is called by Wails when the application shuts down.
func (a *App) ServiceShutdown() error {
	a.mu.Lock()
	svc := a.svc
	a.svc = nil
	a.mu.Unlock()
	if svc != nil {
		_ = svc.Close()
	}
	return nil
}

// backend returns the service layer or an error when the database failed to start.
func (a *App) backend() (*service.Service, error) {
	a.mu.RLock()
	svc := a.svc
	a.mu.RUnlock()
	if svc == nil {
		return nil, errDBUnavailable
	}
	return svc, nil
}

// ---------------------------------------------------------------------------
// Column bindings
// ---------------------------------------------------------------------------

// GetColumns returns all columns ordered by position.
func (a *App) GetColumns() ([]models.Column, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.GetColumns()
}

// CreateColumn creates a new column and returns it.
func (a *App) CreateColumn(name, color, sortDefault string) (models.Column, error) {
	svc, err := a.backend()
	if err != nil {
		return models.Column{}, err
	}
	return svc.CreateColumn(name, color, sortDefault)
}

// UpdateColumn updates an existing column.
func (a *App) UpdateColumn(id int64, name, color, sortDefault string) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.UpdateColumn(id, name, color, sortDefault)
}

// DeleteColumn deletes a column by ID.
func (a *App) DeleteColumn(id int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.DeleteColumn(id)
}

// ReorderColumns batch-updates column positions.
func (a *App) ReorderColumns(ids []int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.ReorderColumns(ids)
}

// ---------------------------------------------------------------------------
// Category bindings
// ---------------------------------------------------------------------------

// GetCategories returns all categories.
// GetTask returns a single task by ID (used by the task modal to refresh its
// content in place after an external CLI change).
func (a *App) GetTask(id int64) (models.Task, error) {
	svc, err := a.backend()
	if err != nil {
		return models.Task{}, err
	}
	return svc.GetTask(id)
}

// GetAssignees returns the distinct assignee names currently used on tasks.
// There is no assignees table: names are free-form text (empty = unassigned).
func (a *App) GetAssignees() ([]string, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.ListAssignees()
}

func (a *App) GetCategories() ([]models.Category, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.GetCategories()
}

// CreateCategory creates a new category and returns it.
func (a *App) CreateCategory(name, color, icon string) (models.Category, error) {
	svc, err := a.backend()
	if err != nil {
		return models.Category{}, err
	}
	return svc.CreateCategory(name, color, icon)
}

// UpdateCategory updates an existing category.
func (a *App) UpdateCategory(id int64, name, color, icon string) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.UpdateCategory(id, name, color, icon)
}

// DeleteCategory deletes a category by ID, reassigning its tasks to the default one.
func (a *App) DeleteCategory(id int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.DeleteCategory(id)
}

// ---------------------------------------------------------------------------
// Task bindings
// ---------------------------------------------------------------------------

// ListExportableTasks returns lightweight ID + title rows for every
// non-archived task (board + backlog), used by the export picker.
func (a *App) ListExportableTasks() ([]models.TaskSummary, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.ListActiveTaskSummaries()
}

// ExportTasks writes the selected active tasks (without time totals) to a ZIP.
func (a *App) ExportTasks(ids []int64, destPath string) (transfer.ExportResult, error) {
	svc, err := a.backend()
	if err != nil {
		return transfer.ExportResult{}, err
	}
	data, result, exErr := transfer.Export(svc, ids)
	if exErr != nil {
		return transfer.ExportResult{}, exErr
	}
	if err := os.WriteFile(destPath, data, 0o644); err != nil {
		return transfer.ExportResult{}, err
	}
	return result, nil
}

// ImportTasksZip imports tasks from a ZIP as new unassigned tasks in the
// backlog (no duplicate check).
func (a *App) ImportTasksZip(srcPath string, dryRun bool) (transfer.ImportSummary, error) {
	svc, err := a.backend()
	if err != nil {
		return transfer.ImportSummary{}, err
	}
	data, rerr := os.ReadFile(srcPath)
	if rerr != nil {
		return transfer.ImportSummary{}, rerr
	}
	return transfer.Import(svc, data, transfer.ImportOptions{DryRun: dryRun})
}

// GetBoardTasks returns board (column) tasks with filtering and pagination.
//
// The tasks and the total count are wrapped in models.TaskListResult so the
// binding has a single return value plus optional error.
func (a *App) GetBoardTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	svc, err := a.backend()
	if err != nil {
		return models.TaskListResult{}, err
	}
	return svc.GetBoardTasks(filter)
}

// GetBacklogTasks returns backlog tasks with filtering and pagination.
func (a *App) GetBacklogTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	svc, err := a.backend()
	if err != nil {
		return models.TaskListResult{}, err
	}
	return svc.GetBacklogTasks(filter)
}

// GetArchivedTasks returns archived tasks with filtering and pagination.
func (a *App) GetArchivedTasks(filter models.TaskFilter) (models.TaskListResult, error) {
	svc, err := a.backend()
	if err != nil {
		return models.TaskListResult{}, err
	}
	return svc.GetArchivedTasks(filter)
}

// CreateTask creates a new task and returns it.
func (a *App) CreateTask(task models.Task) (models.Task, error) {
	svc, err := a.backend()
	if err != nil {
		return models.Task{}, err
	}
	return svc.CreateTask(task)
}

// UpdateTask updates an existing task.
func (a *App) UpdateTask(id int64, task models.Task) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.UpdateTask(id, task)
}

// DeleteTask deletes a task by ID.
func (a *App) DeleteTask(id int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.DeleteTask(id)
}

// AddTaskTime records a manual or timer time increment on a task.
func (a *App) AddTaskTime(taskID int64, seconds int, workDate, source string) (models.TimeEntry, error) {
	svc, err := a.backend()
	if err != nil {
		return models.TimeEntry{}, err
	}
	return svc.AddTaskTime(taskID, seconds, workDate, source)
}

// PreviewTimerSession calculates a timer session split by local calendar day without saving it.
func (a *App) PreviewTimerSession(taskID int64, segments []models.TimerSegment) (models.TimerSessionPreview, error) {
	svc, err := a.backend()
	if err != nil {
		return models.TimerSessionPreview{}, err
	}
	return svc.PreviewTimerSession(taskID, segments)
}

// SaveTimerSession records the active segments of a completed timer session.
func (a *App) SaveTimerSession(taskID int64, segments []models.TimerSegment) ([]models.TimeEntry, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.SaveTimerSession(taskID, segments)
}

// AddTimerSession records a completed timer run, split by local calendar day.
func (a *App) AddTimerSession(taskID int64, startedAt, endedAt string) ([]models.TimeEntry, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.AddTimerSession(taskID, startedAt, endedAt)
}

// GetTaskTimeEntries returns all time entries for a task.
func (a *App) GetTaskTimeEntries(taskID int64) ([]models.TimeEntry, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.GetTaskTimeEntries(taskID)
}

// UpdateTaskTime edits an existing time entry.
func (a *App) UpdateTaskTime(id int64, seconds int, workDate string) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.UpdateTaskTime(id, seconds, workDate)
}

// DeleteTaskTime removes a time entry and updates the task total.
func (a *App) DeleteTaskTime(id int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.DeleteTaskTime(id)
}

// DuplicateTask duplicates a task and returns the copy.
func (a *App) DuplicateTask(id int64) (models.Task, error) {
	svc, err := a.backend()
	if err != nil {
		return models.Task{}, err
	}
	return svc.DuplicateTask(id)
}

// ArchiveTask archives a task by ID.
func (a *App) ArchiveTask(id int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.ArchiveTask(id)
}

// UnarchiveTask restores an archived task.
func (a *App) UnarchiveTask(id int64) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.UnarchiveTask(id)
}

// MoveTask moves a task to a different column and position.
func (a *App) MoveTask(id int64, columnID *int64, position int) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.MoveTask(id, columnID, position)
}

// SaveAttachment validates and stores an optimized image, returning the
// public /attachments/<hash>.<ext> URL to reference from task HTML.
func (a *App) SaveAttachment(dataBase64 string) (string, error) {
	svc, err := a.backend()
	if err != nil {
		return "", err
	}
	return svc.SaveAttachment(dataBase64)
}

// EnsureDefaults creates the initial columns and default category on first run,
// localized to the initial UI locale (es/en/pt, English fallback).
func (a *App) EnsureDefaults(locale string) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.EnsureDefaults(locale)
}

// ---------------------------------------------------------------------------
// Settings bindings
// ---------------------------------------------------------------------------

// GetSettings returns all settings as a key-value map (copy, race-safe).
func (a *App) GetSettings() (map[string]string, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.GetSettings()
}

// UpdateSetting sets a single setting value and refreshes the cache.
func (a *App) UpdateSetting(key, value string) error {
	svc, err := a.backend()
	if err != nil {
		return err
	}
	return svc.UpdateSetting(key, value)
}

// GetDatabasePath returns where the database file lives, relative to the user's
// home directory when it sits inside it (absolute otherwise), so the settings
// view can show it without leaking the full profile path.
func (a *App) GetDatabasePath() (string, error) {
	dir, err := appdir.Dir()
	if err != nil {
		return "", err
	}
	return appdir.DisplayPath(filepath.Join(dir, "app.db")), nil
}

// ---------------------------------------------------------------------------
// Task change bindings
// ---------------------------------------------------------------------------

// GetTaskChanges returns the audit log for a specific task.
func (a *App) GetTaskChanges(taskID int64, limit, offset int) ([]models.TaskChange, error) {
	svc, err := a.backend()
	if err != nil {
		return nil, err
	}
	return svc.GetTaskChanges(taskID, limit, offset)
}

// ---------------------------------------------------------------------------
// Metrics bindings
// ---------------------------------------------------------------------------

// GetMetrics returns aggregated metrics for the given date range.
func (a *App) GetMetrics(dateFrom, dateTo string, includeBacklog bool) (models.MetricsResponse, error) {
	svc, err := a.backend()
	if err != nil {
		return models.MetricsResponse{}, err
	}
	return svc.GetMetrics(dateFrom, dateTo, includeBacklog)
}

// ---------------------------------------------------------------------------
// Parser bindings
// ---------------------------------------------------------------------------

// ParseDuration converts a human-readable duration string to total seconds.
func (a *App) ParseDuration(input string) (int, error) {
	return parser.ParseDuration(input)
}
