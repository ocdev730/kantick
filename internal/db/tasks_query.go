package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

type taskScope int

const (
	scopeBoard taskScope = iota
	scopeBacklog
	scopeArchived
	scopeAll
)

// GetBoardTasks returns tasks in columns (not backlog, not archived) with filtering/pagination.
func (d *DB) GetBoardTasks(filter models.TaskFilter) ([]models.BoardTask, int, error) {
	return d.queryTasks(filter, scopeBoard)
}

// GetBacklogTasks returns backlog tasks (no column_id, in_backlog=true) with filtering/pagination.
func (d *DB) GetBacklogTasks(filter models.TaskFilter) ([]models.BoardTask, int, error) {
	return d.queryTasks(filter, scopeBacklog)
}

// GetArchivedTasks returns archived tasks (from any column or backlog) with filtering/pagination.
func (d *DB) GetArchivedTasks(filter models.TaskFilter) ([]models.BoardTask, int, error) {
	return d.queryTasks(filter, scopeArchived)
}

// GetAllTasks returns every task (board, backlog and archived) with
// filtering/pagination.
func (d *DB) GetAllTasks(filter models.TaskFilter) ([]models.BoardTask, int, error) {
	return d.queryTasks(filter, scopeAll)
}

// ListActiveTaskSummaries returns ID + title for every non-archived task,
// without descriptions or joins, for lightweight pickers. Most recently
// updated tasks come first; ties are broken by newest ID.
func (d *DB) ListActiveTaskSummaries() ([]models.TaskSummary, error) {
	rows, err := d.conn.Query(
		"SELECT id, title FROM tasks WHERE archived = 0 ORDER BY updated_at DESC, id DESC",
	)
	if err != nil {
		return nil, fmt.Errorf("query active task summaries: %w", err)
	}
	defer rows.Close()
	summaries := make([]models.TaskSummary, 0)
	for rows.Next() {
		var s models.TaskSummary
		if err := rows.Scan(&s.ID, &s.Title); err != nil {
			return nil, fmt.Errorf("scan active task summary: %w", err)
		}
		summaries = append(summaries, s)
	}
	return summaries, rows.Err()
}

// queryTasks is the shared implementation for board, backlog and archived task queries.
func (d *DB) queryTasks(filter models.TaskFilter, scope taskScope) ([]models.BoardTask, int, error) {
	// Validate date filters before touching the database: a malformed date or an
	// inverted range is a user error, not an empty result.
	if filter.DateFrom != "" || filter.DateTo != "" {
		var from, to time.Time
		var err error
		if filter.DateFrom != "" {
			from, err = parseDate(filter.DateFrom)
			if err != nil {
				return nil, 0, err
			}
		}
		if filter.DateTo != "" {
			to, err = parseDate(filter.DateTo)
			if err != nil {
				return nil, 0, err
			}
		}
		if filter.DateFrom != "" && filter.DateTo != "" && to.Before(from) {
			return nil, 0, apperr.New(apperr.CodeDateRangeInvalid, "to date cannot be before from date")
		}
	}

	where := []string{}
	args := []any{}

	switch scope {
	case scopeArchived:
		where = append(where, "t.archived = 1")
	case scopeBacklog:
		where = append(where, "t.archived = 0", "t.column_id IS NULL AND t.in_backlog = 1")
	case scopeAll:
		// No scope restriction: every task including archived ones.
	default:
		where = append(where, "t.archived = 0", "t.column_id IS NOT NULL")
	}

	// Date filters match tasks whose range overlaps the selected period.
	if filter.DateFrom != "" {
		where = append(where, "t.end_date >= ?")
		args = append(args, filter.DateFrom)
	}
	if filter.DateTo != "" {
		where = append(where, "t.start_date <= ?")
		args = append(args, filter.DateTo)
	}
	if filter.Search != "" {
		// Descriptions are HTML: strip the tags before matching so a search for
		// "tarea" does not match every row with a <p> tag.
		where = append(where, "(t.title LIKE ? ESCAPE '\\' OR "+plainTextSQLFunc+"(t.description) LIKE ? ESCAPE '\\')")
		searchTerm := "%" + escapeLike(filter.Search) + "%"
		args = append(args, searchTerm, searchTerm)
	}
	if len(filter.CategoryIDs) > 0 {
		placeholders := make([]string, len(filter.CategoryIDs))
		for i, cid := range filter.CategoryIDs {
			placeholders[i] = "?"
			args = append(args, cid)
		}
		where = append(where, fmt.Sprintf("t.category_id IN (%s)", strings.Join(placeholders, ",")))
	}
	if len(filter.Columns) > 0 {
		placeholders := make([]string, len(filter.Columns))
		for i, col := range filter.Columns {
			placeholders[i] = "?"
			args = append(args, col)
		}
		where = append(where, fmt.Sprintf("t.column_id IN (%s)", strings.Join(placeholders, ",")))
	}
	if filter.Unassigned {
		where = append(where, "t.assignee = ''")
	} else if filter.Assignee != "" {
		// Assignees are stored UPPERCASE; normalize the filter so the lookup
		// is case-insensitive (and the index on assignee still applies).
		where = append(where, "t.assignee = ?")
		args = append(args, strings.ToUpper(strings.TrimSpace(filter.Assignee)))
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) FROM tasks t" + whereSQL
	if err := d.conn.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}

	// Sort
	orderBy := "t.position ASC"
	switch filter.SortBy {
	case "recent":
		orderBy = "t.created_at DESC"
	case "oldest":
		orderBy = "t.created_at ASC"
	case "most_hours":
		orderBy = "t.total_seconds DESC"
	case "least_hours":
		orderBy = "t.total_seconds ASC"
	}

	// Pagination
	page := max(filter.Page, 1)
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT t.id, t.title, t.description, t.column_id, t.category_id, t.assignee,
		       t.start_date, t.end_date, t.total_seconds, t.position,
		       t.in_backlog, t.archived, t.created_at, t.updated_at,
		       COALESCE(col.name, '') AS column_name,
		       COALESCE(c.name, '') AS category_name,
		       COALESCE(c.color, '') AS category_color,
		       (SELECT COUNT(DISTINCT te.work_date) FROM task_time_entries te WHERE te.task_id = t.id) AS worked_days
		FROM tasks t
		LEFT JOIN columns col ON t.column_id = col.id
		LEFT JOIN categories c ON t.category_id = c.id%s
		ORDER BY %s
		LIMIT ? OFFSET ?`, whereSQL, orderBy)

	args = append(args, pageSize, offset)
	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	var tasks []models.BoardTask
	for rows.Next() {
		var bt models.BoardTask
		var columnID sql.NullInt64
		var workedDays int

		if err := rows.Scan(
			&bt.ID, &bt.Title, &bt.Description, &columnID, &bt.CategoryID, &bt.Assignee,
			&bt.StartDate, &bt.EndDate, &bt.TotalSeconds, &bt.Position,
			&bt.InBacklog, &bt.Archived, &bt.CreatedAt, &bt.UpdatedAt,
			&bt.ColumnName, &bt.CategoryName, &bt.CategoryColor, &workedDays,
		); err != nil {
			return nil, 0, fmt.Errorf("scan task: %w", err)
		}

		if columnID.Valid {
			bt.ColumnID = &columnID.Int64
		}

		// Daily average is based on the days with registered time.
		if workedDays > 0 {
			bt.DailyAvg = float64(bt.TotalSeconds) / 3600.0 / float64(workedDays)
		}

		tasks = append(tasks, bt)
	}

	return tasks, total, rows.Err()
}
