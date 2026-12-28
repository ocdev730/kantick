package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"task-todo/internal/models"
	"task-todo/internal/richtext"
)

func init() {
	register("task list", handleTaskList)
	register("task show", handleTaskShow)
	register("task add", handleTaskAdd)
	register("task edit", handleTaskEdit)
	register("task move", handleTaskMove)
	register("task next", handleTaskNext)
	register("task claim", handleTaskClaim)
	register("task release", handleTaskRelease)
	register("task assign", handleTaskAssign)
	register("task unassign", handleTaskUnassign)
	register("task archive", handleTaskArchive)
	register("task unarchive", handleTaskUnarchive)
	register("task duplicate", handleTaskDuplicate)
	register("task rm", handleTaskRm)
	register("task log", handleTaskLog)
}

func handleTaskList(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick task list does not accept positional arguments")
	}
	scope := p.str("scope")
	if scope == "" {
		scope = "board"
	}

	// Pagination flags.
	page := 1
	if v, ok, err := p.intVal("page"); err != nil {
		return nil, err
	} else if ok {
		page = v
	}
	pageSize := 50
	if v, ok, err := p.intVal("page-size"); err != nil {
		return nil, err
	} else if ok {
		pageSize = v
	}
	if p.has("limit") {
		if p.has("page") {
			return nil, newErr("CONFLICTING_FLAGS", 1, "--limit and --page cannot be used together").
				withHint("use --limit N for page 1 or --page N --page-size M")
		}
		v, _, err := p.intVal("limit")
		if err != nil {
			return nil, err
		}
		pageSize = v
		page = 1
	}
	if page < 1 {
		return nil, usageErr("--page must be >= 1")
	}
	if pageSize < 1 {
		return nil, usageErr("page size must be >= 1")
	}
	if pageSize > 200 {
		return nil, newErr("LIMIT_TOO_LARGE", 1, "page size %d exceeds the maximum of 200", pageSize).
			withHint("use pagination (--page/--page-size) or --all")
	}
	all := flagEnabled(p, "all")
	if all {
		if !e.jsonOut && !e.ndjson && !flagEnabled(p, "yes") {
			return nil, newErr("ALL_REQUIRES_MACHINE_OUTPUT", 1, "--all would dump every task as text").
				withHint("combine it with --json or --ndjson, or add --yes to confirm")
		}
	}

	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}

	filter := models.TaskFilter{
		DateFrom: p.str("from"),
		DateTo:   p.str("to"),
		Search:   p.str("search"),
		SortBy:   p.str("sort"),
		Page:     page,
		PageSize: pageSize,
	}
	if filter.SortBy == "" {
		filter.SortBy = "position"
	}
	if flagEnabled(p, "unassigned") && p.has("assignee") {
		return nil, newErr("CONFLICTING_FLAGS", 1, "--unassigned and --assignee cannot be used together")
	}
	if flagEnabled(p, "unassigned") {
		filter.Unassigned = true
	} else if p.has("assignee") {
		ref := strings.TrimSpace(p.str("assignee"))
		switch strings.ToLower(ref) {
		case "":
			return nil, usageErr("--assignee requires a name or 'none'")
		case "none", "unassigned":
			filter.Unassigned = true
		default:
			filter.Assignee = ref
		}
	}
	for _, ref := range p.strs("column") {
		col, rerr := e.resolveColumn(svc, cols, ref)
		if rerr != nil {
			return nil, rerr
		}
		filter.Columns = append(filter.Columns, col.ID)
	}
	if catRefs := p.strs("category"); len(catRefs) > 0 {
		cats, cerr := e.listCategories(svc)
		if cerr != nil {
			return nil, cerr
		}
		for _, ref := range catRefs {
			cat, rerr := e.resolveCategory(svc, cats, ref)
			if rerr != nil {
				return nil, rerr
			}
			filter.CategoryIDs = append(filter.CategoryIDs, cat.ID)
		}
	}

	fetch := func(f models.TaskFilter) (models.TaskListResult, error) {
		var (
			res models.TaskListResult
			err error
		)
		switch scope {
		case "board":
			res, err = svc.GetBoardTasks(f)
		case "backlog":
			res, err = svc.GetBacklogTasks(f)
		case "archived":
			res, err = svc.GetArchivedTasks(f)
		case "all":
			res, err = svc.GetAllTasks(f)
		default:
			return models.TaskListResult{}, usageErr("invalid scope %q", scope).
				withHint("allowed values: board, backlog, archived, all")
		}
		if err != nil {
			return models.TaskListResult{}, mapServiceErr(err)
		}
		return res, nil
	}

	colNames := columnNameMap(cols)

	if e.ndjson {
		if all {
			allTasks := make([]models.BoardTask, 0)
			for pg := 1; ; pg++ {
				f := filter
				f.Page = pg
				f.PageSize = 200
				res, ferr := fetch(f)
				if ferr != nil {
					return nil, ferr
				}
				allTasks = append(allTasks, res.Tasks...)
				if len(res.Tasks) == 0 || pg*200 >= res.Total {
					break
				}
			}
			for _, t := range allTasks {
				if werr := writeJSON(e.out, t); werr != nil {
					return nil, werr
				}
			}
			return nil, nil
		}
		res, ferr := fetch(filter)
		if ferr != nil {
			return nil, ferr
		}
		for _, t := range res.Tasks {
			if werr := writeJSON(e.out, t); werr != nil {
				return nil, werr
			}
		}
		return nil, nil
	}

	if all {
		allTasks := make([]models.BoardTask, 0)
		total := 0
		for pg := 1; ; pg++ {
			f := filter
			f.Page = pg
			f.PageSize = 200
			res, ferr := fetch(f)
			if ferr != nil {
				return nil, ferr
			}
			total = res.Total
			allTasks = append(allTasks, res.Tasks...)
			if len(res.Tasks) == 0 || pg*200 >= res.Total {
				break
			}
		}
		if !e.jsonOut {
			printTasksTable(e.out, allTasks, colNames)
		}
		tasks := allTasks
		if tasks == nil {
			tasks = []models.BoardTask{}
		}
		return map[string]any{"tasks": tasks, "total": total}, nil
	}

	res, ferr := fetch(filter)
	if ferr != nil {
		return nil, ferr
	}
	if e.jsonOut {
		return pageEnvelope(res, page, pageSize), nil
	}
	if res.Total == 0 {
		fmt.Fprintln(e.out, "0 tasks")
		return nil, nil
	}
	start := (page-1)*pageSize + 1
	end := start + len(res.Tasks) - 1
	totalPages := (res.Total + pageSize - 1) / pageSize
	fmt.Fprintf(e.out, "Showing %d–%d of %d tasks · page %d/%d · use --page N or --limit N\n\n",
		start, end, res.Total, page, totalPages)
	printTasksTable(e.out, res.Tasks, colNames)
	return nil, nil
}

// taskDetailFor builds the enriched task payload.
func (e *env) taskDetailFor(svc interface {
	GetColumns() ([]models.Column, error)
	GetCategories() ([]models.Category, error)
}, task models.Task) (taskDetail, error) {
	cols, err := svc.GetColumns()
	if err != nil {
		return taskDetail{}, mapServiceErr(err)
	}
	cats, err := svc.GetCategories()
	if err != nil {
		return taskDetail{}, mapServiceErr(err)
	}
	colName := columnDisplay(cols, task.ColumnID)
	catName := ""
	for _, c := range cats {
		if c.ID == task.CategoryID {
			catName = c.Name
		}
	}
	return taskDetail{Task: task, ColumnName: colName, CategoryName: catName}, nil
}

func handleTaskShow(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task show ID")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	task, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	detail, derr := e.taskDetailFor(svc, task)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		assignee := task.Assignee
		if assignee == "" {
			assignee = "-"
		}
		fmt.Fprintf(e.out, "ID: %d\nTitle: %s\nColumn: %s\nCategory: %s\nAssignee: %s\nDates: %s → %s\nTime: %s\nPosition: %d\nBacklog: %v · Archived: %v\n",
			task.ID, task.Title, detail.ColumnName, detail.CategoryName, assignee, task.StartDate, task.EndDate,
			formatDuration(task.TotalSeconds), task.Position, task.InBacklog, task.Archived)
		desc := richtext.HTMLToText(task.Description)
		if desc != "" {
			fmt.Fprintf(e.out, "Description: %s\n", truncateRunes(desc, 300))
		}
	}
	return detail, nil
}

func (e *env) descriptionHTMLFrom(src string, useMarkdown bool, baseDir string) (string, error) {
	if useMarkdown {
		html, err := richtext.RenderMarkdown(src, richtext.Options{ImageResolver: e.imageResolver(baseDir)})
		if err != nil {
			if ce := asCLIError(err); ce != nil {
				return "", ce
			}
			return "", newErr("INVALID_MARKDOWN", 1, "%v", err)
		}
		return html, nil
	}
	return richtext.RenderText(src), nil
}

func handleTaskAdd(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task add TITLE [flags]")
	}
	title := strings.TrimSpace(p.pos[0])
	if title == "" {
		return nil, newErr("TASK_TITLE_REQUIRED", 1, "task title is required")
	}
	if p.has("column") && flagEnabled(p, "backlog") {
		return nil, newErr("CONFLICTING_FLAGS", 1, "--column and --backlog cannot be used together")
	}
	if p.has("desc") && p.has("desc-file") {
		return nil, newErr("CONFLICTING_FLAGS", 1, "--desc and --desc-file cannot be used together")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	task := models.Task{
		Title:     title,
		CategoryID: 1,
		StartDate: todayLocal(),
		EndDate:   todayLocal(),
	}
	if p.has("start") {
		task.StartDate = p.str("start")
	}
	if p.has("end") {
		task.EndDate = p.str("end")
	}
	if flagEnabled(p, "backlog") {
		task.ColumnID = nil
	} else if p.has("column") {
		col, rerr := e.resolveColumn(svc, cols, p.str("column"))
		if rerr != nil {
			return nil, rerr
		}
		cid := col.ID
		task.ColumnID = &cid
	} else if len(cols) > 0 {
		cid := cols[0].ID
		task.ColumnID = &cid
	}
	if p.has("category") {
		cats, cerr := e.listCategories(svc)
		if cerr != nil {
			return nil, cerr
		}
		cat, rerr := e.resolveCategory(svc, cats, p.str("category"))
		if rerr != nil {
			return nil, rerr
		}
		task.CategoryID = cat.ID
	}
	if p.has("desc") {
		html, derr := e.descriptionHTMLFrom(p.str("desc"), false, "")
		if derr != nil {
			return nil, derr
		}
		task.Description = html
	}
	if p.has("desc-file") {
		fpath := p.str("desc-file")
		data, rerr := readFileString(fpath)
		if rerr != nil {
			return nil, rerr
		}
		useMD := hasMarkdownExt(fpath)
		html, derr := e.descriptionHTMLFrom(data, useMD, filepathDir(fpath))
		if derr != nil {
			return nil, derr
		}
		task.Description = html
	}
	if e.dryRun {
		colName := columnDisplay(cols, task.ColumnID)
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would create task %q in %s\n", title, colName)
		}
		return map[string]any{"dry_run": true, "task": task, "column_name": colName}, nil
	}
	created, cerr := svc.CreateTask(task)
	if cerr != nil {
		return nil, mapServiceErr(cerr)
	}
	detail, derr := e.taskDetailFor(svc, created)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d %s [%s / %s]\n", created.ID, created.Title, detail.ColumnName, detail.CategoryName)
	}
	return map[string]any{"task": detail}, nil
}

func handleTaskEdit(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task edit ID [flags]")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	if p.has("column") && flagEnabled(p, "backlog") {
		return nil, newErr("CONFLICTING_FLAGS", 1, "--column and --backlog cannot be used together")
	}
	if p.has("desc") && p.has("desc-file") {
		return nil, newErr("CONFLICTING_FLAGS", 1, "--desc and --desc-file cannot be used together")
	}
	editable := []string{"title", "column", "backlog", "category", "start", "end", "desc", "desc-file"}
	anyFlag := false
	for _, f := range editable {
		if p.has(f) {
			anyFlag = true
			break
		}
	}
	if !anyFlag {
		return nil, usageErr("kantick task edit requires at least one flag (--title, --column, --backlog, --category, --start, --end, --desc, --desc-file)")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	task, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	if p.has("title") {
		task.Title = strings.TrimSpace(p.str("title"))
	}
	if p.has("column") {
		col, rerr := e.resolveColumn(svc, cols, p.str("column"))
		if rerr != nil {
			return nil, rerr
		}
		cid := col.ID
		task.ColumnID = &cid
	}
	if flagEnabled(p, "backlog") {
		task.ColumnID = nil
	}
	if p.has("category") {
		cats, cerr := e.listCategories(svc)
		if cerr != nil {
			return nil, cerr
		}
		cat, rerr := e.resolveCategory(svc, cats, p.str("category"))
		if rerr != nil {
			return nil, rerr
		}
		task.CategoryID = cat.ID
	}
	if p.has("start") {
		task.StartDate = p.str("start")
	}
	if p.has("end") {
		task.EndDate = p.str("end")
	}
	if p.has("desc") {
		html, derr := e.descriptionHTMLFrom(p.str("desc"), false, "")
		if derr != nil {
			return nil, derr
		}
		task.Description = html
	}
	if p.has("desc-file") {
		fpath := p.str("desc-file")
		data, rerr := readFileString(fpath)
		if rerr != nil {
			return nil, rerr
		}
		html, derr := e.descriptionHTMLFrom(data, hasMarkdownExt(fpath), filepathDir(fpath))
		if derr != nil {
			return nil, derr
		}
		task.Description = html
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would update task #%d\n", id)
		}
		return map[string]any{"dry_run": true, "task": task}, nil
	}
	if uerr := svc.UpdateTask(id, task); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	updated, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	detail, derr := e.taskDetailFor(svc, updated)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d updated: %s [%s / %s]\n", updated.ID, updated.Title, detail.ColumnName, detail.CategoryName)
	}
	return map[string]any{"task": detail}, nil
}

type movedTo struct {
	ColumnID   *int64 `json:"column_id"`
	ColumnName string `json:"column_name"`
	Position   int    `json:"position"`
}

func handleTaskMove(e *env, p *parsed) (any, error) {
	if len(p.pos) < 1 || len(p.pos) > 2 {
		return nil, usageErr("usage: kantick task move ID [DESTINATION] [--column C | --left | --right | --backlog] [--pos N]")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	destRef := ""
	if len(p.pos) == 2 {
		if p.has("column") {
			return nil, newErr("CONFLICTING_FLAGS", 1, "positional destination and --column cannot be used together")
		}
		destRef = p.pos[1]
	} else if p.has("column") {
		destRef = p.str("column")
	}
	modes := 0
	if destRef != "" {
		modes++
	}
	if flagEnabled(p, "left") {
		modes++
	}
	if flagEnabled(p, "right") {
		modes++
	}
	if flagEnabled(p, "backlog") {
		modes++
	}
	if modes == 0 {
		colsHint, _ := e.tryColumns()
		return nil, newErr("DESTINATION_REQUIRED", 1, "task destination is required").
			withHint("specify --column C, --left, --right or --backlog").
			withChoices(colsHint)
	}
	if modes > 1 {
		return nil, newErr("CONFLICTING_FLAGS", 1, "only one destination may be given (--column/--left/--right/--backlog)")
	}

	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	task, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}

	var targetID *int64
	position := 1 << 30 // append at end; MoveTask clamps to the column length
	if p.has("pos") {
		v, _, perr := p.intVal("pos")
		if perr != nil {
			return nil, perr
		}
		if v < 0 {
			return nil, usageErr("--pos cannot be negative")
		}
		position = v
	}

	switch {
	case flagEnabled(p, "backlog"):
		targetID = nil
		position = 0
	case flagEnabled(p, "left") || flagEnabled(p, "right"):
		if task.ColumnID == nil {
			return nil, newErr("EDGE_COLUMN", 1, "the task is in the backlog; specify a target column").
				withHint("use --column C or kantick board --json").withChoices(columnChoices(cols))
		}
		idx := -1
		for i := range cols {
			if cols[i].ID == *task.ColumnID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, newErr("COLUMN_NOT_FOUND", 2, "the task's current column no longer exists").
				withChoices(columnChoices(cols))
		}
		next := idx + 1
		if flagEnabled(p, "left") {
			next = idx - 1
		}
		if next < 0 {
			return nil, newErr("EDGE_COLUMN", 1, "already in the first column: %s (#%d)", cols[idx].Name, cols[idx].ID).
				withChoices(columnChoices(cols))
		}
		if next >= len(cols) {
			return nil, newErr("EDGE_COLUMN", 1, "already in the last column: %s (#%d)", cols[idx].Name, cols[idx].ID).
				withChoices(columnChoices(cols))
		}
		cid := cols[next].ID
		targetID = &cid
	default:
		col, rerr := e.resolveColumn(svc, cols, destRef)
		if rerr != nil {
			return nil, rerr
		}
		cid := col.ID
		targetID = &cid
	}

	if e.dryRun {
		targetName := "Backlog"
		var targetCID *int64
		posOut := position
		if targetID != nil {
			targetCID = targetID
			targetName = columnDisplay(cols, targetID)
			if !p.has("pos") {
				// Preview the clamped append position instead of the sentinel.
				count := 0
				if res, rerr := svc.GetBoardTasks(models.TaskFilter{Columns: []int64{*targetID}, Page: 1, PageSize: 1}); rerr == nil {
					count = res.Total
				}
				if task.ColumnID != nil && *task.ColumnID == *targetID && count > 0 {
					count--
				}
				posOut = count
			}
		} else {
			posOut = 0
		}
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would move #%d to %s (pos %d)\n", id, targetName, posOut)
		}
		return map[string]any{
			"dry_run": true, "task_id": id,
			"moved_to": movedTo{ColumnID: targetCID, ColumnName: targetName, Position: posOut},
		}, nil
	}

	if merr := svc.MoveTask(id, targetID, position); merr != nil {
		return nil, mapServiceErr(merr)
	}
	updated, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	detail, derr := e.taskDetailFor(svc, updated)
	if derr != nil {
		return nil, derr
	}
	var targetCID *int64
	if updated.ColumnID != nil {
		cid := *updated.ColumnID
		targetCID = &cid
	}
	mt := movedTo{ColumnID: targetCID, ColumnName: columnDisplay(cols, updated.ColumnID), Position: updated.Position}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d moved to %s (pos %d)\n", updated.ID, mt.ColumnName, mt.Position)
	}
	return map[string]any{"task": detail, "moved_to": mt}, nil
}

// requireActorFlag returns the explicit --actor value for claim/release.
func requireActorFlag(p *parsed) (string, *cliError) {
	actor := strings.TrimSpace(p.str("actor"))
	if actor == "" {
		return "", newErr("ACTOR_REQUIRED", 1, "--actor is required for claim/release").
			withHint("pass --actor NAME (e.g. --actor \"codex-1\")")
	}
	return actor, nil
}

func handleTaskNext(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick task next does not accept positional arguments")
	}
	actor, aerr := requireActorFlag(p)
	if aerr != nil {
		return nil, aerr
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	var columnIDs []int64
	if refs := p.strs("column"); len(refs) > 0 {
		cols, cerr := e.listColumns(svc)
		if cerr != nil {
			return nil, cerr
		}
		for _, ref := range refs {
			col, rerr := e.resolveColumn(svc, cols, ref)
			if rerr != nil {
				return nil, rerr
			}
			columnIDs = append(columnIDs, col.ID)
		}
	}
	if e.dryRun {
		task, found, perr := svc.PeekNextTask(columnIDs)
		if perr != nil {
			return nil, mapServiceErr(perr)
		}
		if !found {
			if !e.jsonOut {
				fmt.Fprintln(e.out, "DRY-RUN: no free task")
			}
			return map[string]any{"dry_run": true, "actor": actor, "task": nil}, nil
		}
		detail, derr := e.taskDetailFor(svc, task)
		if derr != nil {
			return nil, derr
		}
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would claim #%d %s as %s\n", task.ID, task.Title, actor)
		}
		return map[string]any{"dry_run": true, "actor": actor, "task": detail}, nil
	}
	task, found, nerr := svc.ClaimNextTask(actor, columnIDs)
	if nerr != nil {
		return nil, mapServiceErr(nerr)
	}
	if !found {
		if !e.jsonOut {
			fmt.Fprintln(e.out, "No free tasks")
		}
		return map[string]any{"task": nil}, nil
	}
	detail, derr := e.taskDetailFor(svc, task)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d %s claimed by %s\n", task.ID, task.Title, task.Assignee)
	}
	return map[string]any{"task": detail}, nil
}

func handleTaskAssign(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick task assign ID NAME")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(p.pos[1])
	if name == "" {
		return nil, newErr("ASSIGNEE_REQUIRED", 1, "assignee name is required")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if _, gerr := svc.GetTask(id); gerr != nil {
			return nil, mapServiceErr(gerr)
		}
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would assign #%d to %s\n", id, strings.ToUpper(name))
		}
		return map[string]any{"dry_run": true, "action": "task.assign", "task_id": id, "assignee": strings.ToUpper(name)}, nil
	}
	task, aerr := svc.AssignTask(id, e.actor, name)
	if aerr != nil {
		return nil, mapServiceErr(aerr)
	}
	detail, derr := e.taskDetailFor(svc, task)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d assigned to %s\n", task.ID, task.Assignee)
	}
	return map[string]any{"task": detail}, nil
}

func handleTaskUnassign(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task unassign ID")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if _, gerr := svc.GetTask(id); gerr != nil {
			return nil, mapServiceErr(gerr)
		}
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would unassign #%d\n", id)
		}
		return map[string]any{"dry_run": true, "action": "task.unassign", "task_id": id}, nil
	}
	task, uerr := svc.UnassignTask(id, e.actor)
	if uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	detail, derr := e.taskDetailFor(svc, task)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d unassigned\n", task.ID)
	}
	return map[string]any{"task": detail}, nil
}

func handleTaskClaim(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task claim ID --actor NAME")
	}
	actor, aerr := requireActorFlag(p)
	if aerr != nil {
		return nil, aerr
	}
	return taskOwnershipChange(e, p, actor, "claim")
}

func handleTaskRelease(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task release ID --actor NAME")
	}
	actor, aerr := requireActorFlag(p)
	if aerr != nil {
		return nil, aerr
	}
	return taskOwnershipChange(e, p, actor, "release")
}

func taskOwnershipChange(e *env, p *parsed, actor, action string) (any, error) {
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if _, gerr := svc.GetTask(id); gerr != nil {
			return nil, mapServiceErr(gerr)
		}
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would %s #%d as %s\n", action, id, actor)
		}
		return map[string]any{"dry_run": true, "action": "task." + action, "task_id": id, "actor": actor}, nil
	}
	var (
		task models.Task
		err2 error
	)
	if action == "claim" {
		task, err2 = svc.ClaimTask(id, actor)
	} else if flagEnabled(p, "force") {
		task, err2 = svc.ForceReleaseTask(id, actor)
	} else {
		task, err2 = svc.ReleaseTask(id, actor)
	}
	if err2 != nil {
		return nil, mapServiceErr(err2)
	}
	detail, derr := e.taskDetailFor(svc, task)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		if action == "claim" {
			fmt.Fprintf(e.out, "#%d claimed by %s\n", task.ID, task.Assignee)
		} else {
			fmt.Fprintf(e.out, "#%d released by %s\n", task.ID, actor)
		}
	}
	return map[string]any{"task": detail}, nil
}

// tryColumns loads column choices best-effort for hints (does not fail when the
// database is unavailable).
func (e *env) tryColumns() ([]choice, error) {
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, cerr := svc.GetColumns()
	if cerr != nil {
		return nil, nil
	}
	return columnChoices(cols), nil
}

func handleTaskArchive(e *env, p *parsed) (any, error) {
	return taskStateChange(e, p, "archive")
}

func handleTaskUnarchive(e *env, p *parsed) (any, error) {
	return taskStateChange(e, p, "unarchive")
}

func taskStateChange(e *env, p *parsed, action string) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task %s ID", action)
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if _, gerr := svc.GetTask(id); gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would %s task #%d\n", action, id)
		}
		return map[string]any{"dry_run": true, "action": "task." + action, "task_id": id}, nil
	}
	var uerr error
	if action == "archive" {
		uerr = svc.ArchiveTask(id)
	} else {
		uerr = svc.UnarchiveTask(id)
	}
	if uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	updated, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	detail, derr := e.taskDetailFor(svc, updated)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		verb := "archived"
		if action == "unarchive" {
			verb = "restored"
		}
		fmt.Fprintf(e.out, "#%d %s\n", updated.ID, verb)
	}
	return map[string]any{"task": detail}, nil
}

func handleTaskDuplicate(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task duplicate ID")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would duplicate task #%d\n", id)
		}
		return map[string]any{"dry_run": true, "action": "task.duplicate", "task_id": id}, nil
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	created, cerr := svc.DuplicateTask(id)
	if cerr != nil {
		return nil, mapServiceErr(cerr)
	}
	detail, derr := e.taskDetailFor(svc, created)
	if derr != nil {
		return nil, derr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d %s (copy of #%d)\n", created.ID, created.Title, id)
	}
	return map[string]any{"task": detail}, nil
}

func handleTaskRm(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task rm ID --yes")
	}
	if !flagEnabled(p, "yes") {
		return nil, newErr("CONFIRMATION_REQUIRED", 1, "deleting a task requires confirmation").
			withHint("repeat the command with --yes")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if _, gerr := svc.GetTask(id); gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would delete task #%d\n", id)
		}
		return map[string]any{"dry_run": true, "deleted_id": id}, nil
	}
	if derr := svc.DeleteTask(id); derr != nil {
		return nil, mapServiceErr(derr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d deleted (audit log kept)\n", id)
	}
	return map[string]any{"deleted_id": id}, nil
}

func handleTaskLog(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task log ID [--limit N] [--page N]")
	}
	id, err := parseTaskID(p.pos[0])
	if err != nil {
		return nil, err
	}
	limit := 20
	if v, ok, err := p.intVal("limit"); err != nil {
		return nil, err
	} else if ok {
		limit = v
	}
	if limit < 1 {
		return nil, usageErr("--limit must be >= 1")
	}
	if limit > 200 {
		return nil, newErr("LIMIT_TOO_LARGE", 1, "limit %d exceeds the maximum of 200", limit)
	}
	page := 1
	if v, ok, err := p.intVal("page"); err != nil {
		return nil, err
	} else if ok {
		page = v
	}
	if page < 1 {
		return nil, usageErr("--page must be >= 1")
	}
	offset := (page - 1) * limit
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if _, gerr := svc.GetTask(id); gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	changes, cerr := svc.GetTaskChanges(id, limit, offset)
	if cerr != nil {
		return nil, mapServiceErr(cerr)
	}
	if !e.jsonOut {
		if len(changes) == 0 {
			fmt.Fprintln(e.out, "(no changes recorded)")
		} else {
			tw := tabwriter.NewWriter(e.out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(tw, "DATE\tTYPE\tFIELD\tBEFORE\tAFTER\tACTOR")
			for _, c := range changes {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", c.ChangedAt, c.ChangeType, c.Field, c.OldValue, c.NewValue, c.Actor)
			}
			_ = tw.Flush()
		}
	}
	return map[string]any{"changes": changes, "limit": limit, "offset": offset}, nil
}
