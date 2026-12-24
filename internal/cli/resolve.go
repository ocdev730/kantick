package cli

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"task-todo/internal/models"
	"task-todo/internal/service"
)

// normalizeName lowercases, strips common diacritics and collapses spaces so
// column/category names can be matched without worrying about case/accents.
func normalizeName(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		switch r {
		case 'á', 'à', 'ä', 'â':
			r = 'a'
		case 'é', 'è', 'ë', 'ê':
			r = 'e'
		case 'í', 'ì', 'ï', 'î':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û':
			r = 'u'
		case 'ñ':
			r = 'n'
		case 'ç':
			r = 'c'
		}
		if unicode.IsSpace(r) {
			if prevSpace {
				continue
			}
			prevSpace = true
			b.WriteByte(' ')
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return b.String()
}

// listColumns fetches all columns.
func (e *env) listColumns(svc *service.Service) ([]models.Column, error) {
	cols, err := svc.GetColumns()
	if err != nil {
		return nil, mapServiceErr(err)
	}
	return cols, nil
}

// listCategories fetches all categories.
func (e *env) listCategories(svc *service.Service) ([]models.Category, error) {
	cats, err := svc.GetCategories()
	if err != nil {
		return nil, mapServiceErr(err)
	}
	return cats, nil
}

// resolveColumn resolves a column reference: numeric ID, alias, or
// normalized name. Errors carry the available choices.
func (e *env) resolveColumn(svc *service.Service, cols []models.Column, ref string) (*models.Column, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, usageErr("empty column reference").withChoices(columnChoices(cols))
	}
	// 1. Numeric ID.
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil {
		for i := range cols {
			if cols[i].ID == id {
				return &cols[i], nil
			}
		}
		return nil, newErr("COLUMN_NOT_FOUND", 2, "column %d does not exist", id).
			withHint("use kantick board --json to see the available columns").
			withChoices(columnChoices(cols))
	}
	// 2. Alias.
	aliases, aerr := e.loadAliases()
	if aerr != nil {
		return nil, aerr
	}
	if id, ok := aliases[normalizeAliasName(ref)]; ok {
		for i := range cols {
			if cols[i].ID == id {
				return &cols[i], nil
			}
		}
		return nil, newErr("ALIAS_STALE", 1, "alias %q points to column %d, which no longer exists", ref, id).
			withHint("remove it with: kantick alias rm %s --yes", normalizeAliasName(ref)).
			withChoices(columnChoices(cols))
	}
	// 3. Normalized name (ambiguous if duplicated).
	norm := normalizeName(ref)
	var matches []models.Column
	for i := range cols {
		if normalizeName(cols[i].Name) == norm {
			matches = append(matches, cols[i])
		}
	}
	switch len(matches) {
	case 0:
		return nil, newErr("COLUMN_NOT_FOUND", 2, "no column matches %q", ref).
			withHint("use the ID, an alias or the exact name (kantick board --json)").
			withChoices(columnChoices(cols))
	case 1:
		return &matches[0], nil
	default:
		return nil, newErr("AMBIGUOUS_COLUMN", 1, "several columns match %q", ref).
			withHint("use the column ID").
			withChoices(columnChoices(matches))
	}
}

// resolveCategory resolves a category reference: numeric ID or normalized name.
func (e *env) resolveCategory(svc *service.Service, cats []models.Category, ref string) (*models.Category, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, usageErr("empty category reference").withChoices(categoryChoices(cats))
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil {
		for i := range cats {
			if cats[i].ID == id {
				return &cats[i], nil
			}
		}
		return nil, newErr("CATEGORY_NOT_FOUND", 2, "category %d does not exist", id).
			withHint("use kantick categories list --json").
			withChoices(categoryChoices(cats))
	}
	norm := normalizeName(ref)
	var matches []models.Category
	for i := range cats {
		if normalizeName(cats[i].Name) == norm {
			matches = append(matches, cats[i])
		}
	}
	switch len(matches) {
	case 0:
		return nil, newErr("CATEGORY_NOT_FOUND", 2, "no category matches %q", ref).
			withHint("use kantick categories list --json").
			withChoices(categoryChoices(cats))
	case 1:
		return &matches[0], nil
	default:
		return nil, newErr("AMBIGUOUS_CATEGORY", 1, "several categories match %q", ref).
			withHint("use the category ID").
			withChoices(categoryChoices(matches))
	}
}

// columnDisplay returns the column name for a nullable column ID.
func columnDisplay(cols []models.Column, id *int64) string {
	if id == nil {
		return "Backlog"
	}
	for _, c := range cols {
		if c.ID == *id {
			return c.Name
		}
	}
	return fmt.Sprintf("#%d", *id)
}
