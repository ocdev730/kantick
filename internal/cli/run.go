package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"task-todo/internal/appdir"
	"task-todo/internal/db"
	"task-todo/internal/refresh"
	"task-todo/internal/service"
)

// Options configures a CLI invocation.
type Options struct {
	Version string
	// Profile is the build profile baked into the binary (e.g. "test"). When
	// --profile is not passed, the CLI uses it so KanTick-test never touches
	// the production data directory.
	Profile string
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
}

// handlerFunc executes one command. It writes human output directly to
// e.out and returns the payload to serialize when --json is active.
type handlerFunc func(e *env, p *parsed) (any, error)

var handlers = map[string]handlerFunc{}

func register(path string, h handlerFunc) {
	handlers[path] = h
}

// env carries per-invocation state.
type env struct {
	version        string
	defaultProfile string
	out            io.Writer
	errOut         io.Writer
	stdin          io.Reader

	jsonOut    bool
	ndjson     bool
	dryRun     bool
	quiet      bool
	noColor    bool
	dataDir    string
	svc        *service.Service
	aliases    map[string]int64
	loadedAs   bool
	restoreEnv func()
	actor      string
}

// Main is the entry point used by main.go for CLI invocations.
func Main(opts Options, args []string) int {
	return Run(args, opts)
}

// IsCLIInvocation reports whether the process arguments should be handled by
// the CLI instead of launching the GUI. Running the binary with no arguments
// always launches the GUI (preserving the desktop app behavior).
func IsCLIInvocation(args []string) bool {
	if len(args) == 0 {
		return false
	}
	first := args[0]
	switch first {
	case "-v", "--version":
		return true
	}
	if strings.HasPrefix(first, "-") {
		token := first
		if idx := strings.IndexByte(token, '='); idx >= 0 {
			token = token[:idx]
		}
		_, ok := lookupFlag(GlobalFlags, token)
		return ok
	}
	// Any other non-flag token is treated as a CLI command so a typo produces
	// a clear UNKNOWN_COMMAND error instead of launching the GUI.
	return true
}

func (e *env) fail(err error) int {
	ce := mapServiceErr(err)
	if ce.Exit == 0 {
		ce.Exit = 1
	}
	writeError(e.errOut, e.jsonOut, ce)
	return ce.Exit
}

// resolveDataDir returns the effective data directory (creating nothing).
func (e *env) resolveDataDir() (string, error) {
	if e.dataDir != "" {
		return e.dataDir, nil
	}
	dir, err := appdir.Dir()
	if err != nil {
		return "", err
	}
	e.dataDir = dir
	return dir, nil
}

// openService opens the database lazily. Non-init commands require an existing
// database; otherwise DB_NOT_INITIALIZED (exit 3) is returned.
func (e *env) openService() (*service.Service, error) {
	if e.svc != nil {
		return e.svc, nil
	}
	dir, err := e.resolveDataDir()
	if err != nil {
		return nil, newErr("DB_UNAVAILABLE", 3, "could not resolve data directory: %v", err)
	}
	dbPath := filepath.Join(dir, "app.db")
	if _, statErr := os.Stat(dbPath); statErr != nil {
		return nil, newErr("DB_NOT_INITIALIZED", 3, "database not initialized: %s", dbPath).
			withHint("run: kantick init")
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
	svc.SetActor(e.actor)
	e.svc = svc
	return svc, nil
}

func (e *env) close() {
	if e.svc != nil {
		_ = e.svc.Close()
		e.svc = nil
	}
}

type aliasFile struct {
	Aliases map[string]int64 `json:"aliases"`
}

func (e *env) aliasPath() (string, error) {
	dir, err := e.resolveDataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cli.json"), nil
}

func normalizeAliasName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func (e *env) loadAliases() (map[string]int64, error) {
	if e.loadedAs {
		return e.aliases, nil
	}
	e.aliases = map[string]int64{}
	path, err := e.aliasPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			e.loadedAs = true
			return e.aliases, nil
		}
		return nil, newErr("CONFIG_INVALID", 1, "could not read %s: %v", path, err)
	}
	var f aliasFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, newErr("CONFIG_INVALID", 1, "invalid alias file %s: %v", path, err)
	}
	if f.Aliases != nil {
		e.aliases = f.Aliases
	}
	e.loadedAs = true
	return e.aliases, nil
}

func (e *env) saveAliases() error {
	path, err := e.aliasPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return newErr("CONFIG_INVALID", 1, "could not create %s: %v", filepath.Dir(path), err)
	}
	data, err := json.MarshalIndent(aliasFile{Aliases: e.aliases}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return newErr("CONFIG_INVALID", 1, "could not write %s: %v", path, err)
	}
	return nil
}

// splitLeadingGlobal separates leading global flags (with their values) from
// the command tokens.
func splitLeadingGlobal(args []string) (pre []string, rest []string, err error) {
	i := 0
	for i < len(args) {
		a := args[i]
		if a == "--" {
			i++
			break
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			break
		}
		token := a
		hasInline := false
		if idx := strings.IndexByte(a, '='); idx >= 0 {
			token = a[:idx]
			hasInline = true
		}
		def, ok := lookupFlag(GlobalFlags, token)
		if !ok {
			return nil, nil, newErr("UNKNOWN_FLAG", 1, "unknown flag: %s", token).
				withHint("see the global flags with: kantick --help")
		}
		pre = append(pre, a)
		i++
		if def.Type != "bool" && !hasInline {
			if i >= len(args) {
				return nil, nil, newErr("MISSING_FLAG_VALUE", 1, "flag %s requires a value", token)
			}
			pre = append(pre, args[i])
			i++
		}
	}
	return pre, args[i:], nil
}

// Run executes one CLI invocation and returns the process exit code.
func Run(args []string, opts Options) int {
	if opts.Stdin == nil {
		opts.Stdin = os.Stdin
	}
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	e := &env{
		version:        opts.Version,
		defaultProfile: opts.Profile,
		out:            opts.Stdout,
		errOut:         opts.Stderr,
		stdin:          opts.Stdin,
		restoreEnv:     func() {},
	}
	for _, a := range args {
		if a == "--json" || a == "--json=true" {
			e.jsonOut = true
		}
	}
	defer e.close()
	defer func() { e.restoreEnv() }()

	// --version / -v as the first argument.
	if len(args) > 0 && (args[0] == "--version" || args[0] == "-v") {
		if e.jsonOut {
			_ = writeSuccess(e.out, map[string]any{"app": "kantick-cli", "version": e.version})
		} else {
			fmt.Fprintf(e.out, "KanTick CLI %s\n", e.version)
		}
		return 0
	}

	preTokens, rest, err := splitLeadingGlobal(args)
	if err != nil {
		return e.fail(err)
	}
	pre, err := parseFlags(preTokens, GlobalFlags)
	if err != nil {
		return e.fail(err)
	}

	// Resolve the command path from the leading non-flag tokens.
	var path []string
	current := Commands
	for len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
		name := rest[0]
		var next *CommandDef
		for i := range current {
			if current[i].Name == name {
				next = &current[i]
				break
			}
		}
		if next == nil {
			break
		}
		path = append(path, name)
		current = next.Subcommands
		rest = rest[1:]
	}

	if len(path) == 0 {
		// Root invocation: only flags (or an unknown command).
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			unknown := rest[0]
			cs := make([]choice, 0, len(Commands))
			for i, c := range Commands {
				cs = append(cs, choice{ID: int64(i + 1), Name: c.Name})
			}
			return e.fail(newErr("UNKNOWN_COMMAND", 1, "unknown command: %s", unknown).
				withHint("see the available commands with: kantick --help").
				withChoices(cs))
		}
		rootParsed, perr := parseFlags(rest, GlobalFlags)
		if perr != nil {
			return e.fail(perr)
		}
		merged := mergeParsed(pre, rootParsed)
		if e.briefRequested(merged) {
			fmt.Fprint(e.out, briefCard)
			return 0
		}
		fmt.Fprint(e.out, renderRootHelp(e.version))
		return 0
	}

	node, ok := findCommand(path)
	if !ok || node == nil {
		return e.fail(newErr("UNKNOWN_COMMAND", 1, "unknown command: %s", strings.Join(path, " ")))
	}

	defs := append([]FlagDef{}, GlobalFlags...)
	defs = append(defs, collectFlags(path)...)
	post, err := parseFlags(rest, defs)
	if err != nil {
		return e.fail(err)
	}
	merged := mergeParsed(pre, post)
	e.applyGlobals(merged)

	// `--help` on any command renders its help.
	if merged.has("help") && path[0] != "help" {
		if e.jsonOut {
			raw, err := commandSchemaJSON(path, node, e.version)
			if err != nil {
				return e.fail(err)
			}
			e.out.Write(raw)
			fmt.Fprintln(e.out)
			return 0
		}
		fmt.Fprint(e.out, renderCommandHelp(path, node))
		return 0
	}
	if e.briefRequested(merged) {
		fmt.Fprint(e.out, briefCard)
		return 0
	}

	key := strings.Join(path, " ")
	h, ok := handlers[key]
	if !ok {
		return e.fail(newErr("INTERNAL_ERROR", 1, "command not implemented: %s", key))
	}
	payload, herr := h(e, merged)
	if herr != nil {
		return e.fail(herr)
	}
	if payload != nil && e.jsonOut {
		if err := writeSuccess(e.out, payload); err != nil {
			return e.fail(err)
		}
	}
	if !e.dryRun && refreshAfterWriteCommands[key] {
		e.notifyRefreshBestEffort()
	}
	return 0
}

func (e *env) briefRequested(p *parsed) bool {
	return p.has("brief")
}

// refreshAfterWriteCommands are the commands whose success should ask a
// running GUI window to reload its data. The notification is best-effort: when
// the app is closed there is no window to notify, the data is already saved in
// SQLite and the next launch reads it fresh.
var refreshAfterWriteCommands = map[string]bool{
	"task add":          true,
	"task edit":         true,
	"task move":         true,
	"task next":         true,
	"task claim":        true,
	"task release":      true,
	"task assign":       true,
	"task unassign":     true,
	"task archive":      true,
	"task unarchive":    true,
	"task duplicate":    true,
	"task rm":           true,
	"task desc set":     true,
	"task desc append":  true,
	"task desc prepend": true,
	"task desc clear":   true,
	"time add":          true,
	"time edit":         true,
	"time rm":           true,
	"columns add":       true,
	"columns rename":    true,
	"columns rm":        true,
	"columns reorder":   true,
	"categories add":    true,
	"categories rename": true,
	"categories rm":     true,
	"alias set":         true,
	"alias rm":          true,
	"settings set":      true,
	"import":            true,
}

// notifyRefreshBestEffort asks the running app to reload, ignoring every error
// (not running, stale token, unreachable control channel).
func (e *env) notifyRefreshBestEffort() {
	dir, err := e.resolveDataDir()
	if err != nil {
		return
	}
	_ = refresh.Trigger(dir)
}

// applyGlobals configures profile, data dir and output mode from parsed flags.
func (e *env) applyGlobals(p *parsed) {
	e.jsonOut = p.has("json")
	e.ndjson = p.has("ndjson")
	e.dryRun = p.has("dry-run")
	e.quiet = p.has("quiet")
	e.noColor = p.has("no-color")
	e.actor = strings.TrimSpace(p.str("actor"))
	if e.actor == "" {
		e.actor = "cli"
	}

	profile := p.str("profile")
	if profile == "" {
		profile = e.defaultProfile
	}
	if profile == "" {
		profile = "prod"
	}
	if profile != "prod" {
		appdir.SetSuffix("-" + profile)
	} else {
		appdir.SetSuffix("")
	}

	if dd := p.str("data-dir"); dd != "" {
		if abs, err := filepath.Abs(dd); err == nil {
			e.dataDir = abs
			old, had := os.LookupEnv(appdir.EnvOverride)
			_ = os.Setenv(appdir.EnvOverride, abs)
			e.loadedAs = false
			e.restoreEnv = func() {
				if had {
					_ = os.Setenv(appdir.EnvOverride, old)
				} else {
					_ = os.Unsetenv(appdir.EnvOverride)
				}
			}
		}
	}
}
