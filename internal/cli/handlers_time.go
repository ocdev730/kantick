package cli

import (
	"fmt"
	"text/tabwriter"

	"task-todo/internal/parser"
)

func init() {
	register("time add", handleTimeAdd)
	register("time list", handleTimeList)
	register("time edit", handleTimeEdit)
	register("time rm", handleTimeRm)
}

func parseDurationArg(s string) (int, error) {
	seconds, err := parser.ParseDuration(s)
	if err != nil {
		return 0, mapServiceErr(err)
	}
	return seconds, nil
}

func handleTimeAdd(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick time add ID DURATION [--date YYYY-MM-DD] [--source manual|timer]")
	}
	taskID, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	seconds, err := parseDurationArg(p.pos[1])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	task, gerr := svc.GetTask(taskID)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	date := p.str("date")
	source := p.str("source")
	if e.dryRun {
		newTotal := task.TotalSeconds + seconds
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would log +%s on #%d (total would become %s)\n", formatDuration(seconds), taskID, formatDuration(newTotal))
		}
		return map[string]any{"dry_run": true, "task_id": taskID, "seconds": seconds, "date": date, "source": source, "total_seconds": newTotal}, nil
	}
	entry, aerr := svc.AddTaskTime(taskID, seconds, date, source)
	if aerr != nil {
		return nil, mapServiceErr(aerr)
	}
	updated, gerr := svc.GetTask(taskID)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d time logged: +%s (total %s)\n", taskID, formatDuration(seconds), formatDuration(updated.TotalSeconds))
	}
	return map[string]any{"entry": entry, "total_seconds": updated.TotalSeconds}, nil
}

func handleTimeList(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick time list ID")
	}
	taskID, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	task, gerr := svc.GetTask(taskID)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	entries, eerr := svc.GetTaskTimeEntries(taskID)
	if eerr != nil {
		return nil, mapServiceErr(eerr)
	}
	if e.jsonOut {
		return map[string]any{"task_id": taskID, "total_seconds": task.TotalSeconds, "entries": entries}, nil
	}
	if len(entries) == 0 {
		fmt.Fprintf(e.out, "TOTAL %s (no entries)\n", formatDuration(task.TotalSeconds))
		return nil, nil
	}
	tw := tabwriter.NewWriter(e.out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tDATE\tDURATION\tSOURCE")
	for _, en := range entries {
		fmt.Fprintf(tw, "#%d\t%s\t%s\t%s\n", en.ID, en.WorkDate, formatDuration(en.Seconds), en.Source)
	}
	_ = tw.Flush()
	fmt.Fprintf(e.out, "TOTAL %s\n", formatDuration(task.TotalSeconds))
	return nil, nil
}

func handleTimeEdit(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick time edit ENTRY_ID DURATION [--date YYYY-MM-DD]")
	}
	entryID, err := parseEntryID(p.pos[0])
	if err != nil {
		return nil, err
	}
	seconds, err := parseDurationArg(p.pos[1])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	existing, gerr := svc.GetTimeEntry(entryID)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	workDate := existing.WorkDate
	if p.has("date") {
		workDate = p.str("date")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would update entry #%d to %s (%s)\n", entryID, formatDuration(seconds), workDate)
		}
		return map[string]any{"dry_run": true, "entry_id": entryID, "seconds": seconds, "work_date": workDate}, nil
	}
	if uerr := svc.UpdateTaskTime(entryID, seconds, workDate); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	updated, gerr := svc.GetTimeEntry(entryID)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Entry #%d updated: %s (%s)\n", updated.ID, formatDuration(updated.Seconds), updated.WorkDate)
	}
	return map[string]any{"entry": updated}, nil
}

func handleTimeRm(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick time rm ENTRY_ID --yes")
	}
	if !flagEnabled(p, "yes") {
		return nil, newErr("CONFIRMATION_REQUIRED", 1, "deleting a time entry requires confirmation").
			withHint("repeat the command with --yes")
	}
	entryID, err := parseEntryID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if _, gerr := svc.GetTimeEntry(entryID); gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would delete time entry #%d\n", entryID)
		}
		return map[string]any{"dry_run": true, "deleted_id": entryID}, nil
	}
	if derr := svc.DeleteTaskTime(entryID); derr != nil {
		return nil, mapServiceErr(derr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Time entry #%d deleted\n", entryID)
	}
	return map[string]any{"deleted_id": entryID}, nil
}
