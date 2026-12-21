package db

import (
	"database/sql"
	"errors"
	"testing"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

func createTestTask(t *testing.T, d *DB, title string, columnID *int64) models.Task {
	t.Helper()
	task, err := d.CreateTask(models.Task{
		Title:        title,
		ColumnID:     columnID,
		CategoryID:   1,
		StartDate:    "2025-01-01",
		EndDate:      "2025-01-10",
		TotalSeconds: 3600,
	})
	if err != nil {
		t.Fatalf("CreateTask %q: %v", title, err)
	}
	return task
}

func TestUpdateTaskPreservesPositionAndLogsFields(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)
	createTestTask(t, d, "A", col)
	b := createTestTask(t, d, "B", col)
	createTestTask(t, d, "C", col)

	if b.Position != 1 {
		t.Fatalf("setup: B position = %d, want 1", b.Position)
	}
	updated := b
	updated.Title = "B editada"
	updated.StartDate = "2025-01-02"
	updated.EndDate = "2025-01-05"
	if err := d.UpdateTask(b.ID, updated); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}

	tasks, _, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	var found bool
	for _, task := range tasks {
		if task.ID == b.ID {
			found = true
			if task.Position != 1 {
				t.Errorf("position = %d, want 1 (must be preserved on in-place edit)", task.Position)
			}
		}
	}
	if !found {
		t.Fatal("task B not found")
	}

	changes, err := d.GetTaskChanges(b.ID, 50, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	fields := map[string]bool{}
	for _, ch := range changes {
		fields[ch.Field] = true
	}
	for _, want := range []string{"title", "start_date", "end_date"} {
		if !fields[want] {
			t.Errorf("audit log missing field %q", want)
		}
	}
}

func TestUpdateTaskColumnChangeAppendsAndRenumbers(t *testing.T) {
	d := setupTestDB(t)
	col1 := int64Ptr(1)
	col2 := int64Ptr(2)
	createTestTask(t, d, "A", col1)
	b := createTestTask(t, d, "B", col1)
	createTestTask(t, d, "C", col2)

	edited := b
	edited.ColumnID = col2
	if err := d.UpdateTask(b.ID, edited); err != nil {
		t.Fatalf("UpdateTask move: %v", err)
	}

	tasks, _, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	byTitle := map[string]models.BoardTask{}
	for _, task := range tasks {
		byTitle[task.Title] = task
	}
	if byTitle["B"].ColumnID == nil || *byTitle["B"].ColumnID != 2 {
		t.Fatalf("B column = %v, want 2", byTitle["B"].ColumnID)
	}
	if byTitle["B"].Position != 1 {
		t.Errorf("B position = %d, want appended at 1", byTitle["B"].Position)
	}
	if byTitle["A"].Position != 0 {
		t.Errorf("A position = %d, want 0 after renumber", byTitle["A"].Position)
	}
	if byTitle["C"].Position != 0 {
		t.Errorf("C position = %d, want 0", byTitle["C"].Position)
	}
}

func TestMoveTaskReordersWithinColumnAndClamps(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)
	a := createTestTask(t, d, "A", col)
	b := createTestTask(t, d, "B", col)
	c := createTestTask(t, d, "C", col)

	// Move C to the top.
	if err := d.MoveTask(c.ID, col, 0); err != nil {
		t.Fatalf("MoveTask top: %v", err)
	}
	order := orderedIDs(t, d, 1)
	if len(order) != 3 || order[0] != c.ID || order[1] != a.ID || order[2] != b.ID {
		t.Fatalf("order after moving C to top = %v, want [%d %d %d]", order, c.ID, a.ID, b.ID)
	}

	// Move C past the end; position must clamp to the last slot.
	if err := d.MoveTask(c.ID, col, 99); err != nil {
		t.Fatalf("MoveTask bottom: %v", err)
	}
	order = orderedIDs(t, d, 1)
	if len(order) != 3 || order[0] != a.ID || order[1] != b.ID || order[2] != c.ID {
		t.Fatalf("order after moving C to bottom = %v, want [%d %d %d]", order, a.ID, b.ID, c.ID)
	}
	positions := orderedPositions(t, d, 1)
	for i, pos := range positions {
		if pos != i {
			t.Errorf("position[%d] = %d, want contiguous %d", i, pos, i)
		}
	}
}

func orderedIDs(t *testing.T, d *DB, columnID int64) []int64 {
	t.Helper()
	rows, err := d.conn.Query("SELECT id FROM tasks WHERE column_id=? ORDER BY position ASC, id ASC", columnID)
	if err != nil {
		t.Fatalf("query order: %v", err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan: %v", err)
		}
		ids = append(ids, id)
	}
	return ids
}

func orderedPositions(t *testing.T, d *DB, columnID int64) []int {
	t.Helper()
	rows, err := d.conn.Query("SELECT position FROM tasks WHERE column_id=? ORDER BY position ASC, id ASC", columnID)
	if err != nil {
		t.Fatalf("query positions: %v", err)
	}
	defer rows.Close()
	var positions []int
	for rows.Next() {
		var pos int
		if err := rows.Scan(&pos); err != nil {
			t.Fatalf("scan: %v", err)
		}
		positions = append(positions, pos)
	}
	return positions
}

func TestArchivedTasksAndUnarchive(t *testing.T) {
	d := setupTestDBWithData(t)

	if err := d.ArchiveTask(1); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}
	archived, total, err := d.GetArchivedTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetArchivedTasks: %v", err)
	}
	if total != 1 || len(archived) != 1 {
		t.Fatalf("archived total = %d, tasks = %d; want 1/1", total, len(archived))
	}
	// Archived tasks must not appear in board/backlog.
	if _, total, _ := d.GetBoardTasks(models.TaskFilter{}); total != 0 {
		t.Errorf("board total = %d, want 0", total)
	}

	if err := d.UnarchiveTask(1); err != nil {
		t.Fatalf("UnarchiveTask: %v", err)
	}
	if _, total, _ := d.GetBoardTasks(models.TaskFilter{}); total != 1 {
		t.Errorf("board total after unarchive = %d, want 1", total)
	}
	if _, total, _ := d.GetArchivedTasks(models.TaskFilter{}); total != 0 {
		t.Errorf("archived total after unarchive = %d, want 0", total)
	}
}

func TestGetTaskStatsFiltersEntriesByWorkDate(t *testing.T) {
	d := setupTestDB(t)
	task, err := d.CreateTask(models.Task{
		Title: "Solapada", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-08", EndDate: "2025-01-12",
	})
	if err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	for _, day := range []string{"2025-01-08", "2025-01-10", "2025-01-11", "2025-01-12"} {
		if _, err := d.AddTaskTime(task.ID, 28800, day, "manual"); err != nil {
			t.Fatalf("AddTaskTime %s: %v", day, err)
		}
	}

	stats, err := d.GetTaskStats("2025-01-10", "2025-01-12", false)
	if err != nil {
		t.Fatalf("GetTaskStats: %v", err)
	}
	if stats.Total != 24.0 {
		t.Errorf("Total = %f, want 24 (3 days in range)", stats.Total)
	}
	if len(stats.DailyBreakdown) != 3 {
		t.Errorf("DailyBreakdown len = %d, want 3", len(stats.DailyBreakdown))
	}
	for _, day := range stats.DailyBreakdown {
		if day.Date < "2025-01-10" || day.Date > "2025-01-12" {
			t.Errorf("daily breakdown leaked out-of-range day %q", day.Date)
		}
		if day.Hours != 8.0 {
			t.Errorf("day %s = %f h, want 8", day.Date, day.Hours)
		}
	}
	if len(stats.Top5) != 1 || stats.Top5[0].Hours != 24.0 {
		t.Errorf("Top5 = %+v, want 24h", stats.Top5)
	}
}

func TestTaskDateFilterOverlapsPeriod(t *testing.T) {
	d := setupTestDB(t)
	if _, err := d.CreateTask(models.Task{
		Title: "Solapada", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-08", EndDate: "2025-01-12",
	}); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	if _, total, err := d.GetBoardTasks(models.TaskFilter{DateFrom: "2025-01-10", DateTo: "2025-01-12"}); err != nil {
		t.Fatalf("GetBoardTasks overlap: %v", err)
	} else if total != 1 {
		t.Errorf("overlap total = %d, want 1", total)
	}
	if _, total, err := d.GetBoardTasks(models.TaskFilter{DateFrom: "2025-01-13", DateTo: "2025-01-20"}); err != nil {
		t.Fatalf("GetBoardTasks outside: %v", err)
	} else if total != 0 {
		t.Errorf("outside total = %d, want 0", total)
	}
}

func TestValidationRejectsInvalidInput(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)

	invalidTasks := []models.Task{
		{Title: "  ", ColumnID: col, CategoryID: 1, StartDate: "2025-01-01", EndDate: "2025-01-10"},
		{Title: "Fin antes", ColumnID: col, CategoryID: 1, StartDate: "2025-01-10", EndDate: "2025-01-01"},
		{Title: "Fecha mala", ColumnID: col, CategoryID: 1, StartDate: "01/01/2025", EndDate: "2025-01-10"},
	}
	for i, task := range invalidTasks {
		if _, err := d.CreateTask(task); err == nil {
			t.Errorf("case %d: CreateTask should have failed", i)
		}
	}

	valid := createTestTask(t, d, "Válida", col)
	valid.EndDate = "2024-12-31"
	if err := d.UpdateTask(valid.ID, valid); err == nil {
		t.Error("UpdateTask should reject end before start")
	}

	if _, err := d.CreateColumn("   ", "#fff", ""); err == nil {
		t.Error("CreateColumn should reject empty name")
	}
	if _, err := d.CreateCategory("   ", "#fff", "x"); err == nil {
		t.Error("CreateCategory should reject empty name")
	}
	if err := d.UpdateSetting("hours_per_day", "99"); err == nil {
		t.Error("UpdateSetting should reject out-of-range hours_per_day")
	}
	if err := d.UpdateSetting("theme", "neon"); err == nil {
		t.Error("UpdateSetting should reject invalid theme")
	}
}

func TestSearchEscapesLikeWildcards(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)
	createTestTask(t, d, "100% completado", col)
	createTestTask(t, d, "otra tarea", col)
	createTestTask(t, d, "a_b", col)

	_, total, err := d.GetBoardTasks(models.TaskFilter{Search: "%"})
	if err != nil {
		t.Fatalf("search %%: %v", err)
	}
	if total != 1 {
		t.Errorf("search '%%' matched %d tasks, want 1 (literal %%)", total)
	}
	_, total, err = d.GetBoardTasks(models.TaskFilter{Search: "_"})
	if err != nil {
		t.Fatalf("search _: %v", err)
	}
	if total != 1 {
		t.Errorf("search '_' matched %d tasks, want 1 (literal _)", total)
	}
}

func TestAllRichTextHandlesNullAuditValues(t *testing.T) {
	d := setupTestDBWithData(t)
	if _, err := d.conn.Exec("UPDATE task_changes SET old_value = NULL, new_value = NULL"); err != nil {
		t.Fatalf("nullify audit values: %v", err)
	}
	if _, err := d.AllRichText(); err != nil {
		t.Fatalf("AllRichText with NULL values: %v", err)
	}
}

func TestAuditLogRecordsEveryTaskMutation(t *testing.T) {
	d := setupTestDB(t)
	col1 := int64Ptr(1)
	col2 := int64Ptr(2)
	task := createTestTask(t, d, "Original", col1)

	updated := task
	updated.Title = "Editada"
	if err := d.UpdateTask(task.ID, updated); err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if _, err := d.AddTaskTime(task.ID, 3600, "2025-01-01", "manual"); err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}
	if err := d.MoveTask(task.ID, col2, 0); err != nil {
		t.Fatalf("MoveTask column: %v", err)
	}
	if _, err := d.CreateTask(models.Task{
		Title: "Otra", ColumnID: col2, CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	}); err != nil {
		t.Fatalf("CreateTask otra: %v", err)
	}
	if err := d.MoveTask(task.ID, col2, 99); err != nil {
		t.Fatalf("MoveTask reorder: %v", err)
	}
	if err := d.ArchiveTask(task.ID); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}
	if err := d.UnarchiveTask(task.ID); err != nil {
		t.Fatalf("UnarchiveTask: %v", err)
	}
	dup, err := d.DuplicateTask(task.ID)
	if err != nil {
		t.Fatalf("DuplicateTask: %v", err)
	}

	changes, err := d.GetTaskChanges(task.ID, 100, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges: %v", err)
	}
	seen := map[string]bool{}
	for _, ch := range changes {
		seen[ch.ChangeType+":"+ch.Field] = true
	}
	for _, want := range []string{
		"create:",
		"update:title",
		"update:total_seconds",
		"move:column_id",
		"reorder:position",
		"archive:",
		"unarchive:",
	} {
		if !seen[want] {
			t.Errorf("audit log missing %q; got %v", want, seen)
		}
	}
	dupChanges, err := d.GetTaskChanges(dup.ID, 10, 0)
	if err != nil {
		t.Fatalf("GetTaskChanges dup: %v", err)
	}
	if len(dupChanges) == 0 || dupChanges[0].ChangeType != "duplicate" {
		t.Errorf("duplicate task audit log = %+v, want a duplicate entry", dupChanges)
	}
}

func TestTaskMutationRollsBackWhenAuditLogFails(t *testing.T) {
	d := setupTestDB(t)
	task := createTestTask(t, d, "Original", int64Ptr(1))
	if _, err := d.conn.Exec("DROP TABLE task_changes"); err != nil {
		t.Fatalf("drop task_changes: %v", err)
	}

	edited := task
	edited.Title = "Editada"
	if err := d.UpdateTask(task.ID, edited); err == nil {
		t.Fatal("UpdateTask should fail when the audit entry cannot be written")
	}
	tasks, _, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Original" {
		t.Errorf("task changed despite audit failure: %+v", tasks)
	}

	if _, err := d.CreateTask(models.Task{
		Title: "No debe quedar", ColumnID: int64Ptr(1), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	}); err == nil {
		t.Fatal("CreateTask should fail when the audit entry cannot be written")
	}
	tasks, _, err = d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("CreateTask persisted despite audit failure: %+v", tasks)
	}
}

func TestDeleteCategoryReassignsTasks(t *testing.T) {
	d := setupTestDB(t)
	cat, err := d.CreateCategory("Temporal", "#3B82F6", "🧪")
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	task := createTestTask(t, d, "Con categoría", int64Ptr(1))
	task.CategoryID = cat.ID
	if err := d.UpdateTask(task.ID, task); err != nil {
		t.Fatalf("UpdateTask category: %v", err)
	}
	if err := d.DeleteCategory(cat.ID); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}
	var categoryID int64
	if err := d.conn.QueryRow("SELECT category_id FROM tasks WHERE id=?", task.ID).Scan(&categoryID); err != nil {
		t.Fatalf("query task: %v", err)
	}
	if categoryID != 1 {
		t.Errorf("category_id = %d, want 1 (default category)", categoryID)
	}
}

func TestMoveTaskIgnoresArchivedSiblings(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)
	a := createTestTask(t, d, "A", col)
	b := createTestTask(t, d, "B", col)
	c := createTestTask(t, d, "C", col)
	if err := d.ArchiveTask(a.ID); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}

	if err := d.MoveTask(b.ID, col, 1); err != nil {
		t.Fatalf("MoveTask: %v", err)
	}

	rows, err := d.conn.Query("SELECT id, position FROM tasks WHERE column_id=1 AND archived=0 ORDER BY position ASC")
	if err != nil {
		t.Fatalf("query active tasks: %v", err)
	}
	defer rows.Close()
	var activeIDs []int64
	var activePositions []int
	for rows.Next() {
		var id int64
		var pos int
		if err := rows.Scan(&id, &pos); err != nil {
			t.Fatalf("scan: %v", err)
		}
		activeIDs = append(activeIDs, id)
		activePositions = append(activePositions, pos)
	}
	if len(activeIDs) != 2 || activeIDs[0] != c.ID || activeIDs[1] != b.ID {
		t.Fatalf("active order = %v, want [%d %d]", activeIDs, c.ID, b.ID)
	}
	for i, pos := range activePositions {
		if pos != i {
			t.Errorf("active position[%d] = %d, want %d", i, pos, i)
		}
	}
	var archivedPos int
	if err := d.conn.QueryRow("SELECT position FROM tasks WHERE id=?", a.ID).Scan(&archivedPos); err != nil {
		t.Fatalf("query archived position: %v", err)
	}
	if archivedPos != 0 {
		t.Errorf("archived task position = %d, want 0 (untouched)", archivedPos)
	}
}

func TestDeleteColumnMovesTasksToBacklogTailAndAudits(t *testing.T) {
	d := setupTestDB(t)
	if _, err := d.CreateTask(models.Task{
		Title: "Backlog previo", CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	}); err != nil {
		t.Fatalf("CreateTask backlog: %v", err)
	}
	col := int64Ptr(1)
	x := createTestTask(t, d, "X", col)
	y := createTestTask(t, d, "Y", col)

	if err := d.DeleteColumn(1); err != nil {
		t.Fatalf("DeleteColumn: %v", err)
	}

	rows, err := d.conn.Query("SELECT id, position, in_backlog, column_id FROM tasks WHERE id IN (?, ?) ORDER BY id", x.ID, y.ID)
	if err != nil {
		t.Fatalf("query moved tasks: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var pos int
		var inBacklog bool
		var columnID sql.NullInt64
		if err := rows.Scan(&id, &pos, &inBacklog, &columnID); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if columnID.Valid || !inBacklog {
			t.Errorf("task %d column_id=%v in_backlog=%v, want NULL/true", id, columnID, inBacklog)
		}
		if id == x.ID && pos != 1 {
			t.Errorf("X position = %d, want 1 (after the existing backlog task)", pos)
		}
		if id == y.ID && pos != 2 {
			t.Errorf("Y position = %d, want 2", pos)
		}
	}

	for _, taskID := range []int64{x.ID, y.ID} {
		changes, err := d.GetTaskChanges(taskID, 50, 0)
		if err != nil {
			t.Fatalf("GetTaskChanges: %v", err)
		}
		var logged bool
		for _, ch := range changes {
			if ch.ChangeType == "move" && ch.Field == "column_id" && ch.OldValue == "Pendiente" && ch.NewValue == "Backlog" {
				logged = true
			}
		}
		if !logged {
			t.Errorf("task %d has no move-to-backlog audit entry: %+v", taskID, changes)
		}
	}
}

func TestDeleteCategoryAuditsReassignedTasks(t *testing.T) {
	d := setupTestDB(t)
	cat, err := d.CreateCategory("Temporal", "#123456", "🧪")
	if err != nil {
		t.Fatalf("CreateCategory: %v", err)
	}
	var ids []int64
	for _, title := range []string{"Uno", "Dos"} {
		task := createTestTask(t, d, title, int64Ptr(1))
		task.CategoryID = cat.ID
		if err := d.UpdateTask(task.ID, task); err != nil {
			t.Fatalf("UpdateTask category: %v", err)
		}
		ids = append(ids, task.ID)
	}

	if err := d.DeleteCategory(cat.ID); err != nil {
		t.Fatalf("DeleteCategory: %v", err)
	}

	for _, id := range ids {
		changes, err := d.GetTaskChanges(id, 50, 0)
		if err != nil {
			t.Fatalf("GetTaskChanges: %v", err)
		}
		var logged bool
		for _, ch := range changes {
			if ch.ChangeType == "update" && ch.Field == "category_id" && ch.OldValue == "Temporal" && ch.NewValue == "Sin categoría" {
				logged = true
			}
		}
		if !logged {
			t.Errorf("task %d has no category reassignment audit entry: %+v", id, changes)
		}
	}
}

func TestTaskReferencesMustExist(t *testing.T) {
	d := setupTestDB(t)
	notFound := apperr.New(apperr.CodeNotFound, "")

	base := models.Task{
		Title: "Ref", ColumnID: int64Ptr(99), CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	}
	if _, err := d.CreateTask(base); !errors.Is(err, notFound) {
		t.Errorf("CreateTask with missing column error = %v, want not_found", err)
	}
	base.ColumnID = int64Ptr(1)
	base.CategoryID = 99
	if _, err := d.CreateTask(base); !errors.Is(err, notFound) {
		t.Errorf("CreateTask with missing category error = %v, want not_found", err)
	}

	valid := createTestTask(t, d, "Válida", int64Ptr(1))
	valid.ColumnID = int64Ptr(99)
	if err := d.UpdateTask(valid.ID, valid); !errors.Is(err, notFound) {
		t.Errorf("UpdateTask with missing column error = %v, want not_found", err)
	}
	valid.ColumnID = int64Ptr(1)
	valid.CategoryID = 99
	if err := d.UpdateTask(valid.ID, valid); !errors.Is(err, notFound) {
		t.Errorf("UpdateTask with missing category error = %v, want not_found", err)
	}
}

func TestTaskDateFilterValidation(t *testing.T) {
	d := setupTestDB(t)
	if _, _, err := d.GetBoardTasks(models.TaskFilter{DateFrom: "01/01/2025"}); !errors.Is(err, apperr.New(apperr.CodeDateInvalid, "")) {
		t.Errorf("malformed date error = %v, want date_invalid", err)
	}
	if _, _, err := d.GetBoardTasks(models.TaskFilter{DateFrom: "2025-01-10", DateTo: "2025-01-01"}); !errors.Is(err, apperr.New(apperr.CodeDateRangeInvalid, "")) {
		t.Errorf("inverted range error = %v, want date_range_invalid", err)
	}
}

func TestGetTaskStatsRejectsHugeRange(t *testing.T) {
	d := setupTestDB(t)
	if _, err := d.GetTaskStats("2000-01-01", "2020-01-01", false); !errors.Is(err, apperr.New(apperr.CodeDateRangeInvalid, "")) {
		t.Errorf("GetTaskStats huge range error = %v, want date_range_invalid", err)
	}
}

func TestArchiveAndUnarchiveAreIdempotent(t *testing.T) {
	d := setupTestDB(t)
	task := createTestTask(t, d, "Idempotente", int64Ptr(1))
	for i := 0; i < 2; i++ {
		if err := d.ArchiveTask(task.ID); err != nil {
			t.Fatalf("ArchiveTask #%d: %v", i, err)
		}
	}
	countChanges := func(changeType string) int {
		changes, err := d.GetTaskChanges(task.ID, 100, 0)
		if err != nil {
			t.Fatalf("GetTaskChanges: %v", err)
		}
		n := 0
		for _, ch := range changes {
			if ch.ChangeType == changeType {
				n++
			}
		}
		return n
	}
	if got := countChanges("archive"); got != 1 {
		t.Errorf("archive audit entries = %d, want 1", got)
	}
	for i := 0; i < 2; i++ {
		if err := d.UnarchiveTask(task.ID); err != nil {
			t.Fatalf("UnarchiveTask #%d: %v", i, err)
		}
	}
	if got := countChanges("unarchive"); got != 1 {
		t.Errorf("unarchive audit entries = %d, want 1", got)
	}
}

func TestActiveColumnPositionsStayContiguous(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)
	assertContiguous := func(label string) {
		t.Helper()
		rows, err := d.conn.Query(
			"SELECT position FROM tasks WHERE column_id=1 AND archived=0 ORDER BY position ASC, id ASC",
		)
		if err != nil {
			t.Fatalf("%s: query positions: %v", label, err)
		}
		defer rows.Close()
		var positions []int
		for rows.Next() {
			var pos int
			if err := rows.Scan(&pos); err != nil {
				t.Fatalf("%s: scan: %v", label, err)
			}
			positions = append(positions, pos)
		}
		for i, pos := range positions {
			if pos != i {
				t.Errorf("%s: active position[%d] = %d, want %d (all: %v)", label, i, pos, i, positions)
			}
		}
	}

	a := createTestTask(t, d, "A", col)
	b := createTestTask(t, d, "B", col)
	c := createTestTask(t, d, "C", col)
	if err := d.ArchiveTask(b.ID); err != nil {
		t.Fatalf("ArchiveTask B: %v", err)
	}
	assertContiguous("archive")
	var bPos int
	if err := d.conn.QueryRow("SELECT position FROM tasks WHERE id=?", b.ID).Scan(&bPos); err != nil {
		t.Fatalf("query archived position: %v", err)
	}
	if bPos != 1 {
		t.Errorf("archived B position = %d, want 1 (untouched)", bPos)
	}

	extra := createTestTask(t, d, "D", col)
	assertContiguous("create")

	if err := d.UnarchiveTask(b.ID); err != nil {
		t.Fatalf("UnarchiveTask B: %v", err)
	}
	assertContiguous("unarchive")

	extra.ColumnID = int64Ptr(2)
	if err := d.UpdateTask(extra.ID, extra); err != nil {
		t.Fatalf("UpdateTask move D: %v", err)
	}
	assertContiguous("update")

	if err := d.DeleteTask(c.ID); err != nil {
		t.Fatalf("DeleteTask C: %v", err)
	}
	assertContiguous("delete")

	// The untouched task A is still first.
	var aPos int
	if err := d.conn.QueryRow("SELECT position FROM tasks WHERE id=?", a.ID).Scan(&aPos); err != nil {
		t.Fatalf("query A position: %v", err)
	}
	if aPos != 0 {
		t.Errorf("A position = %d, want 0", aPos)
	}
}

func TestDuplicateArchivedTaskCreatesActiveCopy(t *testing.T) {
	d := setupTestDB(t)
	col := int64Ptr(1)
	original := createTestTask(t, d, "Archivada", col)
	if _, err := d.AddTaskTime(original.ID, 3600, "2025-01-02", "manual"); err != nil {
		t.Fatalf("AddTaskTime: %v", err)
	}
	if err := d.ArchiveTask(original.ID); err != nil {
		t.Fatalf("ArchiveTask: %v", err)
	}

	dup, err := d.DuplicateTask(original.ID)
	if err != nil {
		t.Fatalf("DuplicateTask: %v", err)
	}
	if dup.Archived {
		t.Error("duplicate archived = true, want false (active copy)")
	}
	if dup.ColumnID == nil || *dup.ColumnID != 1 {
		t.Errorf("duplicate column = %v, want 1", dup.ColumnID)
	}
	if dup.TotalSeconds != 3600 {
		t.Errorf("duplicate total = %d, want 3600", dup.TotalSeconds)
	}
	entries, err := d.GetTaskTimeEntries(dup.ID)
	if err != nil {
		t.Fatalf("GetTaskTimeEntries: %v", err)
	}
	if len(entries) != 1 || entries[0].Seconds != 3600 {
		t.Errorf("duplicate time entries = %+v, want one 3600s entry", entries)
	}
	board, total, err := d.GetBoardTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBoardTasks: %v", err)
	}
	if total != 1 || len(board) != 1 || board[0].ID != dup.ID {
		t.Errorf("board = %+v (total %d), want only the duplicate %d", board, total, dup.ID)
	}

	// A backlog original also produces an active backlog copy.
	backlogOriginal, err := d.CreateTask(models.Task{
		Title: "Backlog archivada", CategoryID: 1,
		StartDate: "2025-01-01", EndDate: "2025-01-10",
	})
	if err != nil {
		t.Fatalf("CreateTask backlog: %v", err)
	}
	if err := d.ArchiveTask(backlogOriginal.ID); err != nil {
		t.Fatalf("ArchiveTask backlog: %v", err)
	}
	backlogDup, err := d.DuplicateTask(backlogOriginal.ID)
	if err != nil {
		t.Fatalf("DuplicateTask backlog: %v", err)
	}
	if backlogDup.Archived || backlogDup.ColumnID != nil {
		t.Errorf("backlog duplicate = archived:%v column:%v, want active backlog", backlogDup.Archived, backlogDup.ColumnID)
	}
	backlogTasks, backlogTotal, err := d.GetBacklogTasks(models.TaskFilter{})
	if err != nil {
		t.Fatalf("GetBacklogTasks: %v", err)
	}
	if backlogTotal != 1 || len(backlogTasks) != 1 || backlogTasks[0].ID != backlogDup.ID {
		t.Errorf("backlog = %+v (total %d), want only the duplicate %d", backlogTasks, backlogTotal, backlogDup.ID)
	}
}
