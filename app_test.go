package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"task-todo/internal/appdir"
	"task-todo/internal/db"
	"task-todo/internal/models"
	"task-todo/internal/service"
)

func setupTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	conn, err := db.New(dbPath)
	if err != nil {
		t.Fatalf("New db failed: %v", err)
	}
	if err := conn.Migrate(); err != nil {
		_ = conn.Close()
		t.Fatalf("Migrate failed: %v", err)
	}
	svc, err := service.New(conn)
	if err != nil {
		_ = conn.Close()
		t.Fatalf("service.New failed: %v", err)
	}

	app := NewApp()
	app.svc = svc
	if err := app.EnsureDefaults("es"); err != nil {
		t.Fatalf("EnsureDefaults failed: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return app
}

func TestNewApp(t *testing.T) {
	app := NewApp()
	if app == nil {
		t.Fatal("NewApp returned nil")
	}
	if app.svc != nil {
		t.Error("expected service to start nil until Startup")
	}
}

func TestGetColumns_ReturnsDefault(t *testing.T) {
	app := setupTestApp(t)
	cols, err := app.GetColumns()
	if err != nil {
		t.Fatalf("GetColumns failed: %v", err)
	}
	if len(cols) != 3 {
		t.Errorf("expected 3 columns, got %d", len(cols))
	}
}

func TestCreateAndGetColumn(t *testing.T) {
	app := setupTestApp(t)
	col, err := app.CreateColumn("Test", "#FFF", "")
	if err != nil {
		t.Fatalf("CreateColumn failed: %v", err)
	}
	if col.Name != "Test" {
		t.Errorf("Name = %q, want 'Test'", col.Name)
	}
}

func TestGetCategories_ReturnsDefault(t *testing.T) {
	app := setupTestApp(t)
	cats, err := app.GetCategories()
	if err != nil {
		t.Fatalf("GetCategories failed: %v", err)
	}
	if len(cats) != 1 {
		t.Errorf("expected 1 category, got %d", len(cats))
	}
}

func TestCreateAndUpdateSetting(t *testing.T) {
	app := setupTestApp(t)

	if err := app.UpdateSetting("hours_per_day", "10"); err != nil {
		t.Fatalf("UpdateSetting failed: %v", err)
	}

	settings, err := app.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if settings["hours_per_day"] != "10" {
		t.Errorf("hours_per_day = %q, want '10'", settings["hours_per_day"])
	}
}

func TestCreateTask(t *testing.T) {
	app := setupTestApp(t)

	task := models.Task{
		Title:        "New Task",
		Description:  "Description",
		ColumnID:     int64Ptr(1),
		CategoryID:   1,
		StartDate:    "2025-01-01",
		EndDate:      "2025-01-10",
		TotalSeconds: 28800,
	}
	created, err := app.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if created.Title != "New Task" {
		t.Errorf("Title = %q, want 'New Task'", created.Title)
	}
}

func TestDeleteTask(t *testing.T) {
	app := setupTestApp(t)

	task := models.Task{
		Title:      "To Delete",
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-10",
	}
	_, err := app.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	if err := app.DeleteTask(1); err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}
}

func TestGetMetrics(t *testing.T) {
	app := setupTestApp(t)

	task := models.Task{
		Title:      "Metric task",
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-10",
	}
	created, err := app.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if _, err := app.AddTaskTime(created.ID, 288000, "2025-01-05", "manual"); err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}

	metrics, err := app.GetMetrics("2025-01-01", "2025-01-10", false)
	if err != nil {
		t.Fatalf("GetMetrics failed: %v", err)
	}
	if metrics.Total <= 0 {
		t.Errorf("expected positive total, got %f", metrics.Total)
	}
}

func TestParseDuration(t *testing.T) {
	app := setupTestApp(t)
	result, err := app.ParseDuration("1h 30min")
	if err != nil {
		t.Fatalf("ParseDuration failed: %v", err)
	}
	if result != 5400 {
		t.Errorf("expected 5400 (seconds), got %d", result)
	}
}

func TestGetDatabasePath_FollowsDataDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(appdir.EnvOverride, dir)
	app := setupTestApp(t)

	got, err := app.GetDatabasePath()
	if err != nil {
		t.Fatalf("GetDatabasePath: %v", err)
	}
	if want := appdir.DisplayPath(filepath.Join(dir, "app.db")); got != want {
		t.Errorf("GetDatabasePath() = %q, want %q", got, want)
	}
	if !strings.HasSuffix(got, "app.db") {
		t.Errorf("path %q does not point at the database file", got)
	}
}

func TestUpdateSetting_LanguageIsPersisted(t *testing.T) {
	app := setupTestApp(t)

	if err := app.UpdateSetting("language", "pt"); err != nil {
		t.Fatalf("UpdateSetting(language): %v", err)
	}

	settings, err := app.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings["language"] != "pt" {
		t.Errorf("language = %q, want 'pt'", settings["language"])
	}

	if err := app.UpdateSetting("language", "fr"); err == nil {
		t.Error("expected error for unsupported language")
	}
}

func TestSettingsCache_Invalidated(t *testing.T) {
	app := setupTestApp(t)

	if err := app.UpdateSetting("theme", "dark"); err != nil {
		t.Fatalf("UpdateSetting: %v", err)
	}

	settings, err := app.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if settings["theme"] != "dark" {
		t.Errorf("settings theme = %q, want 'dark'", settings["theme"])
	}
}

func TestGetTaskChanges_ReturnsCreate(t *testing.T) {
	app := setupTestApp(t)

	task := models.Task{
		Title:      "Change test",
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-10",
	}
	_, err := app.CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	changes, err := app.GetTaskChanges(1, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges failed: %v", err)
	}
	if len(changes) == 0 {
		t.Fatal("expected at least 1 change")
	}
	if changes[0].ChangeType != "create" {
		t.Errorf("ChangeType = %q, want 'create'", changes[0].ChangeType)
	}
}

func TestAppDBPath(t *testing.T) {
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	dbPath := filepath.Join(dir, "KanTick", "app.db")
	if dbPath == "" {
		t.Error("expected non-empty db path")
	}
}

func TestGetBoardAndBacklogTasks_ReturnListResult(t *testing.T) {
	app := setupTestApp(t)

	if _, err := app.CreateTask(models.Task{
		Title:      "En backlog",
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-02",
		InBacklog:  true,
	}); err != nil {
		t.Fatalf("CreateTask backlog: %v", err)
	}
	if _, err := app.CreateTask(models.Task{
		Title:      "En columna",
		ColumnID:   int64Ptr(1),
		CategoryID: 1,
		StartDate:  "2025-01-01",
		EndDate:    "2025-01-02",
	}); err != nil {
		t.Fatalf("CreateTask board: %v", err)
	}

	backlog, err := app.GetBacklogTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBacklogTasks: %v", err)
	}
	if backlog.Total != 1 || len(backlog.Tasks) != 1 {
		t.Errorf("backlog = total %d, tasks %d; want 1/1", backlog.Total, len(backlog.Tasks))
	}

	board, err := app.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	if board.Total != 1 || len(board.Tasks) != 1 {
		t.Errorf("board = total %d, tasks %d; want 1/1", board.Total, len(board.Tasks))
	}

	empty, err := app.GetBoardTasks(models.TaskFilter{Search: "no-existe"})
	if err != nil {
		t.Fatalf("GetBoardTasks empty: %v", err)
	}
	if empty.Total != 0 || len(empty.Tasks) != 0 {
		t.Errorf("empty = total %d, tasks %d; want 0/0", empty.Total, len(empty.Tasks))
	}
	if empty.Tasks == nil {
		t.Error("empty.Tasks is nil; it must serialize as [] not null")
	}
}

// Wails v2 bindings only dispatch methods with one return value (plus optional
// error) or two values (value + error). A third return value makes the runtime
// return null to JavaScript, silently breaking the call. Guard the bound API.
func TestBoundMethodsCompatibleWithWails(t *testing.T) {
	errorType := reflect.TypeOf((*error)(nil)).Elem()
	typ := reflect.TypeOf(NewApp())
	for i := 0; i < typ.NumMethod(); i++ {
		method := typ.Method(i)
		switch method.Type.NumOut() {
		case 0, 1:
			// exported methods with 0 or 1 output are fine
		case 2:
			if !method.Type.Out(1).Implements(errorType) {
				t.Errorf("App.%s: second return value must be error, got %s",
					method.Name, method.Type.Out(1))
			}
		default:
			t.Errorf("App.%s has %d return values; Wails v2 supports at most 2 (value, error)",
				method.Name, method.Type.NumOut())
		}
	}
}

func int64Ptr(v int64) *int64 { return &v }
