package db

import (
	"database/sql"
	"errors"
	"fmt"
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
func adjustTaskTotalTx(tx *sql.Tx, taskID int64, delta int) (int, error) {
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
	if newTotal != oldTotal {
		if err := logChange(tx, taskID, "update", "total_seconds",
			strconv.Itoa(oldTotal), strconv.Itoa(newTotal)); err != nil {
			return 0, err
		}
	}
	return newTotal, nil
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
		if _, err := adjustTaskTotalTx(tx, taskID, seconds); err != nil {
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

// AddTimerSession records a completed timer run, splitting it into one entry per
// local calendar day so time is attributed to the days it was actually worked.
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

	totalSeconds := int(end.Sub(start).Seconds())
	if totalSeconds <= 0 {
		return []models.TimeEntry{}, nil
	}

	type segment struct {
		workDate string
		seconds  int
	}
	startLocal := start.In(time.Local)
	endLocal := end.In(time.Local)
	cursor := startLocal
	remaining := totalSeconds
	var segments []segment
	for remaining > 0 {
		dayEnd := time.Date(cursor.Year(), cursor.Month(), cursor.Day()+1, 0, 0, 0, 0, time.Local)
		segSeconds := remaining
		if dayEnd.Before(endLocal) {
			segSeconds = int(dayEnd.Sub(cursor).Seconds())
			if segSeconds <= 0 {
				segSeconds = 1
			}
			if segSeconds > remaining {
				segSeconds = remaining
			}
		}
		segments = append(segments, segment{workDate: cursor.Format(dateLayout), seconds: segSeconds})
		remaining -= segSeconds
		cursor = dayEnd
	}

	recordedAt := end.UTC().Format(time.RFC3339)
	entries := make([]models.TimeEntry, 0, len(segments))
	err = d.withTx(func(tx *sql.Tx) error {
		if _, err := adjustTaskTotalTx(tx, taskID, totalSeconds); err != nil {
			return err
		}
		for _, seg := range segments {
			entry, err := insertTimeEntryTx(tx, taskID, seg.seconds, seg.workDate, recordedAt, "timer")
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

// UpdateTaskTime edits an existing entry's seconds and work date, adjusting the
// task total in the same transaction.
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
		err := tx.QueryRow(
			"SELECT task_id, seconds FROM task_time_entries WHERE id=?", id,
		).Scan(&taskID, &oldSeconds)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.New(apperr.CodeNotFound, "time entry %d not found", id)
			}
			return fmt.Errorf("get time entry %d: %w", id, err)
		}
		if _, err := tx.Exec(
			"UPDATE task_time_entries SET seconds=?, work_date=? WHERE id=?",
			seconds, workDate, id,
		); err != nil {
			return fmt.Errorf("update time entry %d: %w", id, err)
		}
		_, err = adjustTaskTotalTx(tx, taskID, seconds-oldSeconds)
		return err
	})
}

// DeleteTaskTime removes an entry and subtracts its seconds from the task total.
func (d *DB) DeleteTaskTime(id int64) error {
	return d.withTx(func(tx *sql.Tx) error {
		var taskID int64
		var seconds int
		err := tx.QueryRow(
			"SELECT task_id, seconds FROM task_time_entries WHERE id=?", id,
		).Scan(&taskID, &seconds)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperr.New(apperr.CodeNotFound, "time entry %d not found", id)
			}
			return fmt.Errorf("get time entry %d: %w", id, err)
		}
		if _, err := tx.Exec("DELETE FROM task_time_entries WHERE id=?", id); err != nil {
			return fmt.Errorf("delete time entry %d: %w", id, err)
		}
		_, err = adjustTaskTotalTx(tx, taskID, -seconds)
		return err
	})
}
