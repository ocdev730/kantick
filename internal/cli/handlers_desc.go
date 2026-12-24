package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"task-todo/internal/attachments"
	"task-todo/internal/richtext"
)

func init() {
	register("task desc show", handleDescShow)
	register("task desc set", func(e *env, p *parsed) (any, error) { return descWrite(e, p, "set") })
	register("task desc append", func(e *env, p *parsed) (any, error) { return descWrite(e, p, "append") })
	register("task desc prepend", func(e *env, p *parsed) (any, error) { return descWrite(e, p, "prepend") })
	register("task desc clear", handleDescClear)
}

func readFileString(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", newErr("INVALID_ARGUMENT", 1, "could not read file %q: %v", path, err)
	}
	return string(data), nil
}

func filepathDir(path string) string {
	return filepath.Dir(path)
}

func hasMarkdownExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".markdown"
}

// imageResolver uploads local image files as attachments and returns their
// public /attachments/<hash>.<ext> URL. In dry-run mode nothing is written.
func (e *env) imageResolver(baseDir string) func(string) (string, error) {
	return func(src string) (string, error) {
		if e.dryRun {
			return src, nil
		}
		path := src
		if !filepath.IsAbs(path) {
			if baseDir == "" {
				baseDir = "."
			}
			path = filepath.Join(baseDir, src)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return "", newErr("INVALID_IMAGE", 1, "could not read image %q: %v", src, err).
				withHint("relative paths are resolved against the input file")
		}
		url, serr := attachments.Save(data)
		if serr != nil {
			ce := mapServiceErr(serr)
			return "", &cliError{Code: "INVALID_IMAGE", Exit: 1, Message: ce.Message, Hint: ce.Hint}
		}
		return url, nil
	}
}

// readDescriptionInput reads --text/--file/--from and renders it to canonical
// HTML according to --format (md|txt|html).
func (e *env) readDescriptionInput(p *parsed) (string, error) {
	sources := 0
	for _, f := range []string{"text", "file", "from"} {
		if p.has(f) {
			sources++
		}
	}
	if sources == 0 {
		return "", newErr("INPUT_REQUIRED", 1, "missing content: use --text, --file or --from -").
			withHint("example: kantick task desc set 12 --file note.md")
	}
	if sources > 1 {
		return "", newErr("CONFLICTING_FLAGS", 1, "use only one source: --text, --file or --from -")
	}

	var (
		src     string
		format  string
		baseDir string
	)
	switch {
	case p.has("text"):
		src = p.str("text")
		format = "md"
	case p.has("file"):
		fpath := p.str("file")
		data, err := readFileString(fpath)
		if err != nil {
			return "", err
		}
		src = data
		baseDir = filepath.Dir(fpath)
		if hasMarkdownExt(fpath) {
			format = "md"
		} else {
			format = "txt"
		}
	case p.has("from"):
		val := p.str("from")
		if val != "-" {
			return "", usageErr("--from only accepts '-' to read from stdin")
		}
		data, rerr := io.ReadAll(e.stdin)
		if rerr != nil {
			return "", newErr("INPUT_REQUIRED", 1, "could not read stdin: %v", rerr)
		}
		src = string(data)
		format = "md"
	}
	if p.has("format") {
		format = p.str("format")
	}

	switch format {
	case "md":
		html, err := richtext.RenderMarkdown(src, richtext.Options{ImageResolver: e.imageResolver(baseDir)})
		if err != nil {
			if ce := asCLIError(err); ce != nil {
				return "", ce
			}
			return "", newErr("INVALID_MARKDOWN", 1, "%v", err)
		}
		return html, nil
	case "txt":
		return richtext.RenderText(src), nil
	case "html":
		if !flagEnabled(p, "force") {
			return "", newErr("FORCE_REQUIRED", 1, "--format html requires explicit confirmation").
				withHint("repeat with --format html --force (HTML goes through a strict sanitizer)")
		}
		html, err := richtext.SanitizeHTML(src)
		if err != nil {
			return "", newErr("INVALID_HTML", 1, "%v", err).
				withHint("only editor tags/attributes are allowed (see kantick help --json)")
		}
		return html, nil
	default:
		return "", usageErr("invalid format %q", format).withHint("allowed values: md, txt, html")
	}
}

var complexHTMLPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(?:colspan|rowspan)\s*=`),
	regexp.MustCompile(`(?i)data-indent\s*=`),
	regexp.MustCompile(`(?i)data-pm-type="table_cell"`),
	regexp.MustCompile(`(?i)data-width="(?:25|50|75)"`),
	regexp.MustCompile(`(?i)<table[^>]*data-align="(?:center|right)"`),
	regexp.MustCompile(`(?i)<img[^>]*data-align="(?:left|right)"`),
}

// hasComplexHTML reports whether stored HTML contains editor-only constructs
// that the Markdown CLI input cannot reproduce (so `desc set` needs --force).
func hasComplexHTML(html string) bool {
	for _, re := range complexHTMLPatterns {
		if re.MatchString(html) {
			return true
		}
	}
	return false
}

func handleDescShow(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task desc show ID [--format md|text|html]")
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
	html := task.Description
	if e.jsonOut {
		return map[string]any{
			"task_id":  id,
			"html":     html,
			"markdown": richtext.HTMLToMarkdown(html),
			"text":     richtext.HTMLToText(html),
		}, nil
	}
	format := p.str("format")
	if format == "" {
		format = "md"
	}
	switch format {
	case "html":
		if html == "" {
			fmt.Fprintln(e.out, "(no description)")
		} else {
			fmt.Fprintln(e.out, html)
		}
	case "md":
		md := richtext.HTMLToMarkdown(html)
		if md == "" {
			fmt.Fprintln(e.out, "(no description)")
		} else {
			fmt.Fprint(e.out, md)
		}
	case "text":
		txt := richtext.HTMLToText(html)
		if txt == "" {
			fmt.Fprintln(e.out, "(no description)")
		} else {
			fmt.Fprintln(e.out, txt)
		}
	default:
		return nil, usageErr("invalid format %q", format).withHint("allowed values: md, text, html")
	}
	return nil, nil
}

func descWrite(e *env, p *parsed, mode string) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task desc %s ID (--text T | --file F | --from -) [--format md|txt|html] [--force]", mode)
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
	rendered, rerr := e.readDescriptionInput(p)
	if rerr != nil {
		return nil, rerr
	}
	existing := task.Description
	backupPath := ""
	newHTML := rendered
	switch mode {
	case "set":
		if existing != "" && hasComplexHTML(existing) && !flagEnabled(p, "force") {
			return nil, newErr("FORCE_REQUIRED", 1, "the current description contains constructs Markdown cannot represent (merged cells, custom widths/alignments or indentation)").
				withHint("use --force to replace it; a backup will be saved under <datadir>/backups/")
		}
	case "append":
		newHTML = existing + rendered
	case "prepend":
		newHTML = rendered + existing
	}
	blocks := richtext.CountBlocks(rendered)

	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would %s description of #%d (+%d blocks, not written)\n", mode, id, blocks)
		}
		payload := map[string]any{"dry_run": true, "task_id": id, "blocks": blocks}
		if mode == "set" {
			payload["backup"] = ""
		}
		return payload, nil
	}

	if mode == "set" && existing != "" && flagEnabled(p, "force") {
		dir, derr := e.resolveDataDir()
		if derr != nil {
			return nil, newErr("DB_UNAVAILABLE", 3, "could not resolve data directory: %v", derr)
		}
		backupsDir := filepath.Join(dir, "backups")
		if merr := os.MkdirAll(backupsDir, 0o755); merr != nil {
			return nil, usageErr("could not create backups directory: %v", merr)
		}
		name := fmt.Sprintf("desc-%d-%s.html", id, time.Now().Format("20060102-150405.000"))
		backupPath = filepath.Join(backupsDir, name)
		if werr := os.WriteFile(backupPath, []byte(existing), 0o644); werr != nil {
			return nil, usageErr("could not write the backup: %v", werr)
		}
	}

	task.Description = newHTML
	if uerr := svc.UpdateTask(id, task); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	if !e.jsonOut {
		switch mode {
		case "set":
			msg := fmt.Sprintf("#%d description updated (%d blocks)", id, blocks)
			if backupPath != "" {
				msg += " · previous copy: " + backupPath
			}
			fmt.Fprintln(e.out, msg)
		case "append":
			fmt.Fprintf(e.out, "#%d blocks appended at the end (%d)\n", id, blocks)
		case "prepend":
			fmt.Fprintf(e.out, "#%d blocks prepended at the beginning (%d)\n", id, blocks)
		}
	}
	payload := map[string]any{"task_id": id, "blocks": blocks}
	if mode == "set" {
		payload["backup"] = backupPath
	}
	return payload, nil
}

func handleDescClear(e *env, p *parsed) (any, error) {
	if len(p.pos) != 1 {
		return nil, usageErr("usage: kantick task desc clear ID --yes")
	}
	if !flagEnabled(p, "yes") {
		return nil, newErr("CONFIRMATION_REQUIRED", 1, "clearing the description requires confirmation").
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
	task, gerr := svc.GetTask(id)
	if gerr != nil {
		return nil, mapServiceErr(gerr)
	}
	if e.dryRun {
		if !e.jsonOut {
			fmt.Fprintf(e.out, "DRY-RUN: would clear description of #%d\n", id)
		}
		return map[string]any{"dry_run": true, "task_id": id}, nil
	}
	task.Description = ""
	if uerr := svc.UpdateTask(id, task); uerr != nil {
		return nil, mapServiceErr(uerr)
	}
	if !e.jsonOut {
		fmt.Fprintf(e.out, "#%d description cleared\n", id)
	}
	return map[string]any{"task_id": id}, nil
}
