package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"task-todo/internal/db"
	"task-todo/internal/models"
	"task-todo/internal/service"
)

func init() {
	register("init", handleInit)
	register("board", handleBoard)
	register("columns list", handleColumnsList)
	register("columns add", handleColumnsAdd)
	register("columns rename", handleColumnsRename)
	register("columns rm", handleColumnsRm)
	register("columns reorder", handleColumnsReorder)
	register("categories list", handleCategoriesList)
	register("categories add", handleCategoriesAdd)
	register("categories rename", handleCategoriesRename)
	register("categories rm", handleCategoriesRm)
	register("alias set", handleAliasSet)
	register("alias list", handleAliasList)
	register("alias rm", handleAliasRm)
	register("settings get", handleSettingsGet)
	register("settings set", handleSettingsSet)
	register("settings list", handleSettingsList)
	register("metrics", handleMetrics)
	register("completion", handleCompletion)
	register("version", handleVersion)
	register("help", handleHelp)
	register("schema", handleSchema)
}

func handleInit(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick init does not accept positional arguments")
	}
	locale := p.str("locale")
	if locale == "" {
		locale = "en"
	}
	dir, err := e.resolveDataDir()
	if err != nil {
		return nil, newErr("DB_UNAVAILABLE", 3, "could not resolve data directory: %v", err)
	}
	dbPath := filepath.Join(dir, "app.db")
	if e.dryRun {
		_, statErr := os.Stat(dbPath)
		exists := statErr == nil
		payload := map[string]any{
			"dry_run": true, "data_dir": dir, "db_path": dbPath,
			"would_initialize": !exists, "already_initialized": exists,
		}
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would initialize %s (locale %s)\n", dbPath, locale)
		}
		return payload, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, newErr("DB_UNAVAILABLE", 3, "could not create directory %s: %v", dir, err)
	}
	conn, err := db.New(dbPath)
	if err != nil {
		return nil, newErr("DB_UNAVAILABLE", 3, "could not open database: %v", err)
	}
	if err := conn.Migrate(); err != nil {
		_ = conn.Close()
		return nil, newErr("DB_UNAVAILABLE", 3, "could not migrate database: %v", err)
	}
	svc, err := service.New(conn)
	if err != nil {
		_ = conn.Close()
		return nil, newErr("DB_UNAVAILABLE", 3, "could not load settings: %v", err)
	}
	defer svc.Close()
	colsBefore, cerr := svc.GetColumns()
	catsBefore, caerr := svc.GetCategories()
	already := (cerr == nil && len(colsBefore) > 0) || (caerr == nil && len(catsBefore) > 0)
	if err := svc.EnsureDefaults(locale); err != nil {
		return nil, mapServiceErr(err)
	}
	cols, err := svc.GetColumns()
	if err != nil {
		return nil, mapServiceErr(err)
	}
	cats, err := svc.GetCategories()
	if err != nil {
		return nil, mapServiceErr(err)
	}
	payload := map[string]any{
		"data_dir":            dir,
		"db_path":             dbPath,
		"already_initialized": already,
		"columns":             cols,
		"categories":          cats,
	}
	if !e.jsonOut {
		if already {
			fmt.Fprintf(e.out, "OK: database already initialized (%s)\n", dbPath)
		} else {
			fmt.Fprintf(e.out, "Initialized %s\n", dbPath)
		}
		colParts := make([]string, len(cols))
		for i, c := range cols {
			colParts[i] = fmt.Sprintf("%d %s", c.ID, c.Name)
		}
		fmt.Fprintf(e.out, "Columns: %s\n", strings.Join(colParts, ", "))
		catParts := make([]string, len(cats))
		for i, c := range cats {
			catParts[i] = fmt.Sprintf("%d %s", c.ID, c.Name)
		}
		fmt.Fprintf(e.out, "Categories: %s\n", strings.Join(catParts, ", "))
	}
	return payload, nil
}

type colBoard struct {
	ID       int64             `json:"id"`
	Name     string            `json:"name"`
	Position int               `json:"position"`
	Color    string            `json:"color"`
	Total    int               `json:"total"`
	Tasks    []models.BoardTask `json:"tasks"`
}

func handleBoard(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick board does not accept positional arguments")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	boards := make([]colBoard, 0, len(cols))
	for _, c := range cols {
		cid := c.ID
		res, gerr := svc.GetBoardTasks(models.TaskFilter{Columns: []int64{cid}, Page: 1, PageSize: 200})
		if gerr != nil {
			return nil, mapServiceErr(gerr)
		}
		boards = append(boards, colBoard{
			ID: c.ID, Name: c.Name, Position: c.Position, Color: c.Color,
			Total: res.Total, Tasks: res.Tasks,
		})
	}
	backlogRes, err := svc.GetBacklogTasks(models.TaskFilter{Page: 1, PageSize: 1})
	if err != nil {
		return nil, mapServiceErr(err)
	}
	archivedRes, err := svc.GetArchivedTasks(models.TaskFilter{Page: 1, PageSize: 1})
	if err != nil {
		return nil, mapServiceErr(err)
	}
	payload := map[string]any{
		"columns":        boards,
		"backlog_total":  backlogRes.Total,
		"archived_total": archivedRes.Total,
	}
	if !e.jsonOut {
		for _, b := range boards {
			fmt.Fprintf(e.out, "%s (#%d) · %d\n", strings.ToUpper(b.Name), b.ID, b.Total)
			if len(b.Tasks) == 0 {
				fmt.Fprintln(e.out, "  (no tasks)")
			} else {
				for _, t := range b.Tasks {
					fmt.Fprintf(e.out, "  [%d] %s\n", t.ID, truncateRunes(t.Title, 60))
				}
			}
			fmt.Fprintln(e.out)
		}
		fmt.Fprintf(e.out, "Backlog: %d · Archived: %d\n", backlogRes.Total, archivedRes.Total)
	}
	return payload, nil
}

type colInfo struct {
	models.Column
	ActiveTasks int `json:"active_tasks"`
}

func handleColumnsList(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick columns list does not accept positional arguments")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	infos := make([]colInfo, 0, len(cols))
	for _, c := range cols {
		res, gerr := svc.GetBoardTasks(models.TaskFilter{Columns: []int64{c.ID}, Page: 1, PageSize: 1})
		if gerr != nil {
			return nil, mapServiceErr(gerr)
		}
		infos = append(infos, colInfo{Column: c, ActiveTasks: res.Total})
	}
	if !e.jsonOut {
		tw := tabwriter.NewWriter(e.out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNAME\tPOS\tCOLOR\tSORT_DEFAULT\tACTIVE_TASKS")
		for _, c := range infos {
			sd := c.SortDefault
			if sd == "" {
				sd = "-"
			}
			fmt.Fprintf(tw, "%d\t%s\t%d\t%s\t%s\t%d\n", c.ID, c.Name, c.Position, c.Color, sd, c.ActiveTasks)
		}
		_ = tw.Flush()
	}
	return map[string]any{"columns": infos}, nil
}

func handleColumnsAdd(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick columns add NAME [--color #HEX] [--sort-default S]")
	}
	name := strings.TrimSpace(p.pos[0])
	if name == "" {
		return nil, newErr("COLUMN_NAME_REQUIRED", 1, "column name is required")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would create column %q\n", name)
		}
		return map[string]any{"dry_run": true, "action": "columns.add", "name": name}, nil
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	col, cerr := svc.CreateColumn(name, p.str("color"), p.str("sort-default"))
	if cerr != nil {
		return nil, mapServiceErr(cerr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Column created: #%d %s (pos %d)\n", col.ID, col.Name, col.Position)
	}
	return map[string]any{"column": col}, nil
}

func handleColumnsRename(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick columns rename ID|NAME NEW_NAME [--color #HEX] [--sort-default S]")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	col, err := e.resolveColumn(svc, cols, p.pos[0])
	if err != nil {
		return nil, err
	}
	newName := strings.TrimSpace(p.pos[1])
	if newName == "" {
		return nil, newErr("COLUMN_NAME_REQUIRED", 1, "column name is required")
	}
	color := col.Color
	if p.has("color") {
		color = p.str("color")
	}
	sortDefault := col.SortDefault
	if p.has("sort-default") {
		sortDefault = p.str("sort-default")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would rename column #%d to %q\n", col.ID, newName)
		}
		return map[string]any{"dry_run": true, "action": "columns.rename", "column_id": col.ID, "name": newName}, nil
	}
	if uerr := svc.UpdateColumn(col.ID, newName, color, sortDefault); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	updated := models.Column{ID: col.ID, Name: newName, Position: col.Position, Color: color, SortDefault: sortDefault, CreatedAt: col.CreatedAt}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Column updated: #%d %s\n", updated.ID, updated.Name)
	}
	return map[string]any{"column": updated}, nil
}

func handleColumnsRm(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick columns rm ID|NAME --yes")
	}
	if !flagEnabled(p, "yes") {
		return nil, newErr("CONFIRMATION_REQUIRED", 1, "deleting a column requires confirmation").
			withHint("repeat the command with --yes")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	col, err := e.resolveColumn(svc, cols, p.pos[0])
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would delete column #%d %s (its tasks move to the backlog)\n", col.ID, col.Name)
		}
		return map[string]any{"dry_run": true, "action": "columns.rm", "deleted_column": choice{ID: col.ID, Name: col.Name}}, nil
	}
	if derr := svc.DeleteColumn(col.ID); derr != nil {
		return nil, mapServiceErr(derr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Column deleted: #%d %s (tasks moved to the backlog)\n", col.ID, col.Name)
	}
	return map[string]any{"deleted_column": choice{ID: col.ID, Name: col.Name}}, nil
}

func handleColumnsReorder(e *env, p *parsed) (any, error) {
	if len(p.pos) == 0 {
		return nil, usageErr("usage: kantick columns reorder ID ID ...")
	}
	ids := make([]int64, 0, len(p.pos))
	for _, s := range p.pos {
		id, err := parseTaskID(s)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would reorder columns as %v\n", ids)
		}
		return map[string]any{"dry_run": true, "action": "columns.reorder", "ids": ids}, nil
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if rerr := svc.ReorderColumns(ids); rerr != nil {
		return nil, mapServiceErr(rerr)
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	if !e.jsonOut {
		parts := make([]string, len(cols))
		for i, c := range cols {
			parts[i] = fmt.Sprintf("%d %s", c.ID, c.Name)
		}
		fmt.Fprintf(e.out, "Columns reordered: %s\n", strings.Join(parts, " → "))
	}
	return map[string]any{"columns": cols}, nil
}

func handleCategoriesList(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick categories list does not accept positional arguments")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cats, err := e.listCategories(svc)
	if err != nil {
		return nil, err
	}
	if !e.jsonOut {
		tw := tabwriter.NewWriter(e.out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tNAME\tCOLOR\tICON")
		for _, c := range cats {
			fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", c.ID, c.Name, c.Color, c.Icon)
		}
		_ = tw.Flush()
	}
	return map[string]any{"categories": cats}, nil
}

func handleCategoriesAdd(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick categories add NAME [--color #HEX] [--icon EMOJI]")
	}
	name := strings.TrimSpace(p.pos[0])
	if name == "" {
		return nil, newErr("CATEGORY_NAME_REQUIRED", 1, "category name is required")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would create category %q\n", name)
		}
		return map[string]any{"dry_run": true, "action": "categories.add", "name": name}, nil
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cat, cerr := svc.CreateCategory(name, p.str("color"), p.str("icon"))
	if cerr != nil {
		return nil, mapServiceErr(cerr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Category created: #%d %s %s\n", cat.ID, cat.Icon, cat.Name)
	}
	return map[string]any{"category": cat}, nil
}

func handleCategoriesRename(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick categories rename ID|NAME NEW_NAME [--color #HEX] [--icon EMOJI]")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cats, err := e.listCategories(svc)
	if err != nil {
		return nil, err
	}
	cat, err := e.resolveCategory(svc, cats, p.pos[0])
	if err != nil {
		return nil, err
	}
	newName := strings.TrimSpace(p.pos[1])
	if newName == "" {
		return nil, newErr("CATEGORY_NAME_REQUIRED", 1, "category name is required")
	}
	color := cat.Color
	if p.has("color") {
		color = p.str("color")
	}
	icon := cat.Icon
	if p.has("icon") {
		icon = p.str("icon")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would update category #%d to %q\n", cat.ID, newName)
		}
		return map[string]any{"dry_run": true, "action": "categories.rename", "category_id": cat.ID, "name": newName}, nil
	}
	if uerr := svc.UpdateCategory(cat.ID, newName, color, icon); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	updated := models.Category{ID: cat.ID, Name: newName, Color: color, Icon: icon, CreatedAt: cat.CreatedAt}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Category updated: #%d %s %s\n", updated.ID, updated.Icon, updated.Name)
	}
	return map[string]any{"category": updated}, nil
}

func handleCategoriesRm(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick categories rm ID|NAME --yes")
	}
	if !flagEnabled(p, "yes") {
		return nil, newErr("CONFIRMATION_REQUIRED", 1, "deleting a category requires confirmation").
			withHint("repeat the command with --yes")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cats, err := e.listCategories(svc)
	if err != nil {
		return nil, err
	}
	cat, err := e.resolveCategory(svc, cats, p.pos[0])
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would delete category #%d %s (tasks move to category 1)\n", cat.ID, cat.Name)
		}
		return map[string]any{"dry_run": true, "action": "categories.rm", "deleted_category": choice{ID: cat.ID, Name: cat.Name}}, nil
	}
	if derr := svc.DeleteCategory(cat.ID); derr != nil {
		return nil, mapServiceErr(derr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Category deleted: #%d %s\n", cat.ID, cat.Name)
	}
	return map[string]any{"deleted_category": choice{ID: cat.ID, Name: cat.Name}}, nil
}

func handleAliasSet(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick alias set NAME COLUMN")
	}
	name := normalizeAliasName(p.pos[0])
	if name == "" {
		return nil, usageErr("alias name cannot be empty")
	}
	if _, err := parseTaskID(name); err == nil {
		return nil, usageErr("alias %q cannot be numeric (it would be confused with a column ID)", name)
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	col, err := e.resolveColumn(svc, cols, p.pos[1])
	if err != nil {
		return nil, err
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: alias %s → column #%d %s\n", name, col.ID, col.Name)
		}
		return map[string]any{"dry_run": true, "alias": name, "column_id": col.ID, "column_name": col.Name}, nil
	}
	if _, aerr := e.loadAliases(); aerr != nil {
		return nil, aerr
	}
	e.aliases[name] = col.ID
	if serr := e.saveAliases(); serr != nil {
		return nil, serr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Alias %s → #%d %s\n", name, col.ID, col.Name)
	}
	return map[string]any{"alias": name, "column_id": col.ID, "column_name": col.Name}, nil
}

type aliasEntry struct {
	Name       string `json:"name"`
	ColumnID   int64  `json:"column_id"`
	ColumnName string `json:"column_name"`
	Stale      bool   `json:"stale"`
}

func handleAliasList(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick alias list does not accept positional arguments")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	cols, err := e.listColumns(svc)
	if err != nil {
		return nil, err
	}
	aliases, aerr := e.loadAliases()
	if aerr != nil {
		return nil, aerr
	}
	byID := make(map[int64]string, len(cols))
	for _, c := range cols {
		byID[c.ID] = c.Name
	}
	names := make([]string, 0, len(aliases))
	for n := range aliases {
		names = append(names, n)
	}
	sort.Strings(names)
	entries := make([]aliasEntry, 0, len(names))
	for _, n := range names {
		id := aliases[n]
		entry := aliasEntry{Name: n, ColumnID: id}
		if colName, ok := byID[id]; ok {
			entry.ColumnName = colName
		} else {
			entry.Stale = true
		}
		entries = append(entries, entry)
	}
	if !e.jsonOut {
		if len(entries) == 0 {
			fmt.Fprintln(e.out, "(no aliases)")
		}
		for _, en := range entries {
			if en.Stale {
				fmt.Fprintf(e.out, "%s → #%d (deleted column; use alias rm)\n", en.Name, en.ColumnID)
			} else {
				fmt.Fprintf(e.out, "%s → #%d %s\n", en.Name, en.ColumnID, en.ColumnName)
			}
		}
	}
	return map[string]any{"aliases": entries}, nil
}

func handleAliasRm(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick alias rm NAME --yes")
	}
	if !flagEnabled(p, "yes") {
		return nil, newErr("CONFIRMATION_REQUIRED", 1, "deleting an alias requires confirmation").
			withHint("repeat the command with --yes")
	}
	name := normalizeAliasName(p.pos[0])
	aliases, aerr := e.loadAliases()
	if aerr != nil {
		return nil, aerr
	}
	if _, ok := aliases[name]; !ok {
		return nil, newErr("ALIAS_NOT_FOUND", 2, "alias %q does not exist", name).
			withHint("list aliases with: kantick alias list --json")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would remove alias %s\n", name)
		}
		return map[string]any{"dry_run": true, "removed": name}, nil
	}
	delete(aliases, name)
	if serr := e.saveAliases(); serr != nil {
		return nil, serr
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Alias removed: %s\n", name)
	}
	return map[string]any{"removed": name}, nil
}

func handleSettingsGet(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick settings get KEY")
	}
	key := strings.TrimSpace(p.pos[0])
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	settings, gerr := svc.GetSettings()
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	value, ok := settings[key]
	if !ok {
		if key == "hours_per_day" {
			value = "8"
			ok = true
		}
	}
	if !ok {
		return nil, newErr("SETTING_NOT_FOUND", 2, "setting %q does not exist", key).
			withHint("list settings with: kantick settings list --json")
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "%s=%s\n", key, value)
	}
	return map[string]any{"key": key, "value": value}, nil
}

func handleSettingsSet(e *env, p *parsed) (any, error) {
	if len(p.pos) != 2 {
		return nil, usageErr("usage: kantick settings set KEY VALUE")
	}
	key := strings.TrimSpace(p.pos[0])
	value := p.pos[1]
	if key == "" {
		return nil, usageErr("setting key cannot be empty")
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: %s=%s\n", key, value)
		}
		return map[string]any{"dry_run": true, "key": key, "value": value}, nil
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	if uerr := svc.UpdateSetting(key, value); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "%s=%s\n", key, value)
	}
	return map[string]any{"key": key, "value": value}, nil
}

func handleSettingsList(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick settings list does not accept positional arguments")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	settings, gerr := svc.GetSettings()
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if !e.jsonOut {
		keys := make([]string, 0, len(settings))
		for k := range settings {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(e.out, "%s=%s\n", k, settings[k])
		}
	}
	return map[string]any{"settings": settings}, nil
}

func handleMetrics(e *env, p *parsed) (any, error) {
	if len(p.pos) > 0 {
		return nil, usageErr("kantick metrics does not accept positional arguments")
	}
	now := time.Now()
	from := p.str("from")
	if from == "" {
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		from = first.Format("2006-01-02")
	}
	to := p.str("to")
	if to == "" {
		to = now.Format("2006-01-02")
	}
	svc, err := e.openService()
	if err != nil {
		return nil, err
	}
	resp, merr := svc.GetMetrics(from, to, flagEnabled(p, "include-backlog"))
	if merr != nil {
		return nil, mapServiceErr(merr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "Total: %s\n", formatDuration(int(resp.Total*3600)))
		fmt.Fprintln(e.out, "By day:")
		excessByDate := map[string]float64{}
		for _, ed := range resp.ExcessDays {
			excessByDate[ed.Date] = ed.Excess
		}
		for _, d := range resp.DailyBreakdown {
			line := fmt.Sprintf("  %s  %s", d.Date, formatDuration(int(d.Hours*3600)))
			if ex, ok := excessByDate[d.Date]; ok && ex > 0 {
				line += fmt.Sprintf("  ⚠ excess %s", formatDuration(int(ex*3600)))
			}
			fmt.Fprintln(e.out, line)
		}
		fmt.Fprintln(e.out, "By category:")
		for _, c := range resp.CategoryDist {
			fmt.Fprintf(e.out, "  %s  %s\n", c.Name, formatDuration(int(c.Hours*3600)))
		}
		fmt.Fprintln(e.out, "Top 5:")
		for _, t := range resp.Top5 {
			fmt.Fprintf(e.out, "  #%d %s  %s\n", t.ID, truncateRunes(t.Title, 50), formatDuration(int(t.Hours*3600)))
		}
		if len(resp.ExcessTasks) == 0 {
			fmt.Fprintln(e.out, "Excess by task: none")
		} else {
			fmt.Fprintln(e.out, "Excess by task:")
			for _, t := range resp.ExcessTasks {
				fmt.Fprintf(e.out, "  #%d %s  total %s  excess %s\n", t.ID, truncateRunes(t.Title, 50),
					formatDuration(int(t.Total*3600)), formatDuration(int(t.Excess*3600)))
			}
		}
		if len(resp.ExcessDays) == 0 {
			fmt.Fprintln(e.out, "Excess by day: none")
		} else {
			fmt.Fprintln(e.out, "Excess by day:")
			for _, d := range resp.ExcessDays {
				fmt.Fprintf(e.out, "  %s  total %s  excess %s\n", d.Date,
					formatDuration(int(d.Total*3600)), formatDuration(int(d.Excess*3600)))
			}
		}
	}
	return resp, nil
}

func handleCompletion(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick completion bash|zsh|fish|powershell")
	}
	shell := p.pos[0]
	cmds := make([]string, 0, len(Commands))
	for _, c := range Commands {
		cmds = append(cmds, c.Name)
	}
	list := strings.Join(cmds, " ")
	var script string
	switch shell {
	case "bash":
		script = fmt.Sprintf(`# kantick bash completion
_kantick_complete() {
  local cur="${COMP_WORDS[COMP_CWORD]}"
  if [ "$COMP_CWORD" -eq 1 ]; then
    COMPREPLY=( $(compgen -W "%s" -- "$cur") )
  fi
}
complete -F _kantick_complete kantick
`, list)
	case "zsh":
		script = fmt.Sprintf(`# kantick zsh completion
#compdef kantick
_kantick() {
  local -a commands
  commands=(%s)
  _describe 'command' commands
}
compdef _kantick kantick
`, strings.Join(cmds, " "))
	case "fish":
		var b strings.Builder
		b.WriteString("# kantick fish completion\n")
		for _, c := range Commands {
			fmt.Fprintf(&b, "complete -c kantick -n '__fish_use_subcommand' -a %s -d '%s'\n", c.Name, strings.ReplaceAll(c.Summary, "'", ""))
		}
		script = b.String()
	case "powershell":
		script = fmt.Sprintf(`# kantick PowerShell completion
Register-ArgumentCompleter -Native -CommandName kantick -ScriptBlock {
  param($wordToComplete, $commandAst, $cursorPosition)
  $cmds = '%s'.Split(' ')
  $cmds | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
    [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
  }
}
`, list)
	default:
		return nil, newErr("INVALID_ARGUMENT", 1, "unsupported shell %q", shell).
			withHint("shells: bash, zsh, fish, powershell")
	}
	if e.jsonOut {
		return map[string]any{"shell": shell, "script": script}, nil
	}
	fmt.Fprint(e.out, script)
	return nil, nil
}

func handleVersion(e *env, p *parsed) (any, error) {
	if !e.jsonOut {
		fmt.Fprintf(e.out, "KanTick CLI %s\n", e.version)
	}
	return map[string]any{"app": "kantick-cli", "version": e.version}, nil
}

func handleHelp(e *env, p *parsed) (any, error) {
	if e.briefRequested(p) {
		fmt.Fprint(e.out, briefCard)
		return nil, nil
	}
	target := p.pos
	if e.jsonOut {
		var (
			raw []byte
			err error
		)
		if len(target) == 0 {
			raw, err = schemaJSON(e.version)
		} else {
			node, ok := findCommand(target)
			if !ok || node == nil {
				return nil, unknownCommandErr(target)
			}
			raw, err = commandSchemaJSON(target, node, e.version)
		}
		if err != nil {
			return nil, err
		}
		e.out.Write(raw)
		fmt.Fprintln(e.out)
		return nil, nil
	}
	if len(target) == 0 {
		fmt.Fprint(e.out, renderRootHelp(e.version))
		return nil, nil
	}
	node, ok := findCommand(target)
	if !ok || node == nil {
		return nil, unknownCommandErr(target)
	}
	fmt.Fprint(e.out, renderCommandHelp(target, node))
	return nil, nil
}

func handleSchema(e *env, p *parsed) (any, error) {
	raw, err := schemaJSON(e.version)
	if err != nil {
		return nil, err
	}
	e.out.Write(raw)
	fmt.Fprintln(e.out)
	return nil, nil
}

func unknownCommandErr(path []string) error {
	// Suggest top-level commands as choices.
	cs := make([]choice, 0, len(Commands))
	for i, c := range Commands {
		cs = append(cs, choice{ID: int64(i + 1), Name: c.Name})
	}
	return newErr("UNKNOWN_COMMAND", 1, "unknown command: %s", strings.Join(path, " ")).
		withHint("see the available commands with: kantick --help").
		withChoices(cs)
}

// flagEnabled reports whether a boolean flag was set to true.
func flagEnabled(p *parsed, name string) bool {
	if !p.has(name) {
		return false
	}
	v := p.str(name)
	return v == "" || v == "true" || v == "1"
}

