package db

import (
	"database/sql"
	"fmt"
	"strings"
)

type defaultColumn struct {
	name        string
	color       string
	sortDefault string
}

type defaultData struct {
	columns      []defaultColumn
	categoryName string
}

var defaultsByLocale = map[string]defaultData{
	"es": {
		columns: []defaultColumn{
			{name: "Pendiente", color: "#EF4444"},
			{name: "En curso", color: "#F59E0B"},
			{name: "Hecho", color: "#10B981"},
		},
		categoryName: "Sin categoría",
	},
	"en": {
		columns: []defaultColumn{
			{name: "Pending", color: "#EF4444"},
			{name: "In progress", color: "#F59E0B"},
			{name: "Done", color: "#10B981"},
		},
		categoryName: "No category",
	},
	"pt": {
		columns: []defaultColumn{
			{name: "Pendente", color: "#EF4444"},
			{name: "Em andamento", color: "#F59E0B"},
			{name: "Concluído", color: "#10B981"},
		},
		categoryName: "Sem categoria",
	},
}

func normalizeDefaultLocale(locale string) string {
	lang := strings.ToLower(strings.TrimSpace(locale))
	if i := strings.IndexAny(lang, "-_"); i >= 0 {
		lang = lang[:i]
	}
	if _, ok := defaultsByLocale[lang]; ok {
		return lang
	}
	return "en"
}

// EnsureDefaults creates the initial columns and default category (ID 1) when
// the database has none. It runs at startup on a fresh database, using the
// initial UI locale (es/en/pt, English fallback), and is a no-op afterwards.
// Default columns are only seeded on a fresh database (no columns and no
// categories), so deleting every column does not resurrect them on restart.
func (d *DB) EnsureDefaults(locale string) error {
	defaults := defaultsByLocale[normalizeDefaultLocale(locale)]

	return d.withTx(func(tx *sql.Tx) error {
		var columnCount, categoryCount int
		if err := tx.QueryRow("SELECT COUNT(*) FROM columns").Scan(&columnCount); err != nil {
			return fmt.Errorf("count columns: %w", err)
		}
		if err := tx.QueryRow("SELECT COUNT(*) FROM categories").Scan(&categoryCount); err != nil {
			return fmt.Errorf("count categories: %w", err)
		}
		if columnCount == 0 && categoryCount == 0 {
			for i, col := range defaults.columns {
				if _, err := tx.Exec(
					"INSERT INTO columns (id, name, position, color, sort_default) VALUES (?, ?, ?, ?, ?)",
					i+1, col.name, i, col.color, col.sortDefault,
				); err != nil {
					return fmt.Errorf("insert default column %q: %w", col.name, err)
				}
			}
		}

		if categoryCount == 0 {
			if _, err := tx.Exec(
				"INSERT INTO categories (id, name, color, icon) VALUES (1, ?, '#6B7280', '📋')",
				defaults.categoryName,
			); err != nil {
				return fmt.Errorf("insert default category: %w", err)
			}
		}
		return nil
	})
}
