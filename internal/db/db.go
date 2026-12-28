// Package db provides a SQLite-backed data access layer for the application.
package db

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strings"

	"modernc.org/sqlite"
)

// plainTextSQLFunc is the name of the custom SQL function that strips HTML tags.
const plainTextSQLFunc = "strip_html"

// blockTags are the tags whose boundary separates words in the visible text.
var blockTags = map[string]bool{
	"p": true, "div": true, "br": true, "li": true, "ul": true, "ol": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"blockquote": true, "pre": true, "table": true, "tr": true, "td": true,
	"th": true, "section": true, "article": true, "header": true, "footer": true,
	"hr": true,
}

func init() {
	// Descriptions are stored as sanitized HTML (rich text editor). Without
	// this, `LIKE '%term%'` would match tag names (`p`, `strong`, `pm-check-list`)
	// and any task with a paragraph would match almost any search.
	//
	// Registered from `init` because the driver only applies registrations to
	// connections opened afterwards. A duplicate registration (another package
	// claiming `strip_html`) is a programming error, hence the panicking variant.
	sqlite.MustRegisterDeterministicScalarFunction(
		plainTextSQLFunc,
		1,
		func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			s, ok := args[0].(string)
			if !ok {
				// NULL description or a non-text value: nothing to search.
				return "", nil
			}
			return StripHTML(s), nil
		},
	)
}

// StripHTML removes HTML tags and decodes the few entities the editor emits,
// so stored rich text can be searched by its visible text.
//
// Block-level tags become a space (so `<p>foo</p><p>bar</p>` reads "foo bar"),
// while inline tags (`strong`, `em`, `a`, `code`…) are removed without breaking
// the word (`des<strong>pliegue</strong>` stays "despliegue").
func StripHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	tagName := make([]byte, 0, 12)
	inTag := false
	closing := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
			closing = false
			tagName = tagName[:0]
		case r == '>':
			inTag = false
			name := string(tagName)
			if closing && blockTags[name] {
				b.WriteByte(' ')
			}
		case inTag:
			if r == '/' && len(tagName) == 0 {
				closing = true
				continue
			}
			if !closing && (r == ' ' || r == '\t' || r == '\n' || r == '\r') {
				continue
			}
			if r >= 'A' && r <= 'Z' {
				r += 'a' - 'A'
			}
			tagName = append(tagName, byte(r))
		default:
			b.WriteRune(r)
		}
	}
	out := b.String()
	replacer := strings.NewReplacer(
		"&nbsp;", " ",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", "\"",
		"&#39;", "'",
		"&amp;", "&",
	)
	// Tags on both sides of a block leave double spaces behind; collapse them so
	// the result reads like the visible text.
	return strings.Join(strings.Fields(replacer.Replace(out)), " ")
}

// AllRichText returns every stored rich text value (task descriptions and
// audit-log values) so attachment cleanup can find referenced files.
func (d *DB) AllRichText() ([]string, error) {
	rows, err := d.conn.Query(
		`SELECT COALESCE(description, '') FROM tasks
		 UNION ALL SELECT COALESCE(old_value, '') FROM task_changes
		 UNION ALL SELECT COALESCE(new_value, '') FROM task_changes`,
	)
	if err != nil {
		return nil, fmt.Errorf("query rich text: %w", err)
	}
	defer rows.Close()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("scan rich text: %w", err)
		}
		if value != "" {
			values = append(values, value)
		}
	}
	return values, rows.Err()
}

// DB wraps a SQLite connection and provides domain-specific query methods.
type DB struct {
	conn *sql.DB

	// actor is recorded in the audit log for mutations performed through this
	// DB handle. The CLI sets it per invocation; the GUI leaves it empty (local
	// UI). The GUI shares one DB across concurrent requests, so it never mutates
	// actor after construction.
	actor string
}

// SetActor sets the identity recorded in audit entries created from now on.
// Only single-threaded CLI invocations use it. Names are normalized to
// UPPERCASE (trimmed) so they match the stored assignee values.
func (d *DB) SetActor(actor string) {
	d.actor = strings.ToUpper(strings.TrimSpace(actor))
}

// New opens a SQLite database at the given path and configures connection settings.
// Use ":memory:" for an in-memory database (useful in tests).
func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// SQLite PRAGMAs (foreign_keys, busy_timeout) are per-connection. Keeping a
	// single pooled connection guarantees every query runs with the settings
	// applied below instead of silently falling back to defaults on new conns.
	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)

	// Enable WAL mode for better concurrency
	if _, err := conn.Exec("PRAGMA journal_mode=WAL"); err != nil {
		conn.Close()
		return nil, fmt.Errorf("set WAL mode: %w", err)
	}

	// Set busy timeout to avoid "database is locked" errors
	if _, err := conn.Exec("PRAGMA busy_timeout=5000"); err != nil {
		conn.Close()
		return nil, fmt.Errorf("set busy_timeout: %w", err)
	}

	// Enable foreign key enforcement
	if _, err := conn.Exec("PRAGMA foreign_keys=ON"); err != nil {
		conn.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	return &DB{conn: conn}, nil
}

// Close shuts down the database connection.
func (d *DB) Close() error {
	return d.conn.Close()
}

// withTx runs fn in a transaction: it commits when fn succeeds and rolls back
// when fn or the commit fails.
func (d *DB) withTx(fn func(*sql.Tx) error) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
