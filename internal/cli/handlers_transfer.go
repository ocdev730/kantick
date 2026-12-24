package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"task-todo/internal/apperr"
	"task-todo/internal/models"
	"task-todo/internal/service"
	"task-todo/internal/transfer"
)

func init() {
	register("export", handleExport)
	register("import", handleImport)
}

func collectActiveIDs(svc *service.Service, filter models.TaskFilter) ([]int64, error) {
	ids := make([]int64, 0)
	collect := func(scoped func(models.TaskFilter) (models.TaskListResult, error)) error {
		for page := 1; ; page++ {
			f := filter
			f.Page = page
			f.PageSize = 200
			res, err := scoped(f)
			if err != nil {
				return err
			}
			for _, t := range res.Tasks {
				ids = append(ids, t.ID)
			}
			if len(res.Tasks) == 0 || page*200 >= res.Total {
				return nil
			}
		}
	}
	if err := collect(svc.GetBoardTasks); err != nil {
		return nil, err
	}
	if err := collect(svc.GetBacklogTasks); err != nil {
		return nil, err
	}
	return ids, nil
}

func handleExport(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick export does not accept positional arguments")
	}
	output := p.str("output")
	if output == "" {
		return nil, newErr("INVALID_ARGUMENT", 1, "missing --output FILE").
			withHint("example: kantick export --tasks 1,2 --output tasks.zip")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}

	var ids []int64
	if p.has("tasks") {
		if p.has("search") || p.has("from") || p.has("to") || flagEnabled(p, "all") {
			return nil, newErr("CONFLICTING_FLAGS", 1, "--tasks cannot be combined with --search, --from/--to or --all")
		}
		parsedIDs, perr := transfer.ParseIDList(p.str("tasks"))
		if perr != nil {
			return nil, newErr("INVALID_ID", 1, "%v", perr)
		}
		for _, id := range parsedIDs {
			task, gerr := svc.GetTask(id)
			if gerr != nil {
				return nil, mapServiceErr(gerr)
			}
			if task.Archived {
				return nil, newErr("ARCHIVED_TASK", 1, "task %d is archived; only active tasks can be exported", id).
					withHint("unarchive the task first")
			}
		}
		ids = parsedIDs
	} else {
		hasFilter := p.has("search") || p.has("from") || p.has("to")
		if !hasFilter && !flagEnabled(p, "all") {
			return nil, newErr("SELECTION_REQUIRED", 1, "no tasks selected for export").
				withHint("use --tasks IDS, a filter (--search/--from/--to) or --all")
		}
		filter := models.TaskFilter{
			DateFrom: p.str("from"),
			DateTo:   p.str("to"),
			Search:   p.str("search"),
		}
		collected, cerr := collectActiveIDs(svc, filter)
		if cerr != nil {
			return nil, mapServiceErr(cerr)
		}
		ids = collected
		if len(ids) == 0 {
			return nil, newErr("NO_TASKS_SELECTED", 1, "no active tasks match the selection")
		}
	}

	data, result, xerr := transfer.Export(svc, ids)
	if xerr != nil {
		var ae *apperr.Error
		if errors.As(xerr, &ae) {
			return nil, mapServiceErr(xerr)
		}
		return nil, newErr("EXPORT_FAILED", 1, "%v", xerr)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would export %d tasks and %d attachments to %s\n",
				result.Tasks, result.Attachments, output)
		}
		return map[string]any{
			"dry_run": true, "output": output, "tasks": result.Tasks,
			"attachments": result.Attachments, "missing_attachments": result.MissingAttachments,
		}, nil
	}
	if werr := os.WriteFile(output, data, 0o644); werr != nil {
		return nil, newErr("EXPORT_FAILED", 1, "could not write %s: %v", output, werr)
	}
	if !e.jsonOut {
		msg := fmt.Sprintf("Exported %d tasks and %d attachments to %s", result.Tasks, result.Attachments, output)
		if len(result.MissingAttachments) > 0 {
			msg += fmt.Sprintf(" (missing attachments: %s)", strings.Join(result.MissingAttachments, ", "))
		}
		fmt.Fprintln(e.out, msg)
	}
	return map[string]any{
		"output": output, "tasks": result.Tasks,
		"attachments": result.Attachments, "missing_attachments": result.MissingAttachments,
	}, nil
}

func handleImport(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick import does not accept positional arguments")
	}
	file := p.str("file")
	if file == "" {
		return nil, newErr("INPUT_REQUIRED", 1, "missing --file FILE").
			withHint("example: kantick import --file tasks.zip")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	data, rerr := os.ReadFile(file)
	if rerr != nil {
		return nil, newErr("INPUT_REQUIRED", 1, "could not read %s: %v", file, rerr)
	}
	summary, ierr := transfer.Import(svc, data, transfer.ImportOptions{DryRun: e.dryRun})
	if ierr != nil {
		var ae *apperr.Error
		if errors.As(ierr, &ae) {
			return nil, mapServiceErr(ierr)
		}
		return nil, newErr("IMPORT_FAILED", 1, "%v", ierr)
	}
	if !e.jsonOut {
		prefix := "Imported"
		if e.dryRun {
			prefix = "DRY-RUN: would import"
		}
		msg := fmt.Sprintf("%s %d tasks (attachments copied: %d, reused: %d)",
			prefix, summary.TasksCreated, summary.AttachmentsCopied, summary.AttachmentsSkipped)
		if len(summary.MissingAttachments) > 0 {
			msg += fmt.Sprintf(" (missing attachments: %s)", strings.Join(summary.MissingAttachments, ", "))
		}
		fmt.Fprintln(e.out, msg)
	}
	return summary, nil
}
