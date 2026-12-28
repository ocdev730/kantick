package db

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

// normalizeWorkDate validates a YYYY-MM-DD date, defaulting to today when empty.
func normalizeWorkDate(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Now().Format(dateLayout), nil
	}
	parsed, err := parseDate(value)
	if err != nil {
		return "", err
	}
	return parsed.Format(dateLayout), nil
}

func validateTimeSource(source string) (string, error) {
	if source == "" {
		return "manual", nil
	}
	if source != "manual" && source != "timer" {
		return "", apperr.New(apperr.CodeTimeSourceInvalid, "invalid time source %q", source)
	}
	return source, nil
}

// adjustTaskTotalTx updates tasks.total_seconds by delta and logs the change.
// It returns the task's new total and fails with ErrNotFound when the task is missing.
func adjustTaskTotalTx(tx *sql.Tx, actor string, taskID int64, delta int) (int, error) {
	return adjustTaskTotalTxWithAudit(tx, actor, taskID, delta, true)
}

// adjustTaskTotalTxSilent updates tasks.total_seconds without logging a generic
// total change; callers write a specific time-entry audit record instead.
func adjustTaskTotalTxSilent(tx *sql.Tx, actor string, taskID int64, delta int) (int, error) {
	return adjustTaskTotalTxWithAudit(tx, actor, taskID, delta, false)
}

func adjustTaskTotalTxWithAudit(tx *sql.Tx, actor string, taskID int64, delta int, audit bool) (int, error) {
	var oldTotal int
	if err := tx.QueryRow("SELECT total_seconds FROM tasks WHERE id=?", taskID).Scan(&oldTotal); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, taskNotFound(taskID)
		}
		return 0, fmt.Errorf("get task %d total: %w", taskID, err)
	}
	newTotal := oldTotal + delta
	if newTotal < 0 {
		newTotal = 0
	}
	if _, err := tx.Exec(
		"UPDATE tasks SET total_seconds=?, updated_at=datetime('now') WHERE id=?",
		newTotal, taskID,
	); err != nil {
		return 0, fmt.Errorf("update task %d total: %w", taskID, err)
	}
	if audit && newTotal != oldTotal {
		if err := logChange(tx, actor, taskID, "update", "total_seconds",
			strconv.Itoa(oldTotal), strconv.Itoa(newTotal)); err != nil {
			return 0, err
		}
	}
	return newTotal, nil
}

func timeEntryAuditValue(seconds int, workDate, source string) string {
	payload, err := json.Marshal(struct {
		Seconds  int    `json:"seconds"`
		WorkDate string `json:"work_date"`
		Source   string `json:"source"`
	}{seconds, workDate, source})
	if err != nil {
		return ""
	}
	return string(payload)
}

func insertTimeEntryTx(
	tx *sql.Tx, taskID int64, seconds int, workDate, recordedAt, source string,
) (models.TimeEntry, error) {
	result, err := tx.Exec(
		`INSERT INTO task_time_entries (task_id, seconds, work_date, recorded_at, source)
		 VALUES (?, ?, ?, ?, ?)`,
		taskID, seconds, workDate, recordedAt, source,
	)
	if err != nil {
		return models.TimeEntry{}, fmt.Errorf("insert time entry: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return models.TimeEntry{}, fmt.Errorf("get time entry id: %w", err)
	}
	return models.TimeEntry{
		ID:         id,
		TaskID:     taskID,
		Seconds:    seconds,
		WorkDate:   workDate,
		RecordedAt: recordedAt,
		Source:     source,
	}, nil
}

// AddTaskTime records a manual or timer time increment on a task and updates
// tasks.total_seconds in the same transaction.
func (d *DB) AddTaskTime(taskID int64, seconds int, workDate, source string) (models.TimeEntry, error) {
	if seconds <= 0 {
		return models.TimeEntry{}, apperr.New(apperr.CodeTimeSecondsInvalid, "time must be greater than zero")
	}
	source, err := validateTimeSource(source)
	if err != nil {
		return models.TimeEntry{}, err
	}
	workDate, err = normalizeWorkDate(workDate)
	if err != nil {
		return models.TimeEntry{}, err
	}
	recordedAt := time.Now().UTC().Format(time.RFC3339)

	var entry models.TimeEntry
	err = d.withTx(func(tx *sql.Tx) error {
		if _, err := adjustTaskTotalTx(tx, d.actor, taskID, seconds); err != nil {
			return err
		}
		var err error
		entry, err = insertTimeEntryTx(tx, taskID, seconds, workDate, recordedAt, source)
		return err
	})
	if err != nil {
		return models.TimeEntry{}, err
	}
	return entry, nil
}

func calculateTimerSession(segments []models.TimerSegment) (models.TimerSessionPreview, error) {
	dayMs := make(map[string]int64)
	var totalMs int64
	for _, seg := range segments {
		if seg.EndedAtMs < seg.StartedAtMs {
			return models.TimerSessionPreview{}, apperr.New(apperr.CodeTimerRangeInvalid, "timer end cannot be before start")
		}
		if seg.EndedAtMs == seg.StartedAtMs {
			continue
		}
		totalMs += seg.EndedAtMs - seg.StartedAtMs
		cursor := time.UnixMilli(seg.StartedAtMs).In(time.Local)
		end := time.UnixMilli(seg.EndedAtMs).In(time.Local)
		for cursor.Before(end) {
			dayEnd := time.Date(cursor.Year(), cursor.Month(), cursor.Day()+1, 0, 0, 0, 0, time.Local)
			pieceEnd := end
			if dayEnd.Before(end) {
				pieceEnd = dayEnd
			}
			pieceMs := pieceEnd.Sub(cursor).Milliseconds()
			if pieceMs > 0 {
				dayMs[cursor.Format(dateLayout)] += pieceMs
			}
			cursor = pieceEnd
		}
	}

	workDates := make([]string, 0, len(dayMs))
	for workDate := range dayMs {
		workDates = append(workDates, workDate)
	}
	sort.Strings(workDates)

	preview := models.TimerSessionPreview{
		TotalMs:      totalMs,
		TotalSeconds: int(totalMs / 1000),
		Days:         make([]models.TimerDayPreview, 0, len(workDates)),
	}
	baseSeconds := 0
	for _, workDate := range workDates {
		activeMs := dayMs[workDate]
		seconds := int(activeMs / 1000)
		baseSeconds += seconds
		preview.Days = append(preview.Days, models.TimerDayPreview{
			WorkDate: workDate,
			ActiveMs: activeMs,
			Seconds:  seconds,
		})
	}

	// Distribute the rounded-up seconds left over by flooring each day to the
	// days with the largest millisecond remainder; ties favor the earlier day.
	leftover := preview.TotalSeconds - baseSeconds
	if leftover > 0 {
		order := make([]int, len(preview.Days))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(i, j int) bool {
			left := preview.Days[order[i]]
			right := preview.Days[order[j]]
			leftRem := left.ActiveMs % 1000
			rightRem := right.ActiveMs % 1000
			if leftRem != rightRem {
				return leftRem > rightRem
			}
			return left.WorkDate < right.WorkDate
		})
		for i := 0; i < leftover && i < len(order); i++ {
			preview.Days[order[i]].Seconds++
		}
	}
	return preview, nil
}

// PreviewTimerSession calculates a timer session split by local calendar day
// without writing anything to the database.
func (d *DB) PreviewTimerSession(taskID int64, segments []models.TimerSegment) (models.TimerSessionPreview, error) {
	var exists int
	err := d.conn.QueryRow("SELECT 1 FROM tasks WHERE id=?", taskID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return models.TimerSessionPreview{}, taskNotFound(taskID)
	}
	if err != nil {
		return models.TimerSessionPreview{}, fmt.Errorf("check task %d: %w", taskID, err)
	}
	return calculateTimerSession(segments)
}

// SaveTimerSession records the active segments of a completed timer session,
// splitting the active time into one entry per local calendar day.
func (d *DB) SaveTimerSession(taskID int64, segments []models.TimerSegment) ([]models.TimeEntry, error) {
	preview, err := calculateTimerSession(segments)
	if err != nil {
		return nil, err
	}
	if preview.TotalSeconds <= 0 {
		return []models.TimeEntry{}, nil
	}

	recordedAt := time.Now().UTC().Format(time.RFC3339)
	entries := make([]models.TimeEntry, 0, len(preview.Days))
	err = d.withTx(func(tx *sql.Tx) error {
		if _, err := adjustTaskTotalTx(tx, d.actor, taskID, preview.TotalSeconds); err != nil {
			return err
		}
		for _, day := range preview.Days {
			if day.Seconds <= 0 {
				continue
			}
			entry, err := insertTimeEntryTx(tx, taskID, day.Seconds, day.WorkDate, recordedAt, "timer")
			if err != nil {
				return err
			}
			entries = append(entries, entry)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// AddTimerSession records a completed continuous timer run, splitting it into
// one entry per local calendar day so time is attributed to the days it was
// actually worked.
func (d *DB) AddTimerSession(taskID int64, startedAt, endedAt string) ([]models.TimeEntry, error) {
	start, err := time.Parse(time.RFC3339, startedAt)
	if err != nil {
		return nil, apperr.New(apperr.CodeTimerRangeInvalid, "invalid timer start %q", startedAt)
	}
	end, err := time.Parse(time.RFC3339, endedAt)
	if err != nil {
		return nil, apperr.New(apperr.CodeTimerRangeInvalid, "invalid timer end %q", endedAt)
	}
	if end.Before(start) {
		return nil, apperr.New(apperr.CodeTimerRangeInvalid, "timer end cannot be before start")
	}
	return d.SaveTimerSession(taskID, []models.TimerSegment{{
		StartedAtMs: start.UnixMilli(),
		EndedAtMs:   end.UnixMilli(),
	}})
}

// GetTaskTimeEntries returns all time entries for a task, grouped newest first.
func (d *DB) GetTaskTimeEntries(taskID int64) ([]models.TimeEntry, error) {
	rows, err := d.conn.Query(
		`SELECT id, task_id, seconds, work_date, recorded_at, source
		 FROM task_time_entries
		 WHERE task_id = ?
		 ORDER BY work_date DESC, recorded_at DESC, id DESC`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("query time entries: %w", err)
	}
	defer rows.Close()

	entries := make([]models.TimeEntry, 0)
	for rows.Next() {
		var e models.TimeEntry
		if err := rows.Scan(&e.ID, &e.TaskID, &e.Seconds, &e.WorkDate, &e.RecordedAt, &e.Source); err != nil {
			return nil, fmt.Errorf("scan time entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// GetTimeEntry returns a single time entry by ID.
func (d *DB) GetTimeEntry(id int64) (models.TimeEntry, error) {
	var e models.TimeEntry
	err := d.conn.QueryRow(
		"SELECT id, task_id, seconds, work_date, recorded_at, source FROM task_time_entries WHERE id=?", id,
	).Scan(&e.ID, &e.TaskID, &e.Seconds, &e.WorkDate, &e.RecordedAt, &e.Source)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.TimeEntry{}, apperr.New(apperr.CodeNotFound, "time entry %d not found", id)
		}
		return models.TimeEntry{}, fmt.Errorf("get time entry %d: %w", id, err)
	}
	return e, nil
}

// UpdateTaskTime edits an existing entry's seconds and work date, adjusting the
// task total and logging an explicit time-entry audit record in the same transaction.
func (d *DB) UpdateTaskTime(id int64, seconds int, workDate string) error {
	if seconds <= 0 {
		return apperr.New(apperr.CodeTimeSecondsInvalid, "time must be greater than zero")
	}
	workDate, err := normalizeWorkDate(workDate)
	if err != nil {
		return err
	}
	return d.withTx(func(tx *sql.Tx) error {
		var taskID int64
		var oldSeconds int
		var oldWorkDate, source string
		err := tx.QueryRow(
			"SELECT task_id, seconds, work_date, source FROM task_time_entries WHERE id=?", id,
		).Scan(&taskID, &oldSeconds, &oldWorkDate, &source)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.New(apperr.CodeNotFound, "time entry %d not found", id)
			}
			return fmt.Errorf("get time entry %d: %w", id, err)
		}
		if oldSeconds == seconds && oldWorkDate == workDate {
			return nil
		}
		if _, err := tx.Exec(
			"UPDATE task_time_entries SET seconds=?, work_date=? WHERE id=?",
			seconds, workDate, id,
		); err != nil {
			return fmt.Errorf("update time entry %d: %w", id, err)
		}
		if _, err := adjustTaskTotalTxSilent(tx, d.actor, taskID, seconds-oldSeconds); err != nil {
			return err
		}
		return logChange(tx, d.actor, taskID, "time_update", "time_entry",
			timeEntryAuditValue(oldSeconds, oldWorkDate, source),
			timeEntryAuditValue(seconds, workDate, source))
	})
}

// DeleteTaskTime removes an entry, subtracts its seconds from the task total and
// logs an explicit time-entry deletion audit record.
func (d *DB) DeleteTaskTime(id int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		var taskID int64
		var seconds int
		var workDate, source string
		err := tx.QueryRow(
			"SELECT task_id, seconds, work_date, source FROM task_time_entries WHERE id=?", id,
		).Scan(&taskID, &seconds, &workDate, &source)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.New(apperr.CodeNotFound, "time entry %d not found", id)
			}
			return fmt.Errorf("get time entry %d: %w", id, err)
		}
		if _, err := tx.Exec("DELETE FROM task_time_entries WHERE id=?", id); err != nil {
			return fmt.Errorf("delete time entry %d: %w", id, err)
		}
		if _, err := adjustTaskTotalTxSilent(tx, d.actor, taskID, -seconds); err != nil {
			return err
		}
		return logChange(tx, d.actor, taskID, "time_delete", "time_entry",
			timeEntryAuditValue(seconds, workDate, source), "")
	})
}
