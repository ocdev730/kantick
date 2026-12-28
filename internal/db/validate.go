package db

import (
	"strconv"
	"strings"
	"time"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

const dateLayout = "2006-01-02"

// parseDate validates a YYYY-MM-DD date string (ignoring any time suffix for
// backwards compatibility with legacy rows).
func parseDate(value string) (time.Time, error) {
	raw := value
	if len(raw) > 10 {
		raw = raw[:10]
	}
	if len(raw) != 10 {
		return time.Time{}, apperr.New(apperr.CodeDateInvalid, "invalid date %q (expected YYYY-MM-DD)", value)
	}
	t, err := time.Parse(dateLayout, raw)
	if err != nil {
		return time.Time{}, apperr.New(apperr.CodeDateInvalid, "invalid date %q (expected YYYY-MM-DD)", value)
	}
	return t, nil
}

// normalizeTask validates and trims user-provided task fields.
func normalizeTask(task *models.Task) error {
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		return apperr.New(apperr.CodeTaskTitleRequired, "task title is required")
	}
	start, err := parseDate(task.StartDate)
	if err != nil {
		return err
	}
	end, err := parseDate(task.EndDate)
	if err != nil {
		return err
	}
	if end.Before(start) {
		return apperr.New(apperr.CodeTaskDatesInverted, "end date cannot be before start date")
	}
	task.StartDate = start.Format(dateLayout)
	task.EndDate = end.Format(dateLayout)
	if task.CategoryID <= 0 {
		task.CategoryID = 1
	}
	// Free-form actor names are case-insensitive: stored and filtered as
	// UPPERCASE so "codex-1" and "Codex-1" are the same actor.
	task.Assignee = normalizeAssignee(task.Assignee)
	return nil
}

// normalizeActor validates the identity used in claim/release and the audit log.
// Names are case-insensitive and stored/filtered as UPPERCASE.
func normalizeActor(actor string) (string, error) {
	actor = normalizeAssignee(actor)
	if actor == "" {
		return "", apperr.New(apperr.CodeActorRequired, "actor is required")
	}
	return actor, nil
}

// normalizeAssignee trims and uppercases a free-form assignee name. Empty is
// valid and means unassigned.
func normalizeAssignee(name string) string {
	return strings.ToUpper(strings.TrimSpace(name))
}

// validColumnSorts are the sort keys tasks_query.go understands for a column.
var validColumnSorts = map[string]bool{
	"":            true,
	"recent":      true,
	"oldest":      true,
	"most_hours":  true,
	"least_hours": true,
}

func validateColumn(name, color, sortDefault string) (string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", apperr.New(apperr.CodeColumnNameRequired, "column name is required")
	}
	if strings.TrimSpace(color) == "" {
		color = "#6B7280"
	}
	if !validColumnSorts[sortDefault] {
		return "", "", apperr.New(apperr.CodeColumnSortInvalid, "invalid column default sort %q", sortDefault)
	}
	return name, color, nil
}

func validateCategory(name, color, icon string) (string, string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", "", apperr.New(apperr.CodeCategoryNameRequired, "category name is required")
	}
	if strings.TrimSpace(color) == "" {
		color = "#6B7280"
	}
	if strings.TrimSpace(icon) == "" {
		icon = "📋"
	}
	return name, color, icon, nil
}

// validateSetting rejects malformed known settings; unknown keys pass through.
func validateSetting(key, value string) error {
	switch key {
	case "hours_per_day":
		hpd, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil || hpd < 1 || hpd > 24 {
			return apperr.New(apperr.CodeHoursPerDayInvalid, "hours per day must be between 1 and 24")
		}
	case "theme":
		if value != "system" && value != "light" && value != "dark" {
			return apperr.New(apperr.CodeThemeInvalid, "invalid theme %q", value)
		}
	case "language":
		switch value {
		case "es", "en", "pt":
		default:
			return apperr.New(apperr.CodeLanguageInvalid, "invalid language %q", value)
		}
	case "duration_format":
		switch value {
		case "1h 30min", "1:30", "1:30:45", "1.5h", "90min":
		default:
			return apperr.New(apperr.CodeDurationFormatInvalid, "invalid duration format %q", value)
		}
	case "toast_position":
		switch value {
		case "bottom-right", "bottom-left", "bottom-center", "top-right", "top-left", "top-center":
		default:
			return apperr.New(apperr.CodeToastPositionInvalid, "invalid toast position %q", value)
		}
	case "metrics_format":
		switch value {
		case "default", "1h 30min", "1:30", "1:30:45", "1.5h", "90min":
		default:
			return apperr.New(apperr.CodeMetricsFormatInvalid, "invalid metrics format %q", value)
		}
	case "date_format":
		switch value {
		case "auto", "dd/MM/yyyy", "MM/dd/yyyy", "yyyy-MM-dd":
		default:
			return apperr.New(apperr.CodeDateFormatInvalid, "invalid date format %q", value)
		}
	}
	return nil
}

// escapeLike escapes LIKE wildcards so user search text matches literally.
func escapeLike(value string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return replacer.Replace(value)
}
