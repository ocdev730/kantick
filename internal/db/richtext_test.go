package db

import (
	"testing"

	"task-todo/internal/models"
)

func TestStripHTML(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain text", "hola mundo", "hola mundo"},
		{"paragraph tags", `<p data-pm-type="paragraph">comprar pan</p>`, "comprar pan"},
		{"block boundaries become spaces", "<p>foo</p><p>bar</p>", "foo bar"},
		{"inline tags keep the word", "<p>des<strong>pliegue</strong></p>", "despliegue"},
		{"list items", "<ul><li>uno</li><li>dos</li></ul>", "uno dos"},
		{"inline marks", "<p>Un <strong>texto</strong> y <em>otro</em></p>", "Un texto y otro"},
		{"empty", "", ""},
		{"entities", "a &lt; b &amp; c", "a < b & c"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := StripHTML(tc.in); got != tc.want {
				t.Errorf("StripHTML(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// Search must match the visible text of an HTML description, not the tag names.
func TestSearchIgnoresHTMLTags(t *testing.T) {
	d := setupTestDB(t)

	if _, err := d.CreateTask(models.Task{
		Title:        "Sin relación",
		Description:  `<p data-pm-type="paragraph">Notas sobre despliegue</p>`,
		ColumnID:     int64Ptr(1),
		CategoryID:   1,
		StartDate:    "2025-01-01",
		EndDate:      "2025-01-10",
		TotalSeconds: 3600,
	}); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}

	// "paragraph" only appears as an attribute/tag: the task must not match.
	found, _, err := d.GetBoardTasks(models.TaskFilter{Search: "paragraph"})
	if err != nil {
		t.Fatalf("GetTasks(paragraph): %v", err)
	}
	if len(found) != 0 {
		t.Errorf("search by tag name matched %d tasks, want 0", len(found))
	}

	// The visible text must match it.
	found, _, err = d.GetBoardTasks(models.TaskFilter{Search: "despliegue"})
	if err != nil {
		t.Fatalf("GetTasks(despliegue): %v", err)
	}
	if len(found) != 1 {
		t.Errorf("search by visible text matched %d tasks, want 1", len(found))
	}
}
