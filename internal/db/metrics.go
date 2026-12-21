package db

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
)

type statsCategory struct {
	Name  string
	Color string
	Min   float64
}

// GetTaskStats returns aggregated metrics for the time entries whose work date
// falls inside [dateFrom, dateTo]. Daily averages and excess warnings use the
// days that actually have registered time.
func (d *DB) GetTaskStats(dateFrom, dateTo string, includeBacklog bool) (models.MetricsResponse, error) {
	resp := models.MetricsResponse{
		DailyBreakdown: make([]models.DayHour, 0),
		CategoryDist:   make([]models.CategoryDist, 0),
		Top5:           make([]models.TopTask, 0),
		ExcessTasks:    make([]models.ExcessTask, 0),
		ExcessDays:     make([]models.ExcessDay, 0),
	}

	from, err := parseDate(dateFrom)
	if err != nil {
		return resp, fmt.Errorf("from date: %w", err)
	}
	to, err := parseDate(dateTo)
	if err != nil {
		return resp, fmt.Errorf("to date: %w", err)
	}
	if to.Before(from) {
		return resp, apperr.New(apperr.CodeDateRangeInvalid, "to date cannot be before from date")
	}
	// The daily breakdown materializes every day of the range, so cap it to
	// avoid building thousands of entries for a typo (10 years is plenty).
	if int(to.Sub(from)/(24*time.Hour))+1 > 3660 {
		return resp, apperr.New(apperr.CodeDateRangeInvalid, "date range cannot exceed 3660 days")
	}

	where := "t.archived = 0 AND te.work_date >= ? AND te.work_date <= ?"
	if !includeBacklog {
		where += " AND t.column_id IS NOT NULL"
	}
	rows, err := d.conn.Query(
		`SELECT t.id, t.title, t.category_id, COALESCE(c.name, ''), COALESCE(c.color, ''),
		        te.seconds, te.work_date
		 FROM task_time_entries te
		 JOIN tasks t ON t.id = te.task_id
		 LEFT JOIN categories c ON t.category_id = c.id
		 WHERE `+where+` ORDER BY te.work_date ASC, te.id ASC`,
		from.Format(dateLayout), to.Format(dateLayout),
	)
	if err != nil {
		return resp, fmt.Errorf("query stats entries: %w", err)
	}
	defer rows.Close()

	tasks := make(map[int64]*statsTask)
	taskDays := make(map[int64]map[string]struct{})
	dailySeconds := make(map[string]float64)
	categories := make(map[int64]*statsCategory)
	totalSeconds := 0.0

	for rows.Next() {
		var taskID, categoryID int64
		var title, categoryName, categoryColor, workDate string
		var seconds int
		if err := rows.Scan(&taskID, &title, &categoryID, &categoryName, &categoryColor,
			&seconds, &workDate); err != nil {
			return resp, fmt.Errorf("scan stats entry: %w", err)
		}
		secs := float64(seconds)
		totalSeconds += secs
		dailySeconds[workDate] += secs

		task, ok := tasks[taskID]
		if !ok {
			task = &statsTask{
				ID: taskID, Title: title, CategoryID: categoryID,
				CategoryName: categoryName, CategoryColor: categoryColor,
				StartDate: workDate, EndDate: workDate,
			}
			tasks[taskID] = task
		}
		if workDate < task.StartDate {
			task.StartDate = workDate
		}
		if workDate > task.EndDate {
			task.EndDate = workDate
		}
		task.RangeSeconds += secs
		if taskDays[taskID] == nil {
			taskDays[taskID] = make(map[string]struct{})
		}
		taskDays[taskID][workDate] = struct{}{}

		agg, ok := categories[categoryID]
		if !ok {
			agg = &statsCategory{Name: categoryName, Color: categoryColor}
			categories[categoryID] = agg
		}
		agg.Min += secs
	}
	if err := rows.Err(); err != nil {
		return resp, err
	}
	resp.Total = totalSeconds / 3600.0

	// Include every local calendar day in the selected range, even days with
	// no registered time, so the chart reflects the whole filter period.
	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		day := cursor.Format(dateLayout)
		resp.DailyBreakdown = append(resp.DailyBreakdown,
			models.DayHour{Date: day, Hours: dailySeconds[day] / 3600.0})
	}

	dayKeys := make([]string, 0, len(dailySeconds))
	for day := range dailySeconds {
		dayKeys = append(dayKeys, day)
	}
	slices.Sort(dayKeys)

	for _, agg := range categories {
		resp.CategoryDist = append(resp.CategoryDist,
			models.CategoryDist{Name: agg.Name, Color: agg.Color, Hours: agg.Min / 3600.0})
	}
	slices.SortFunc(resp.CategoryDist, func(a, b models.CategoryDist) int {
		if c := cmp.Compare(b.Hours, a.Hours); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	taskList := make([]*statsTask, 0, len(tasks))
	for id, task := range tasks {
		task.OverlapDays = len(taskDays[id])
		taskList = append(taskList, task)
	}
	slices.SortFunc(taskList, func(a, b *statsTask) int {
		if c := cmp.Compare(b.RangeSeconds, a.RangeSeconds); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	for i, task := range taskList {
		if i >= 5 {
			break
		}
		resp.Top5 = append(resp.Top5, models.TopTask{
			ID: task.ID, Title: task.Title, Hours: task.RangeSeconds / 3600.0,
		})
	}

	// Excess tasks: average per worked day above hours_per_day.
	hpd := 8.0
	if hpdStr, err := d.GetSetting("hours_per_day", "8"); err == nil {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(hpdStr), 64); err == nil {
			hpd = parsed
		}
	}
	for _, task := range taskList {
		if task.OverlapDays <= 0 {
			continue
		}
		totalH := task.RangeSeconds / 3600.0
		avg := totalH / float64(task.OverlapDays)
		if avg > hpd {
			excess := totalH - hpd*float64(task.OverlapDays)
			if excess < 0 {
				excess = 0
			}
			resp.ExcessTasks = append(resp.ExcessTasks, models.ExcessTask{
				ID:        task.ID,
				Title:     task.Title,
				StartDate: task.StartDate,
				EndDate:   task.EndDate,
				Total:     totalH,
				DailyAvg:  avg,
				Excess:    excess,
			})
		}
	}
	slices.SortFunc(resp.ExcessTasks, func(a, b models.ExcessTask) int {
		if c := cmp.Compare(b.Excess, a.Excess); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	maxSeconds := hpd * 3600.0
	for _, day := range dayKeys {
		secs := dailySeconds[day]
		if secs > maxSeconds {
			resp.ExcessDays = append(resp.ExcessDays, models.ExcessDay{
				Date:   day,
				Total:  secs / 3600.0,
				Excess: (secs - maxSeconds) / 3600.0,
			})
		}
	}

	return resp, nil
}

// statsTask is an internal accumulator used to compute metrics from time entries.
type statsTask struct {
	ID            int64
	Title         string
	StartDate     string
	EndDate       string
	CategoryID    int64
	CategoryName  string
	CategoryColor string
	RangeSeconds  float64
	OverlapDays   int
}
