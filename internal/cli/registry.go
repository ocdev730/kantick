package cli

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FlagDef describes one command-line flag. It is the single source used by the
// parser, the human help, the brief card and the JSON contract.
type FlagDef struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases,omitempty"`
	Type    string   `json:"type"` // bool | string | int | string[]
	Desc    string   `json:"description"`
	Default string   `json:"default,omitempty"`
	Enum    []string `json:"enum,omitempty"`
}

// CommandDef describes one command or command group.
type CommandDef struct {
	Name        string       `json:"-"`
	Summary     string       `json:"summary"`
	Synopsis    string       `json:"synopsis,omitempty"`
	Args        []string     `json:"args,omitempty"`
	Flags       []FlagDef    `json:"flags,omitempty"`
	Examples    []string     `json:"examples,omitempty"`
	Errors      []string     `json:"errors,omitempty"`
	Output      string       `json:"output,omitempty"`
	Subcommands []CommandDef `json:"subcommands,omitempty"`
}

// GlobalFlags are accepted by every command, before or after the command path.
var GlobalFlags = []FlagDef{
	{Name: "--data-dir", Type: "string", Desc: "data directory (equivalent to TASK_TODO_DATA_DIR)"},
	{Name: "--profile", Type: "string", Desc: "build profile (default prod; e.g. test)", Default: "prod"},
	{Name: "--json", Type: "bool", Desc: "stable JSON output for scripts/agents"},
	{Name: "--ndjson", Type: "bool", Desc: "one task per line (with --all)"},
	{Name: "--all", Type: "bool", Desc: "every page, in batches (requires --json/--ndjson/--yes)"},
	{Name: "--page", Type: "int", Desc: "page number (default 1)", Default: "1"},
	{Name: "--page-size", Type: "int", Desc: "page size (default 50, max 200)", Default: "50"},
	{Name: "--limit", Type: "int", Desc: "shortcut: page size on page 1 (max 200)"},
	{Name: "--dry-run", Type: "bool", Desc: "show the change without writing to the database"},
	{Name: "--actor", Type: "string", Desc: "who performs the change (audit log; claim/release require it; default cli)"},
	{Name: "--quiet", Aliases: []string{"-q"}, Type: "bool", Desc: "errors only"},
	{Name: "--no-color", Type: "bool", Desc: "no colors or styling"},
	{Name: "--help", Aliases: []string{"-h"}, Type: "bool", Desc: "show help"},
	{Name: "--brief", Type: "bool", Desc: "compact guide for agents"},
}

func f(name, typ, desc string, enum ...string) FlagDef {
	return FlagDef{Name: name, Type: typ, Desc: desc, Enum: enum}
}

func fDefault(name, typ, desc, def string, enum ...string) FlagDef {
	return FlagDef{Name: name, Type: typ, Desc: desc, Default: def, Enum: enum}
}

func descWriteFlags(includeYes bool) []FlagDef {
	flags := []FlagDef{
		f("--text", "string", "content as text/Markdown/HTML according to --format"),
		f("--file", "string", "read the content from a file"),
		f("--from", "string", "read from stdin with --from -"),
		fDefault("--format", "string", "input format", "md", "md", "txt", "html"),
		f("--force", "bool", "allows --format html and replacing complex content"),
	}
	if includeYes {
		flags = append(flags, f("--yes", "bool", "confirm the operation"))
	}
	return flags
}

// Commands is the canonical command tree.
var Commands = []CommandDef{
	{
		Name:     "init",
		Summary:  "Creates the database and its defaults when missing",
		Synopsis: "kantick init [--locale es|en|pt]",
		Flags:    []FlagDef{fDefault("--locale", "string", "language for the default values", "en", "es", "en", "pt")},
		Examples: []string{"kantick init --locale en", "kantick init --locale es --json"},
		Errors:   []string{"DB_UNAVAILABLE", "INVALID_ARGUMENT"},
		Output:   "text: initialization summary · --json: {ok, data_dir, db_path, columns, categories, already_initialized}",
	},
	{
		Name:     "board",
		Summary:  "Shows the board: columns with IDs and tasks",
		Synopsis: "kantick board [--json]",
		Examples: []string{"kantick board", "kantick board --json"},
		Errors:   []string{"DB_NOT_INITIALIZED", "DB_UNAVAILABLE"},
		Output:   "text: columns with tasks · --json: {ok, columns:[{id,name,position,color,total,tasks:[...]}], backlog_total, archived_total}",
	},
	{
		Name:    "columns",
		Summary: "Manages board columns (identity by ID, name or alias)",
		Subcommands: []CommandDef{
			{
				Name:     "list",
				Summary:  "Lists columns with ID, name, position, color and active tasks",
				Synopsis: "kantick columns list [--json]",
				Examples: []string{"kantick columns list", "kantick columns list --json"},
				Errors:   []string{"DB_NOT_INITIALIZED"},
				Output:   "text: table · --json: {ok, columns:[...]}",
			},
			{
				Name:     "add",
				Summary:  "Creates a column at the end",
				Synopsis: "kantick columns add NAME [--color #HEX] [--sort-default S]",
				Args:     []string{"NAME"},
				Flags: []FlagDef{
					fDefault("--color", "string", "hex color", "#6B7280"),
					f("--sort-default", "string", "default sort order", "recent", "oldest", "most_hours", "least_hours"),
				},
				Examples: []string{`kantick columns add "Review" --color "#8B5CF6" --json`},
				Errors:   []string{"COLUMN_NAME_REQUIRED", "COLUMN_SORT_INVALID", "INVALID_ARGUMENT"},
				Output:   "--json: {ok, column}",
			},
			{
				Name:     "rename",
				Summary:  "Changes a column's name, color or default sort order",
				Synopsis: "kantick columns rename ID|NAME NEW_NAME [--color #HEX] [--sort-default S]",
				Args:     []string{"COLUMN", "NEW_NAME"},
				Flags: []FlagDef{
					f("--color", "string", "hex color (keeps the current one when omitted)"),
					f("--sort-default", "string", "default sort order", "recent", "oldest", "most_hours", "least_hours"),
				},
				Examples: []string{"kantick columns rename 2 \"In progress\" --json"},
				Errors:   []string{"COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "COLUMN_NAME_REQUIRED", "COLUMN_SORT_INVALID"},
				Output:   "--json: {ok, column}",
			},
			{
				Name:     "rm",
				Summary:  "Deletes a column; its tasks move to the backlog",
				Synopsis: "kantick columns rm ID|NAME --yes [--json]",
				Args:     []string{"COLUMN"},
				Flags:    []FlagDef{f("--yes", "bool", "confirm the deletion")},
				Examples: []string{"kantick columns rm 4 --yes --json"},
				Errors:   []string{"COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "CONFIRMATION_REQUIRED"},
				Output:   "--json: {ok, deleted_column}",
			},
			{
				Name:     "reorder",
				Summary:  "Reorders columns according to the ID list (every column exactly once)",
				Synopsis: "kantick columns reorder ID ID ... [--json]",
				Args:     []string{"IDS..."},
				Examples: []string{"kantick columns reorder 3 1 2 --json"},
				Errors:   []string{"COLUMN_ORDER_INVALID", "INVALID_ID"},
				Output:   "--json: {ok, columns}",
			},
		},
	},
	{
		Name:    "categories",
		Summary: "Manages task categories",
		Subcommands: []CommandDef{
			{
				Name:     "list",
				Summary:  "Lists categories with ID, name, color and icon",
				Synopsis: "kantick categories list [--json]",
				Examples: []string{"kantick categories list --json"},
				Errors:   []string{"DB_NOT_INITIALIZED"},
				Output:   "--json: {ok, categories:[...]}",
			},
			{
				Name:     "add",
				Summary:  "Creates a category",
				Synopsis: "kantick categories add NAME [--color #HEX] [--icon EMOJI]",
				Args:     []string{"NAME"},
				Flags: []FlagDef{
					fDefault("--color", "string", "hex color", "#6B7280"),
					fDefault("--icon", "string", "emoji/icon", "📋"),
				},
				Examples: []string{`kantick categories add "Backend" --color "#3B82F6" --icon "🧩" --json`},
				Errors:   []string{"CATEGORY_NAME_REQUIRED", "INVALID_ARGUMENT"},
				Output:   "--json: {ok, category}",
			},
			{
				Name:     "rename",
				Summary:  "Changes a category's name, color or icon",
				Synopsis: "kantick categories rename ID|NAME NEW_NAME [--color #HEX] [--icon EMOJI]",
				Args:     []string{"CATEGORY", "NEW_NAME"},
				Flags: []FlagDef{
					f("--color", "string", "hex color (keeps the current one when omitted)"),
					f("--icon", "string", "emoji/icon (keeps the current one when omitted)"),
				},
				Examples: []string{"kantick categories rename 2 Backend --icon \"⚙️\" --json"},
				Errors:   []string{"CATEGORY_NOT_FOUND", "AMBIGUOUS_CATEGORY", "CATEGORY_NAME_REQUIRED"},
				Output:   "--json: {ok, category}",
			},
			{
				Name:     "rm",
				Summary:  "Deletes a category; its tasks move to the default category (1)",
				Synopsis: "kantick categories rm ID|NAME --yes [--json]",
				Args:     []string{"CATEGORY"},
				Flags:    []FlagDef{f("--yes", "bool", "confirm the deletion")},
				Examples: []string{"kantick categories rm 3 --yes --json"},
				Errors:   []string{"CATEGORY_NOT_FOUND", "AMBIGUOUS_CATEGORY", "DEFAULT_CATEGORY_UNDELETABLE", "CONFIRMATION_REQUIRED"},
				Output:   "--json: {ok, deleted_category}",
			},
		},
	},
	{
		Name:    "task",
		Summary: "Manages tasks",
		Subcommands: []CommandDef{
			{
				Name:     "list",
				Summary:  "Lists tasks with filters and pagination (default 50, max 200)",
				Synopsis: "kantick task list [flags]",
				Flags: []FlagDef{
					fDefault("--scope", "string", "set to list", "board", "board", "backlog", "archived", "all"),
					f("--column", "string[]", "filter by column (ID, name or alias; repeatable)"),
					f("--category", "string[]", "filter by category (ID or name; repeatable)"),
					f("--assignee", "string", "filter by assignee name (case-insensitive), or 'none' for unassigned"),
					f("--unassigned", "bool", "only unassigned tasks (same as --assignee none)"),
					f("--search", "string", "search title and visible description text"),
					f("--from", "string", "start date YYYY-MM-DD (overlap with the task)"),
					f("--to", "string", "end date YYYY-MM-DD (overlap with the task)"),
					fDefault("--sort", "string", "sort order", "position", "position", "recent", "oldest", "most_hours", "least_hours"),
					f("--yes", "bool", "confirm dumping every task as text with --all"),
				},
				Examples: []string{
					"kantick task list --column \"In progress\" --limit 10 --json",
					"kantick task list --search CSV --scope all --json",
					"kantick task list --page 2 --page-size 20 --json",
					"kantick task list --scope all --all --ndjson",
				},
				Errors: []string{"COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "CATEGORY_NOT_FOUND", "AMBIGUOUS_CATEGORY", "LIMIT_TOO_LARGE", "ALL_REQUIRES_MACHINE_OUTPUT", "DATE_INVALID", "DATE_RANGE_INVALID"},
				Output: "--json: {ok, tasks (Task + column_name/category_name), total, page, page_size, has_more} · --ndjson with --all: one task per line",
			},
			{
				Name:     "show",
				Summary:  "Shows a task with its column and category",
				Synopsis: "kantick task show ID [--json]",
				Args:     []string{"ID"},
				Examples: []string{"kantick task show 12 --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID"},
				Output:   "--json: task (Task fields) + column_name + category_name",
			},
			{
				Name:     "add",
				Summary:  "Creates a task (first column by default, dates = today)",
				Synopsis: "kantick task add TITLE [--column C | --backlog] [--category C] [--start D] [--end D] [--desc T | --desc-file F]",
				Args:     []string{"TITLE"},
				Flags: []FlagDef{
					f("--column", "string", "target column (ID, name or alias); first column by default"),
					f("--backlog", "bool", "create the task in the backlog"),
					f("--category", "string", "category (ID or name); default 1"),
					f("--start", "string", "start date YYYY-MM-DD (default today)"),
					f("--end", "string", "end date YYYY-MM-DD (default today)"),
					f("--desc", "string", "description as plain text"),
					f("--desc-file", "string", "description from a file (.md = Markdown, otherwise text)"),
				},
				Examples: []string{
					`kantick task add "Review PR" --column "In progress" --json`,
					`kantick task add "Document CLI" --backlog --desc-file note.md --json`,
				},
				Errors: []string{"TASK_TITLE_REQUIRED", "COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "CATEGORY_NOT_FOUND", "AMBIGUOUS_CATEGORY", "DATE_INVALID", "TASK_DATES_INVERTED", "INVALID_MARKDOWN", "INVALID_IMAGE"},
				Output: "--json: {ok, task}",
			},
			{
				Name:     "edit",
				Summary:  "Edits task fields (only the ones given)",
				Synopsis: "kantick task edit ID [--title T] [--column C | --backlog] [--category C] [--start D] [--end D] [--desc T | --desc-file F]",
				Args:     []string{"ID"},
				Flags: []FlagDef{
					f("--title", "string", "new title"),
					f("--column", "string", "new column (ID, name or alias)"),
					f("--backlog", "bool", "move the task to the backlog"),
					f("--category", "string", "new category (ID or name)"),
					f("--start", "string", "new start date YYYY-MM-DD"),
					f("--end", "string", "new end date YYYY-MM-DD"),
					f("--desc", "string", "new description as plain text"),
					f("--desc-file", "string", "new description from a file (.md = Markdown)"),
				},
				Examples: []string{
					`kantick task edit 12 --title "Review PR #42" --end 2026-08-10 --json`,
					`kantick task edit 12 --column "Done" --json`,
				},
				Errors: []string{"NOT_FOUND", "INVALID_ID", "COLUMN_NOT_FOUND", "CATEGORY_NOT_FOUND", "INVALID_ARGUMENT", "DATE_INVALID", "TASK_DATES_INVERTED", "INVALID_MARKDOWN"},
				Output: "--json: {ok, task}",
			},
			{
				Name:     "move",
				Summary:  "Moves a task to another column, within it, or to the backlog",
				Synopsis: "kantick task move ID [DESTINATION] [--column C | --left | --right | --backlog] [--pos N]",
				Args:     []string{"ID"},
				Flags: []FlagDef{
					f("--column", "string", "target column (ID, name or alias)"),
					f("--pos", "int", "0-based position in the column (default: end)"),
					f("--left", "bool", "previous column by position"),
					f("--right", "bool", "next column by position"),
					f("--backlog", "bool", "move to the backlog"),
				},
				Examples: []string{
					`kantick task move 12 "In progress" --json`,
					`kantick task move 12 --column "In progress" --pos 0 --json`,
					`kantick task move 12 --right --json`,
					`kantick task move 12 --backlog --json`,
				},
				Errors: []string{"NOT_FOUND", "INVALID_ID", "COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "DESTINATION_REQUIRED", "CONFLICTING_FLAGS", "EDGE_COLUMN"},
				Output: "--json: {ok, task, moved_to}",
			},
			{
				Name:     "next",
				Summary:  "Atomically claims the first free task (by column/task order) for an actor",
				Synopsis: "kantick task next --actor NAME [--column C ...] [--json]",
				Flags: []FlagDef{
					f("--column", "string[]", "restrict to these columns (ID, name or alias; repeatable; default: any board column)"),
				},
				Examples: []string{
					`kantick task next --column "In progress" --actor "codex-1" --json`,
					`kantick task next --actor "coder" --json`,
				},
				Errors: []string{"ACTOR_REQUIRED", "COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "INVALID_ARGUMENT"},
				Output: "--json: {ok, task: taskDetail|null} · when no free task exists task is null",
			},
			{
				Name:     "claim",
				Summary:  "Claims a task for an agent/human (atomic: fails if someone else owns it)",
				Synopsis: "kantick task claim ID --actor NAME [--json]",
				Args:     []string{"ID"},
				Examples: []string{
					`kantick task claim 12 --actor "codex-1" --json`,
					`kantick task list --assignee none --json`,
				},
				Errors: []string{"NOT_FOUND", "INVALID_ID", "ACTOR_REQUIRED", "TASK_CLAIMED"},
				Output: "--json: {ok, task} · already owned by the same actor is a no-op success",
			},
			{
				Name:     "release",
				Summary:  "Releases a claimed task so another agent/human can take it",
				Synopsis: "kantick task release ID --actor NAME [--force] [--json]",
				Args:     []string{"ID"},
				Flags:    []FlagDef{f("--force", "bool", "release even if another actor holds the task (admin recovery)")},
				Examples: []string{
					`kantick task release 12 --actor "codex-1" --json`,
					`kantick task release 12 --actor "admin" --force --json`,
				},
				Errors: []string{"NOT_FOUND", "INVALID_ID", "ACTOR_REQUIRED", "TASK_CLAIMED"},
				Output: "--json: {ok, task} · already unassigned is a no-op success",
			},
			{
				Name:     "assign",
				Summary:  "Assigns a task to a free-form name (admin: overrides the current holder)",
				Synopsis: "kantick task assign ID NAME [--actor NAME] [--json]",
				Args:     []string{"ID", "NAME"},
				Examples: []string{
					`kantick task assign 12 "codex-1" --actor planner --json`,
				},
				Errors: []string{"NOT_FOUND", "INVALID_ID", "ASSIGNEE_REQUIRED"},
				Output: "--json: {ok, task} · idempotent when the name is already set",
			},
			{
				Name:     "unassign",
				Summary:  "Clears a task's assignee (admin)",
				Synopsis: "kantick task unassign ID [--actor NAME] [--json]",
				Args:     []string{"ID"},
				Examples: []string{
					`kantick task unassign 12 --actor planner --json`,
				},
				Errors: []string{"NOT_FOUND", "INVALID_ID"},
				Output: "--json: {ok, task} · idempotent when already unassigned",
			},
			{
				Name:     "archive",
				Summary:  "Archives a task",
				Synopsis: "kantick task archive ID [--json]",
				Args:     []string{"ID"},
				Examples: []string{"kantick task archive 12 --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID"},
				Output:   "--json: {ok, task}",
			},
			{
				Name:     "unarchive",
				Summary:  "Restores an archived task",
				Synopsis: "kantick task unarchive ID [--json]",
				Args:     []string{"ID"},
				Examples: []string{"kantick task unarchive 12 --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID"},
				Output:   "--json: {ok, task}",
			},
			{
				Name:     "duplicate",
				Summary:  "Duplicates a task",
				Synopsis: "kantick task duplicate ID [--json]",
				Args:     []string{"ID"},
				Examples: []string{"kantick task duplicate 12 --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID"},
				Output:   "--json: {ok, task}",
			},
			{
				Name:     "rm",
				Summary:  "Deletes a task (the audit log is kept)",
				Synopsis: "kantick task rm ID --yes [--json]",
				Args:     []string{"ID"},
				Flags:    []FlagDef{f("--yes", "bool", "confirm the deletion")},
				Examples: []string{"kantick task rm 12 --yes --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID", "CONFIRMATION_REQUIRED"},
				Output:   "--json: {ok, deleted_id}",
			},
			{
				Name:     "log",
				Summary:  "Shows the audit log of a task (default 20 entries)",
				Synopsis: "kantick task log ID [--limit N] [--page N] [--json]",
				Args:     []string{"ID"},
				Examples: []string{"kantick task log 12 --json", "kantick task log 12 --limit 50 --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID", "LIMIT_TOO_LARGE"},
				Output:   "--json: {ok, changes:[...], limit, offset}",
			},
			{
				Name:    "desc",
				Summary: "Manages a task's rich description",
				Subcommands: []CommandDef{
					{
						Name:     "show",
						Summary:  "Shows the description (md is lossy; html is faithful)",
						Synopsis: "kantick task desc show ID [--format md|text|html] [--json]",
						Args:     []string{"ID"},
						Flags:    []FlagDef{fDefault("--format", "string", "output format", "md", "md", "text", "html")},
						Examples: []string{"kantick task desc show 12 --format html", "kantick task desc show 12 --json"},
						Errors:   []string{"NOT_FOUND", "INVALID_ID"},
						Output:   "--json: {ok, task_id, html, markdown, text}",
					},
					{
						Name:     "set",
						Summary:  "Replaces the description (--force when current content is complex)",
						Synopsis: "kantick task desc set ID (--text T | --file F | --from -) [--format md|txt|html] [--force]",
						Args:     []string{"ID"},
						Flags:    descWriteFlags(false),
						Examples: []string{"kantick task desc set 12 --file note.md --json", "kantick task desc set 12 --text \"Notes\" --json"},
						Errors:   []string{"NOT_FOUND", "INVALID_ID", "INPUT_REQUIRED", "CONFLICTING_FLAGS", "FORCE_REQUIRED", "INVALID_HTML", "INVALID_MARKDOWN", "INVALID_IMAGE"},
						Output:   "--json: {ok, task_id, blocks, backup}",
					},
					{
						Name:     "append",
						Summary:  "Appends blocks at the end without touching existing HTML",
						Synopsis: "kantick task desc append ID (--text T | --file F | --from -) [--format md|txt|html] [--force]",
						Args:     []string{"ID"},
						Flags:    descWriteFlags(false),
						Examples: []string{"kantick task desc append 12 --file note.md --json", "kantick task desc append 12 --text \"Pending QA\" --json"},
						Errors:   []string{"NOT_FOUND", "INVALID_ID", "INPUT_REQUIRED", "CONFLICTING_FLAGS", "INVALID_HTML", "INVALID_MARKDOWN", "INVALID_IMAGE"},
						Output:   "--json: {ok, task_id, blocks}",
					},
					{
						Name:     "prepend",
						Summary:  "Prepends blocks at the beginning without touching existing HTML",
						Synopsis: "kantick task desc prepend ID (--text T | --file F | --from -) [--format md|txt|html] [--force]",
						Args:     []string{"ID"},
						Flags:    descWriteFlags(false),
						Examples: []string{"kantick task desc prepend 12 --text \"URGENT\" --json"},
						Errors:   []string{"NOT_FOUND", "INVALID_ID", "INPUT_REQUIRED", "CONFLICTING_FLAGS", "INVALID_HTML", "INVALID_MARKDOWN", "INVALID_IMAGE"},
						Output:   "--json: {ok, task_id, blocks}",
					},
					{
						Name:     "clear",
						Summary:  "Empties the description",
						Synopsis: "kantick task desc clear ID --yes [--json]",
						Args:     []string{"ID"},
						Flags:    []FlagDef{f("--yes", "bool", "confirm the deletion")},
						Examples: []string{"kantick task desc clear 12 --yes --json"},
						Errors:   []string{"NOT_FOUND", "INVALID_ID", "CONFIRMATION_REQUIRED"},
						Output:   "--json: {ok, task_id}",
					},
				},
			},
		},
	},
	{
		Name:    "time",
		Summary: "Logs and queries time per task",
		Subcommands: []CommandDef{
			{
				Name:     "add",
				Summary:  "Logs time on a task (1d = 8h)",
				Synopsis: "kantick time add ID DURATION [--date YYYY-MM-DD] [--source manual|timer]",
				Args:     []string{"ID", "DURATION"},
				Flags: []FlagDef{
					f("--date", "string", "work date YYYY-MM-DD (default today)"),
					fDefault("--source", "string", "entry source", "manual", "manual", "timer"),
				},
				Examples: []string{"kantick time add 12 \"2h 30m\" --date 2026-08-03 --json", "kantick time add 12 45m --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID", "DURATION_EMPTY", "DURATION_TOKEN_INVALID", "DURATION_NUMBER_INVALID", "DURATION_UNIT_INVALID", "DATE_INVALID", "TIME_SOURCE_INVALID"},
				Output:   "--json: {ok, entry, total_seconds}",
			},
			{
				Name:     "list",
				Summary:  "Lists a task's time entries",
				Synopsis: "kantick time list ID [--json]",
				Args:     []string{"ID"},
				Examples: []string{"kantick time list 12 --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID"},
				Output:   "--json: {ok, task_id, total_seconds, entries:[...]}",
			},
			{
				Name:     "edit",
				Summary:  "Edits a time entry",
				Synopsis: "kantick time edit ENTRY_ID DURATION [--date YYYY-MM-DD]",
				Args:     []string{"ENTRY_ID", "DURATION"},
				Flags:    []FlagDef{f("--date", "string", "new work date YYYY-MM-DD")},
				Examples: []string{"kantick time edit 5 \"1h\" --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID", "DURATION_EMPTY", "DURATION_TOKEN_INVALID", "DATE_INVALID"},
				Output:   "--json: {ok, entry}",
			},
			{
				Name:     "rm",
				Summary:  "Deletes a time entry",
				Synopsis: "kantick time rm ENTRY_ID --yes [--json]",
				Args:     []string{"ENTRY_ID"},
				Flags:    []FlagDef{f("--yes", "bool", "confirm the deletion")},
				Examples: []string{"kantick time rm 5 --yes --json"},
				Errors:   []string{"NOT_FOUND", "INVALID_ID", "CONFIRMATION_REQUIRED"},
				Output:   "--json: {ok, deleted_id}",
			},
		},
	},
	{
		Name:     "metrics",
		Summary:  "Shows aggregated metrics for a date range",
		Synopsis: "kantick metrics [--from YYYY-MM-DD] [--to YYYY-MM-DD] [--include-backlog] [--json]",
		Flags: []FlagDef{
			f("--from", "string", "start date YYYY-MM-DD (default: first day of the current month)"),
			f("--to", "string", "end date YYYY-MM-DD (default: today)"),
			f("--include-backlog", "bool", "include backlog tasks"),
		},
		Examples: []string{"kantick metrics --from 2026-08-01 --to 2026-08-31 --json", "kantick metrics --include-backlog --json"},
		Errors:   []string{"DATE_INVALID", "DATE_RANGE_INVALID", "DB_NOT_INITIALIZED"},
		Output:   "--json: MetricsResponse (total_hours, daily_breakdown, category_distribution, top_5, excess_tasks, excess_days) + ok",
	},
	{
		Name:    "alias",
		Summary: "Manages column aliases (e.g. done → 3)",
		Subcommands: []CommandDef{
			{
				Name:     "set",
				Summary:  "Creates or updates a column alias",
				Synopsis: "kantick alias set NAME COLUMN [--json]",
				Args:     []string{"NAME", "COLUMN"},
				Examples: []string{"kantick alias set done 3 --json", "kantick alias set doing \"In progress\" --json"},
				Errors:   []string{"COLUMN_NOT_FOUND", "AMBIGUOUS_COLUMN", "INVALID_ARGUMENT"},
				Output:   "--json: {ok, alias, column_id, column_name}",
			},
			{
				Name:     "list",
				Summary:  "Lists configured aliases",
				Synopsis: "kantick alias list [--json]",
				Examples: []string{"kantick alias list --json"},
				Errors:   []string{"DB_NOT_INITIALIZED"},
				Output:   "--json: {ok, aliases:[{name,column_id,column_name,stale}]}",
			},
			{
				Name:     "rm",
				Summary:  "Deletes an alias",
				Synopsis: "kantick alias rm NAME --yes [--json]",
				Args:     []string{"NAME"},
				Flags:    []FlagDef{f("--yes", "bool", "confirm the deletion")},
				Examples: []string{"kantick alias rm done --yes --json"},
				Errors:   []string{"ALIAS_NOT_FOUND", "CONFIRMATION_REQUIRED"},
				Output:   "--json: {ok, removed}",
			},
		},
	},
	{
		Name:    "settings",
		Summary: "Reads and modifies app settings",
		Subcommands: []CommandDef{
			{
				Name:     "get",
				Summary:  "Reads a setting",
				Synopsis: "kantick settings get KEY [--json]",
				Args:     []string{"KEY"},
				Examples: []string{"kantick settings get hours_per_day --json"},
				Errors:   []string{"INVALID_ARGUMENT"},
				Output:   "--json: {ok, key, value}",
			},
			{
				Name:     "set",
				Summary:  "Writes a setting",
				Synopsis: "kantick settings set KEY VALUE [--json]",
				Args:     []string{"KEY", "VALUE"},
				Examples: []string{"kantick settings set hours_per_day 6 --json"},
				Errors:   []string{"INVALID_ARGUMENT", "HOURS_PER_DAY_INVALID"},
				Output:   "--json: {ok, key, value}",
			},
			{
				Name:     "list",
				Summary:  "Lists all settings",
				Synopsis: "kantick settings list [--json]",
				Examples: []string{"kantick settings list --json"},
				Errors:   []string{"DB_NOT_INITIALIZED"},
				Output:   "--json: {ok, settings:{...}}",
			},
		},
	},
	{
		Name:    "export",
		Summary: "Exports selected active tasks to a .zip (no column/category, no time, images included)",
		Synopsis: "kantick export --output FILE (--tasks IDS | --search Q | --from D --to D | --all)",
		Flags: []FlagDef{
			{Name: "--output", Aliases: []string{"-o"}, Type: "string", Desc: "destination .zip file"},
			f("--tasks", "string", "comma-separated task IDs to export"),
			f("--search", "string", "export active tasks matching title/description"),
			f("--from", "string", "export active tasks overlapping from YYYY-MM-DD"),
			f("--to", "string", "export active tasks overlapping to YYYY-MM-DD"),
		},
		Examples: []string{
			"kantick export --tasks 1,3,5 --output sprint.zip --json",
			"kantick export --search CSV --output found.zip --json",
			"kantick export --all --output all-active.zip --json",
		},
		Errors: []string{"SELECTION_REQUIRED", "CONFLICTING_FLAGS", "ARCHIVED_TASK", "NOT_FOUND", "NO_TASKS_SELECTED", "INVALID_ID", "EXPORT_FAILED"},
		Output: "--json: {ok, output, tasks, attachments, missing_attachments} · tasks are exported without column/category; total_seconds is always 0 and time entries are excluded",
	},
	{
		Name:    "import",
		Summary: "Imports tasks from a .zip as new unassigned tasks in the backlog (no duplicate check, time starts at 0)",
		Synopsis: "kantick import --file FILE [--dry-run]",
		Flags: []FlagDef{
			{Name: "--file", Aliases: []string{"-f"}, Type: "string", Desc: "exported .zip file to import"},
		},
		Examples: []string{
			"kantick import --file sprint.zip --json",
			"kantick import --file sprint.zip --dry-run --json",
		},
		Errors: []string{"INPUT_REQUIRED", "IMPORT_FAILED", "NOT_FOUND", "INVALID_HTML", "DATE_INVALID"},
		Output: "--json: {ok, tasks_created, attachments_copied, attachments_skipped, missing_attachments} · every import creates new unassigned tasks in the backlog (duplicates allowed, default category)",
	},
	{
		Name:     "refresh",
		Summary:  "Asks the running app to reload its data",
		Synopsis: "kantick refresh [--json]",
		Examples: []string{"kantick refresh --json", "kantick task add \"X\" --json && kantick refresh --json"},
		Errors:   []string{"APP_NOT_RUNNING", "REFRESH_FAILED"},
		Output:   "--json: {ok, refreshed:true} · text: Running app refreshed",
	},
	{
		Name:     "completion",
		Summary:  "Prints the shell completion script for a shell",
		Synopsis: "kantick completion bash|zsh|fish|powershell",
		Args:     []string{"SHELL"},
		Examples: []string{"kantick completion bash"},
		Errors:   []string{"INVALID_ARGUMENT"},
		Output:   "completion script on stdout",
	},
	{
		Name:     "version",
		Summary:  "Shows the version",
		Synopsis: "kantick version [--json]",
		Examples: []string{"kantick version --json"},
		Errors:   []string{},
		Output:   "--json: {ok, app, version}",
	},
	{
		Name:     "help",
		Summary:  "Shows human help, the brief card (--brief) or the JSON contract (--json)",
		Synopsis: "kantick help [COMMAND...] [--brief | --json]",
		Args:     []string{"COMMAND..."},
		Examples: []string{"kantick help --brief", "kantick help --json", "kantick help task move --json", "kantick help task move"},
		Errors:   []string{"UNKNOWN_COMMAND"},
		Output:   "text, brief card or JSON contract (schema_version 1)",
	},
	{
		Name:     "schema",
		Summary:  "Alias of `kantick help --json` (full contract)",
		Synopsis: "kantick schema",
		Examples: []string{"kantick schema"},
		Errors:   []string{},
		Output:   "JSON contract (schema_version 1)",
	},
}

// quickStart are static quick-start lines for the root help.
var quickStart = []string{
	"kantick board --json                columns (id/name/position) + tasks",
	`kantick task add "Review PR"        new task (first column)`,
	`kantick task move 12 "In progress"  by name, ID or alias`,
	"kantick time add 12 2h 30m          log time",
	"kantick task desc append 12 --file note.md",
}

const briefCard = `# KanTick CLI — agent guide

## Rules
- Every invocation is independent (no session state).
- Task ownership: kantick task claim ID --actor NAME --json before working on a
  task (atomic: fails with TASK_CLAIMED if another actor owns it; idempotent for
  the same actor). Or take the first free task in one step:
  kantick task next --column "In progress" --actor NAME --json (task null if none).
  Release with kantick task release ID --actor NAME --json (--force overrides the
  holder). Planners can use kantick task assign ID NAME / unassign ID (free-form,
  overrides the holder). Filter work with --assignee NAME or --unassigned
  (--assignee none is also accepted unless an actor is literally named none).
- --actor NAME (global flag) is recorded in the audit log; claim/release
  require it explicitly. The default for other writes is cli.
- Actor/assignee names are case-insensitive: stored and filtered UPPERCASE
  (codex-1 and Codex-1 are the same actor).
- Identities: task = numeric ID. Column = ID, name or alias.
  Discover the map with: kantick board --json   (includes columns[{id,name,position}])
  Never assume column names: "Pending/In progress/Done" are only editable seeds.
- Always add --json. With --json, errors go to stderr as JSON:
  {"ok":false,"error":{"code":"COLUMN_NOT_FOUND","message":"...","hint":"...","choices":[...]}}
- No prompts without a TTY: a missing destination/confirmation returns an error with choices.
- Listings are paginated: default 50, max 200. Filter (--column/--category/--assignee/--search) before --all.
  --all requires --json/--ndjson/--yes. To avoid fetching everything: --limit N or --page N.
- Writes accept --dry-run (changes nothing). Deleting/clearing requires --yes.
- Dates: YYYY-MM-DD. Durations: 30m, 2h, 1.5h, 1d(=8h), "2h 30m".
- Descriptions: Markdown input (--text, --file, --from -). Raw HTML only with
  --format html --force (sanitized). append/prepend are non-destructive; set replaces.
  show --format md is read-only (may lose formatting); --format html is faithful.

## Recipes
Board and column map:
  kantick board --json
Find tasks without fetching everything:
  kantick task list --search "CSV" --limit 10 --json
  kantick task list --column "In progress" --page 2 --page-size 20 --json
Create a task:
  kantick task add "Review PR" --column "In progress" --category "Backend" --json
  (options: --backlog, --start, --end, --desc, --desc-file)
Claim / release (worker coordination):
  kantick task next --column "In progress" --actor "codex-1" --json
  kantick task claim 12 --actor "codex-1" --json
  kantick task release 12 --actor "codex-1" --json
  kantick task list --column "In progress" --unassigned --json
Assign / unassign (planner/admin):
  kantick task assign 12 "codex-1" --actor planner --json
  kantick task unassign 12 --actor planner --json
Worker loop (your external runner defines the flow and the agent):
  1. kantick task next --column "In progress" --actor AGENT --json
     (task null = nothing free; poll again later or exit)
  2. run your agent with the task prompt (worktree/container isolation is yours)
  3. kantick task desc append ID --file report.md --actor AGENT --json
  4. kantick task move ID --column "Review" --actor AGENT --json
  5. kantick task release ID --actor AGENT --json
  Writes show in an open KanTick window automatically; app closed is fine too.
  Dead worker holding a task: kantick task release ID --actor admin --force --json
Move:
  kantick task move 12 --column "Done" --json
  kantick task move 12 --right --json        # next column by position
  kantick task move 12 --backlog --json
Attach a document:
  kantick task desc append 12 --file note.md --json
  kantick task desc show 12 --format html
Log time:
  kantick time add 12 "1h 30m" --date 2026-08-03 --json
Query metrics:
  kantick metrics --from 2026-08-01 --to 2026-08-31 --json
Archive / restore / delete:
  kantick task archive 12 --json
  kantick task unarchive 12 --json
  kantick task rm 12 --yes --json
Reload a running app after CLI changes:
  kantick refresh --json

## Common errors
COLUMN_NOT_FOUND → use choices[] or kantick board --json
AMBIGUOUS_COLUMN → use the ID
NOT_FOUND (exit 2) → check the ID with task show / task list
LIMIT_TOO_LARGE → max 200, use pagination or --all
CONFIRMATION_REQUIRED → repeat with --yes
TASK_CLAIMED → the task is owned by another actor; pick another task or list --assignee none
ACTOR_REQUIRED → add --actor NAME
ASSIGNEE_REQUIRED → task assign needs a non-empty NAME
`

// findCommand resolves a path of command names from the root.
func findCommand(path []string) (*CommandDef, bool) {
	cur := Commands
	var found *CommandDef
	for _, name := range path {
		var next *CommandDef
		for i := range cur {
			if cur[i].Name == name {
				next = &cur[i]
				break
			}
		}
		if next == nil {
			return nil, false
		}
		found = next
		cur = next.Subcommands
	}
	if len(path) == 0 {
		return nil, true
	}
	return found, true
}

// collectFlags returns all flags declared along a command path (global flags
// are added separately by the parser).
func collectFlags(path []string) []FlagDef {
	var out []FlagDef
	cur := Commands
	for _, name := range path {
		for i := range cur {
			if cur[i].Name == name {
				out = append(out, cur[i].Flags...)
				cur = cur[i].Subcommands
				break
			}
		}
	}
	return out
}

func flagDef(name string, defs []FlagDef) (FlagDef, bool) {
	for _, d := range defs {
		if d.Name == name {
			return d, true
		}
		for _, alias := range d.Aliases {
			if alias == name {
				return d, true
			}
		}
	}
	return FlagDef{}, false
}

func canonicalFlagName(token string) string {
	return strings.TrimLeft(token, "-")
}

// renderRootHelp renders the human root help from the registry.
func renderRootHelp(version string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "KanTick CLI %s — manage your board without opening the app\n\n", version)
	b.WriteString("USAGE\n  kantick [command] [flags]\n\n")
	b.WriteString("FOR AGENTS / SCRIPTS\n")
	b.WriteString("  Always use --json. Errors are JSON too.\n")
	b.WriteString("  No prompts without a TTY: a missing value returns an error with \"choices\".\n")
	b.WriteString("  Listings are paginated (default 50, max 200); --all only when explicit.\n")
	b.WriteString("  Writes accept --dry-run. Destructive commands require --yes/--force.\n")
	b.WriteString("  Full contract: kantick help --json  ·  Summary: kantick help --brief\n\n")
	b.WriteString("QUICK START\n")
	for _, line := range quickStart {
		b.WriteString("  " + line + "\n")
	}
	b.WriteString("\nCOMMANDS\n")
	for _, c := range Commands {
		fmt.Fprintf(&b, "  %-13s %s\n", c.Name, c.Summary)
	}
	b.WriteString("\nGLOBAL FLAGS\n")
	for _, d := range GlobalFlags {
		names := d.Name
		if len(d.Aliases) > 0 {
			names = strings.Join(append([]string{names}, d.Aliases...), ", ")
		}
		fmt.Fprintf(&b, "  %-22s %s\n", names, d.Desc)
	}
	b.WriteString("\nEXIT CODES\n")
	b.WriteString("  0 success · 1 usage/validation · 2 not found · 3 database unavailable\n\n")
	b.WriteString("Detail: kantick help <command> [--json]  ·  kantick help --brief  ·  kantick help --json\n")
	return b.String()
}

// renderCommandHelp renders help for one command path.
func renderCommandHelp(path []string, node *CommandDef) string {
	var b strings.Builder
	title := "kantick " + strings.Join(path, " ")
	fmt.Fprintf(&b, "%s\n\n%s\n\n", title, node.Summary)
	syn := node.Synopsis
	if syn == "" {
		syn = title
	}
	fmt.Fprintf(&b, "USAGE\n  %s\n\n", syn)
	if len(node.Args) > 0 {
		b.WriteString("ARGS\n")
		for _, a := range node.Args {
			fmt.Fprintf(&b, "  %s\n", a)
		}
		b.WriteString("\n")
	}
	if len(node.Subcommands) > 0 {
		b.WriteString("SUBCOMMANDS\n")
		for _, sc := range node.Subcommands {
			fmt.Fprintf(&b, "  %-12s %s\n", sc.Name, sc.Summary)
		}
		b.WriteString("\n")
	}
	if len(node.Flags) > 0 {
		b.WriteString("FLAGS\n")
		for _, d := range node.Flags {
			desc := d.Desc
			if d.Default != "" {
				desc += " (default " + d.Default + ")"
			}
			if len(d.Enum) > 0 {
				desc += " [" + strings.Join(d.Enum, "|") + "]"
			}
			names := d.Name
			if len(d.Aliases) > 0 {
				names = strings.Join(append([]string{names}, d.Aliases...), ", ")
			}
			fmt.Fprintf(&b, "  %-26s %s\n", names, desc)
		}
		b.WriteString("\n")
	}
	if len(node.Examples) > 0 {
		b.WriteString("EXAMPLES\n")
		for _, ex := range node.Examples {
			fmt.Fprintf(&b, "  %s\n", ex)
		}
		b.WriteString("\n")
	}
	if len(node.Errors) > 0 {
		fmt.Fprintf(&b, "ERRORS\n  %s\n\n", strings.Join(node.Errors, ", "))
	}
	if node.Output != "" {
		fmt.Fprintf(&b, "OUTPUT\n  %s\n\n", node.Output)
	}
	b.WriteString("Global flags are available on every command: kantick --help\n")
	return b.String()
}

// commandToMap converts one command definition into the JSON contract shape.
func commandToMap(c CommandDef) map[string]any {
	m := map[string]any{"summary": c.Summary}
	if c.Synopsis != "" {
		m["synopsis"] = c.Synopsis
	}
	if len(c.Args) > 0 {
		m["args"] = c.Args
	}
	if len(c.Flags) > 0 {
		m["flags"] = c.Flags
	}
	if len(c.Examples) > 0 {
		m["examples"] = c.Examples
	}
	if len(c.Errors) > 0 {
		m["errors"] = c.Errors
	}
	if c.Output != "" {
		m["output"] = c.Output
	}
	if len(c.Subcommands) > 0 {
		subs := make(map[string]any, len(c.Subcommands))
		for _, sc := range c.Subcommands {
			subs[sc.Name] = commandToMap(sc)
		}
		m["subcommands"] = subs
	}
	return m
}

func commandSchemaJSON(path []string, node *CommandDef, version string) ([]byte, error) {
	doc := map[string]any{
		"schema_version": 1,
		"app":            "kantick-cli",
		"version":        version,
		"command":        strings.Join(path, " "),
		"definition":     commandToMap(*node),
	}
	return json.MarshalIndent(doc, "", "  ")
}

// schemaJSON builds the machine-readable contract.
func schemaJSON(version string) ([]byte, error) {
	type invocation struct {
		Bin         string    `json:"bin"`
		GlobalFlags []FlagDef `json:"global_flags"`
	}
	cmdMap := make(map[string]any, len(Commands))
	for _, c := range Commands {
		cmdMap[c.Name] = commandToMap(c)
	}
	doc := map[string]any{
		"schema_version": 1,
		"app":            "kantick-cli",
		"version":        version,
		"invocation":     invocation{Bin: "kantick", GlobalFlags: GlobalFlags},
		"exit_codes": map[string]string{
			"0": "ok", "1": "usage_or_validation", "2": "not_found", "3": "db_unavailable",
		},
		"conventions": map[string]any{
			"ids":             map[string]string{"task": "int64", "column": "int64"},
			"resolvers":       map[string][]string{"column": {"id", "alias", "name_normalized"}, "category": {"id", "name_normalized"}},
			"dates":           "YYYY-MM-DD",
			"durations":       "<n>(d|h|m|min) separated by spaces; 1d=8h",
			"pagination":      map[string]any{"default_page_size": 50, "max_page_size": 200, "json_envelope": []string{"ok", "tasks", "total", "page", "page_size", "has_more"}},
			"non_interactive": true,
			"error_shape":     map[string]any{"ok": false, "error": map[string]string{"code": "string", "message": "string", "hint": "string", "choices": "array|null"}},
			"rich_text": map[string]any{
				"input_formats":       []string{"md", "txt", "html(--force only)"},
				"markdown_support":    []string{"p", "h1-h3", "strong", "em", "code", "ul", "ol", "checklist", "blockquote", "pre", "hr", "link", "gfm_table", "image(local->attachment|https)"},
				"not_representable":   []string{"colspan>1", "rowspan>1", "data-indent", "image/table custom width-align"},
				"lossless_ops":        []string{"append", "prepend"},
				"destructive_ops":     map[string]string{"set": "requires --force if complex content", "clear": "requires --yes"},
				"attachment_url_form": "/attachments/<sha256>.<png|jpg|jpeg|gif>",
			},
		},
		"commands": cmdMap,
	}
	return json.MarshalIndent(doc, "", "  ")
}
