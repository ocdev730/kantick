package models

// Column represents a kanban column on the tablero view.
type Column struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Position    int    `json:"position"`
	Color       string `json:"color"`
	SortDefault string `json:"sort_default"` // "", "recent", "oldest", "most_hours", "least_hours"
	CreatedAt   string `json:"created_at"`
}

// Category represents a task category for classification.
type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	Icon      string `json:"icon"` // emoji string
	CreatedAt string `json:"created_at"`
}

// Task represents a task with time tracking information.
type Task struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	ColumnID     *int64 `json:"column_id,omitempty"` // NULL = backlog
	CategoryID   int64  `json:"category_id"`
	Assignee     string `json:"assignee"` // empty = unassigned; free-form name (agent or human)
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	TotalSeconds int    `json:"total_seconds"`
	Position     int    `json:"position"`
	InBacklog    bool   `json:"in_backlog"`
	Archived     bool   `json:"archived"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// TimeEntry represents a time increment recorded for a task on a work date.
type TimeEntry struct {
	ID         int64  `json:"id"`
	TaskID     int64  `json:"task_id"`
	Seconds    int    `json:"seconds"`
	WorkDate   string `json:"work_date"` // YYYY-MM-DD local
	RecordedAt string `json:"recorded_at"`
	Source     string `json:"source"` // manual | timer
}

// TimerSegment is one active interval of a timer session in Unix milliseconds.
type TimerSegment struct {
	StartedAtMs int64 `json:"started_at_ms"`
	EndedAtMs   int64 `json:"ended_at_ms"`
}

// TimerDayPreview is the active time attributed to one local calendar day.
type TimerDayPreview struct {
	WorkDate string `json:"work_date"`
	ActiveMs int64  `json:"active_ms"`
	Seconds  int    `json:"seconds"`
}

// TimerSessionPreview is the result of calculating a timer session without saving it.
type TimerSessionPreview struct {
	TotalMs      int64             `json:"total_ms"`
	TotalSeconds int               `json:"total_seconds"`
	Days         []TimerDayPreview `json:"days"`
}

// TaskChange represents an audit log entry for a task.
type TaskChange struct {
	ID         int64  `json:"id"`
	TaskID     int64  `json:"task_id"`
	ChangeType string `json:"change_type"` // create, update, move, archive, duplicate, delete
	Field      string `json:"field,omitempty"`
	OldValue   string `json:"old_value,omitempty"`
	NewValue   string `json:"new_value,omitempty"`
	Actor      string `json:"actor,omitempty"` // who made the change (empty = local UI)
	ChangedAt  string `json:"changed_at"`
}

// TaskSummary is the lightweight task projection used by pickers (ID + title).
type TaskSummary struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// BoardTask is a DTO that enriches a Task with category display info and computed fields.
type BoardTask struct {
	Task
	ColumnName    string  `json:"column_name"`
	CategoryName  string  `json:"category_name"`
	CategoryColor string  `json:"category_color"`
	DailyAvg      float64 `json:"daily_avg"`
}

// TaskListResult is the payload returned to the frontend for task listings.
// The tasks and the total count travel together in one struct so the binding
// has a single return value plus optional error.
type TaskListResult struct {
	Tasks []BoardTask `json:"tasks"`
	Total int         `json:"total"`
}

// MetricsResponse is the top-level DTO for the metrics view.
type MetricsResponse struct {
	Total          float64        `json:"total_hours"`
	DailyBreakdown []DayHour      `json:"daily_breakdown"`
	CategoryDist   []CategoryDist `json:"category_distribution"`
	Top5           []TopTask      `json:"top_5"`
	ExcessTasks    []ExcessTask   `json:"excess_tasks"`
	ExcessDays     []ExcessDay    `json:"excess_days"`
}

// DayHour represents hours worked on a single day.
type DayHour struct {
	Date  string  `json:"date"`
	Hours float64 `json:"hours"`
}

// CategoryDist represents hours per category.
type CategoryDist struct {
	Name  string  `json:"name"`
	Color string  `json:"color"`
	Hours float64 `json:"hours"`
}

// TopTask represents a task in the top 5 by hours.
type TopTask struct {
	ID    int64   `json:"id"`
	Title string  `json:"title"`
	Hours float64 `json:"hours"`
}

// ExcessTask represents a task that exceeds the daily hour limit.
type ExcessTask struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	StartDate string  `json:"start_date"`
	EndDate   string  `json:"end_date"`
	Total     float64 `json:"total_hours"`
	DailyAvg  float64 `json:"daily_avg"`
	Excess    float64 `json:"excess_hours"`
}

// ExcessDay represents a day that exceeds the daily hour limit.
type ExcessDay struct {
	Date   string  `json:"date"`
	Total  float64 `json:"total_hours"`
	Excess float64 `json:"excess_hours"`
}

// TaskFilter holds filtering, sorting, and pagination parameters for task queries.
type TaskFilter struct {
	DateFrom    string  `json:"date_from"`
	DateTo      string  `json:"date_to"`
	Search      string  `json:"search"`
	CategoryIDs []int64 `json:"category_ids"`
	Columns     []int64 `json:"columns"` // visible column IDs
	Assignee    string  `json:"assignee"`   // exact assignee name; empty = any
	Unassigned  bool    `json:"unassigned"` // only tasks with assignee = ""
	SortBy      string  `json:"sort_by"` // position, recent, oldest, most_hours, least_hours
	Page        int     `json:"page"`
	PageSize    int     `json:"page_size"`
}
