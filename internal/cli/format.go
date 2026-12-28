package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"task-todo/internal/models"
)

// taskDetail is the enriched task payload used by show/add/edit/move.
type taskDetail struct {
	models.Task
	ColumnName   string `json:"column_name"`
	CategoryName string `json:"category_name"`
}

// formatDuration renders seconds as e.g. "2h 30m", "45m" or "12s".
func formatDuration(sec int) string {
	if sec < 0 {
		sec = 0
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	switch {
	case h > 0 && s > 0:
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	case h > 0:
		return fmt.Sprintf("%dh %02dm", h, m)
	case m > 0 && s > 0:
		return fmt.Sprintf("%dm %ds", m, s)
	case m > 0:
		return fmt.Sprintf("%dm", m)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

func parseTaskID(s string) (int64, error) {
	s = strings.TrimSpace(s)
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id <= 0 {
		return 0, newErr("INVALID_ID", 1, "invalid ID %q (expected a positive integer)", s)
	}
	return id, nil
}

func parseEntryID(s string) (int64, error) {
	return parseTaskID(s)
}

func columnChoices(cols []models.Column) []choice {
	cs := make([]choice, 0, len(cols))
	for _, c := range cols {
		cs = append(cs, choice{ID: c.ID, Name: c.Name})
	}
	return cs
}

func categoryChoices(cats []models.Category) []choice {
	cs := make([]choice, 0, len(cats))
	for _, c := range cats {
		cs = append(cs, choice{ID: c.ID, Name: c.Name})
	}
	return cs
}

func columnNameMap(cols []models.Column) map[int64]string {
	m := make(map[int64]string, len(cols))
	for _, c := range cols {
		m[c.ID] = c.Name
	}
	return m
}

func categoryNameMap(cats []models.Category) map[int64]string {
	m := make(map[int64]string, len(cats))
	for _, c := range cats {
		m[c.ID] = c.Name
	}
	return m
}

// printTasksTable renders tasks in a compact aligned table.
func printTasksTable(w io.Writer, tasks []models.BoardTask, colNames map[int64]string) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTITLE\tCOLUMN\tCATEGORY\tASSIGNEE\tTIME")
	for _, t := range tasks {
		col := "Backlog"
		if t.ColumnID != nil {
			if name, ok := colNames[*t.ColumnID]; ok {
				col = name
			} else {
				col = fmt.Sprintf("#%d", *t.ColumnID)
			}
		}
		if t.Archived {
			col += " (archived)"
		}
		cat := t.CategoryName
		if cat == "" {
			cat = "-"
		}
		assignee := t.Assignee
		if assignee == "" {
			assignee = "-"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n", t.ID, truncateRunes(t.Title, 60), col, cat, assignee, formatDuration(t.TotalSeconds))
	}
	_ = tw.Flush()
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

// pageEnvelope is the JSON contract for paginated listings.
func pageEnvelope(result models.TaskListResult, page, pageSize int) map[string]any {
	tasks := result.Tasks
	if tasks == nil {
		tasks = []models.BoardTask{}
	}
	hasMore := page*pageSize < result.Total
	return map[string]any{
		"tasks":     tasks,
		"total":     result.Total,
		"page":      page,
		"page_size": pageSize,
		"has_more":  hasMore,
	}
}

func todayLocal() string {
	return time.Now().Format("2006-01-02")
}
