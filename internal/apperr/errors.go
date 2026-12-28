// Package apperr defines user-facing error codes shared with the frontend.
// The message serialized to JavaScript has the form "apperr:<code>: <detail>":
// the frontend maps <code> to a translated message, while <detail> keeps the
// English technical context for logs and debugging.
package apperr

import "fmt"

// Code is a stable identifier translated by the frontend i18n catalog.
type Code string

const (
	CodeDateInvalid           Code = "date_invalid"
	CodeTaskTitleRequired     Code = "task_title_required"
	CodeTaskDurationNegative  Code = "task_duration_negative"
	CodeTaskDatesInverted     Code = "task_dates_inverted"
	CodeTaskClaimed           Code = "task_claimed"
	CodeActorRequired         Code = "actor_required"
	CodeAssigneeRequired      Code = "assignee_required"
	CodeColumnNameRequired    Code = "column_name_required"
	CodeColumnSortInvalid     Code = "column_sort_invalid"
	CodeColumnOrderInvalid    Code = "column_order_invalid"
	CodeCategoryNameRequired  Code = "category_name_required"
	CodeHoursPerDayInvalid    Code = "hours_per_day_invalid"
	CodeThemeInvalid          Code = "theme_invalid"
	CodeLanguageInvalid       Code = "language_invalid"
	CodeDurationFormatInvalid Code = "duration_format_invalid"
	CodeDateFormatInvalid     Code = "date_format_invalid"
	CodeToastPositionInvalid  Code = "toast_position_invalid"
	CodeMetricsFormatInvalid  Code = "metrics_format_invalid"
	CodeDateRangeInvalid      Code = "date_range_invalid"
	CodeTimeSecondsInvalid    Code = "time_seconds_invalid"
	CodeTimeSourceInvalid     Code = "time_source_invalid"
	CodeTimerRangeInvalid     Code = "timer_range_invalid"
	CodeNotFound              Code = "not_found"
	CodeDefaultCategory       Code = "default_category_undeletable"
	CodeImageTooLarge         Code = "image_too_large"
	CodeImageEmpty            Code = "image_empty"
	CodeImageTypeUnsupported  Code = "image_type_unsupported"
	CodeImageDataInvalid      Code = "image_data_invalid"
	CodeDurationEmpty         Code = "duration_empty"
	CodeDurationTokenInvalid  Code = "duration_token_invalid"
	CodeDurationNumberInvalid Code = "duration_number_invalid"
	CodeDurationUnitInvalid   Code = "duration_unit_invalid"
	CodeDBUnavailable         Code = "db_unavailable"
	CodeStartupDataDir        Code = "startup_data_dir"
	CodeStartupCreateDir      Code = "startup_create_dir"
	CodeStartupOpenDB         Code = "startup_open_db"
	CodeStartupMigrateDB      Code = "startup_migrate_db"
	CodeStartupLoadSettings   Code = "startup_load_settings"
)

// Error is a user-facing error carrying a translatable code and an English detail.
type Error struct {
	Code   Code
	detail string
}

// New creates a coded error with an optional English format detail.
func New(code Code, format string, args ...any) *Error {
	detail := ""
	if format != "" {
		detail = fmt.Sprintf(format, args...)
	}
	return &Error{Code: code, detail: detail}
}

// Error serializes the code together with the English detail.
func (e *Error) Error() string {
	if e.detail == "" {
		return "apperr:" + string(e.Code)
	}
	return "apperr:" + string(e.Code) + ": " + e.detail
}

// Is lets errors.Is compare coded errors by code, not by message or pointer.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}
