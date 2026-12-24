// Package richtext converts CLI rich-text input (Markdown subset or plain
// text) into the canonical HTML subset understood by the vendored editor
// (text-rich-editor-ts), and sanitizes/renders stored HTML back for the CLI.
package richtext

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// Options configures Markdown/HTML rendering.
type Options struct {
	// ImageResolver receives a local image reference (relative or absolute
	// path) found in Markdown and must return the final image src (normally an
	// /attachments/<hash>.<ext> URL). When nil, local images are rejected.
	ImageResolver func(src string) (string, error)
}

var (
	reHeading   = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	reHR        = regexp.MustCompile(`^\s{0,3}(?:-[ \t]*-[ \t]*-[ \t-]*|\*[ \t]*\*[ \t]*\*[ \t*]*|_[ \t]*_[ \t]*_[ \t_]*)$`)
	reULItem    = regexp.MustCompile(`^\s*[-*+]\s+(.*)$`)
	reOLItem    = regexp.MustCompile(`^\s*(\d+)[.)]\s+(.*)$`)
	reCheckItem = regexp.MustCompile(`^\s*[-*+]\s+\[([ xX])\]\s+(.*)$`)
	reTableSep  = regexp.MustCompile(`^\s*\|?\s*:?-{3,}:?\s*(?:\|\s*:?-{3,}:?\s*)*\|?\s*$`)
	reLang      = regexp.MustCompile(`^[\w+#.-]+$`)
	reScheme    = regexp.MustCompile(`^[a-z][a-z0-9+.-]*:`)
	reHrefOK    = regexp.MustCompile(`(?i)^(https?:|mailto:|#|/|\./|\.\./)`)
	reAttachURL = regexp.MustCompile(`^/attachments/[a-f0-9]{64}\.(png|jpg|jpeg|gif|webp)$`)
	reDataImage = regexp.MustCompile(`(?i)^data:image/(png|jpe?g|gif|webp);base64,[a-z0-9+/=]+$`)
	reImageURL  = regexp.MustCompile(`(?i)^https?://`)
	reRelPath   = regexp.MustCompile(`^(?:/|\.{1,2}/)?[^\s"'<>]+$`)
)

// ValidateHref mirrors the frontend sanitizeHref policy.
func ValidateHref(href string) (string, error) {
	t := strings.TrimSpace(href)
	if t == "" || strings.ContainsAny(t, " \t\r\n\"'<>") {
		return "", fmt.Errorf("invalid link href %q", href)
	}
	if strings.HasPrefix(t, "//") {
		return "", fmt.Errorf("link href %q is not allowed", href)
	}
	if reHrefOK.MatchString(t) || !strings.Contains(t, ":") {
		return t, nil
	}
	return "", fmt.Errorf("link href %q is not allowed", href)
}

// ValidateImageSrc mirrors the frontend sanitizeImageSrc policy.
func ValidateImageSrc(src string) (string, error) {
	t := strings.TrimSpace(src)
	if t == "" || strings.ContainsAny(t, " \t\r\n\"'<>") {
		return "", fmt.Errorf("invalid image src %q", src)
	}
	if strings.HasPrefix(t, "//") {
		return "", fmt.Errorf("image src %q is not allowed", src)
	}
	if reImageURL.MatchString(t) || reDataImage.MatchString(t) || reAttachURL.MatchString(t) {
		return t, nil
	}
	if reScheme.MatchString(t) {
		return "", fmt.Errorf("image src %q is not allowed", src)
	}
	if reRelPath.MatchString(t) {
		return t, nil
	}
	return "", fmt.Errorf("image src %q is not allowed", src)
}

// isLocalRef reports whether src refers to a local file that must be uploaded.
func isLocalRef(src string) bool {
	if reImageURL.MatchString(src) || reDataImage.MatchString(src) || reAttachURL.MatchString(src) {
		return false
	}
	if strings.HasPrefix(src, "//") {
		return false
	}
	if len(src) >= 2 && src[1] == ':' && isASCIILetter(src[0]) {
		return true // Windows drive path
	}
	if reScheme.MatchString(src) {
		return false // some other scheme: let ValidateImageSrc reject it
	}
	return true
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func resolveImage(src string, opts Options) (string, error) {
	src = strings.TrimSpace(src)
	if src == "" {
		return "", fmt.Errorf("empty image src")
	}
	if isLocalRef(src) {
		if opts.ImageResolver == nil {
			return "", fmt.Errorf("local image %q has no attachment resolver available", src)
		}
		resolved, err := opts.ImageResolver(src)
		if err != nil {
			return "", err
		}
		src = resolved
	}
	return ValidateImageSrc(src)
}

// RenderText converts plain text to canonical HTML: one paragraph per
// blank-line separated block, with line breaks as <br>.
func RenderText(src string) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	blocks := splitParagraphs(src)
	if len(blocks) == 0 {
		return ""
	}
	var b strings.Builder
	for _, block := range blocks {
		b.WriteString(`<p data-pm-type="paragraph">`)
		for i, line := range strings.Split(block, "\n") {
			if i > 0 {
				b.WriteString("<br>")
			}
			b.WriteString(html.EscapeString(strings.TrimSpace(line)))
		}
		b.WriteString("</p>")
	}
	return b.String()
}

func splitParagraphs(src string) []string {
	lines := strings.Split(src, "\n")
	var blocks []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			blocks = append(blocks, strings.Join(cur, "\n"))
			cur = nil
		}
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	return blocks
}

// RenderMarkdown converts the supported Markdown subset to canonical HTML.
//
// Supported blocks: paragraphs, h1-h3, fenced code blocks, blockquotes,
// bullet/ordered/check lists, horizontal rules, GFM tables and images
// (standalone image = block image). Supported inline marks: bold, italic,
// inline code, links and images.
func RenderMarkdown(src string, opts Options) (string, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	lines := strings.Split(src, "\n")

	var b strings.Builder
	i := 0
	for i < len(lines) {
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}

		// Fenced code block.
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fence := strings.TrimSpace(line)
			lang := strings.TrimSpace(strings.TrimPrefix(fence, "```"))
			if lang != "" && !reLang.MatchString(lang) {
				return "", fmt.Errorf("invalid code block language %q", lang)
			}
			i++
			var code []string
			closed := false
			for i < len(lines) {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					closed = true
					i++
					break
				}
				code = append(code, lines[i])
				i++
			}
			if !closed {
				return "", fmt.Errorf("unclosed code block")
			}
			if lang != "" {
				b.WriteString(`<pre data-language="` + escapeAttr(lang) + `"><code>`)
			} else {
				b.WriteString("<pre><code>")
			}
			b.WriteString(html.EscapeString(strings.Join(code, "\n")))
			b.WriteString("</code></pre>")
			continue
		}

		// Heading.
		if m := reHeading.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			level := len(m[1])
			if level > 3 {
				return "", fmt.Errorf("heading h%d not supported (max h3)", level)
			}
			inner, err := renderInline(m[2], opts)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, "<h%d>%s</h%d>", level, inner, level)
			i++
			continue
		}

		// Horizontal rule (but not a table separator; those are consumed by
		// tables, and a bare "| --- |" line does not match reHR).
		if reHR.MatchString(line) {
			b.WriteString("<hr>")
			i++
			continue
		}

		// Blockquote.
		if strings.HasPrefix(strings.TrimSpace(line), ">") {
			var inner []string
			for i < len(lines) {
				trimmed := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(trimmed, ">") {
					break
				}
				inner = append(inner, strings.TrimSpace(strings.TrimPrefix(trimmed, ">")))
				i++
			}
			rendered, err := RenderMarkdown(strings.Join(inner, "\n"), opts)
			if err != nil {
				return "", err
			}
			b.WriteString("<blockquote>" + rendered + "</blockquote>")
			continue
		}

		// Checklists.
		if reCheckItem.MatchString(line) {
			b.WriteString(`<ul class="pm-check-list">`)
			for i < len(lines) {
				m := reCheckItem.FindStringSubmatch(lines[i])
				if m == nil {
					break
				}
				checked := m[1] == "x" || m[1] == "X"
				inner, err := renderInline(m[2], opts)
				if err != nil {
					return "", err
				}
				state := "false"
				if checked {
					state = "true"
				}
				b.WriteString(`<li data-checked="` + state + `"><p data-pm-type="paragraph">` + inner + `</p></li>`)
				i++
			}
			b.WriteString("</ul>")
			continue
		}

		// Bullet list.
		if reULItem.MatchString(line) {
			b.WriteString("<ul>")
			for i < len(lines) {
				if reCheckItem.MatchString(lines[i]) {
					break
				}
				m := reULItem.FindStringSubmatch(lines[i])
				if m == nil {
					break
				}
				inner, err := renderInline(m[1], opts)
				if err != nil {
					return "", err
				}
				b.WriteString(`<li><p data-pm-type="paragraph">` + inner + `</p></li>`)
				i++
			}
			b.WriteString("</ul>")
			continue
		}

		// Ordered list.
		if reOLItem.MatchString(line) {
			start := 1
			if m := reOLItem.FindStringSubmatch(line); m != nil {
				fmt.Sscanf(m[1], "%d", &start)
			}
			if start > 1 {
				fmt.Fprintf(&b, `<ol start="%d">`, start)
			} else {
				b.WriteString("<ol>")
			}
			for i < len(lines) {
				m := reOLItem.FindStringSubmatch(lines[i])
				if m == nil {
					break
				}
				inner, err := renderInline(m[2], opts)
				if err != nil {
					return "", err
				}
				b.WriteString(`<li><p data-pm-type="paragraph">` + inner + `</p></li>`)
				i++
			}
			b.WriteString("</ol>")
			continue
		}

		// Table: a header row followed by a separator row.
		if i+1 < len(lines) && strings.Contains(line, "|") && isTableSep(lines[i+1]) {
			rendered, next, err := renderTable(lines, i, opts)
			if err != nil {
				return "", err
			}
			b.WriteString(rendered)
			i = next
			continue
		}

		// Paragraph: join consecutive non-blank lines until another block starts.
		var para []string
		for i < len(lines) {
			if strings.TrimSpace(lines[i]) == "" {
				break
			}
			if len(para) > 0 && isBlockStart(lines, i) {
				break
			}
			para = append(para, strings.TrimSpace(lines[i]))
			i++
		}
		text := strings.Join(para, " ")
		if alt, src, title, ok := parseStandaloneImage(text); ok {
			resolved, err := resolveImage(src, opts)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&b, `<img class="pm-block-image" src="%s" alt="%s" title="%s" data-width="100" data-align="center" draggable="true">`,
				escapeAttr(resolved), escapeAttr(alt), escapeAttr(title))
			continue
		}
		inner, err := renderInline(text, opts)
		if err != nil {
			return "", err
		}
		b.WriteString(`<p data-pm-type="paragraph">` + inner + `</p>`)
	}

	return b.String(), nil
}

// isBlockStart reports whether lines[i] begins a non-paragraph block.
func isBlockStart(lines []string, i int) bool {
	trimmed := strings.TrimSpace(lines[i])
	switch {
	case strings.HasPrefix(trimmed, "```"):
		return true
	case reHeading.MatchString(trimmed):
		return true
	case reHR.MatchString(lines[i]):
		return true
	case strings.HasPrefix(trimmed, ">"):
		return true
	case reCheckItem.MatchString(lines[i]):
		return true
	case reULItem.MatchString(lines[i]):
		return true
	case reOLItem.MatchString(lines[i]):
		return true
	case strings.Contains(lines[i], "|") && i+1 < len(lines) && isTableSep(lines[i+1]):
		return true
	}
	return false
}

func renderTable(lines []string, start int, opts Options) (string, int, error) {
	header := splitTableRow(lines[start])
	sep := splitTableRow(lines[start+1])
	if len(sep) != len(header) {
		return "", start, fmt.Errorf("table separator row has %d columns, header has %d", len(sep), len(header))
	}
	aligns := make([]string, len(sep))
	for i, cell := range sep {
		c := strings.TrimSpace(cell)
		left := strings.HasPrefix(c, ":")
		right := strings.HasSuffix(c, ":")
		switch {
		case left && right:
			aligns[i] = "center"
		case right:
			aligns[i] = "right"
		case left:
			aligns[i] = "left"
		}
	}

	var b strings.Builder
	b.WriteString(`<table class="pm-table" data-width="100" data-align="left"><tbody>`)
	var headerCells strings.Builder
	for i, cell := range header {
		inner, err := renderInline(strings.TrimSpace(cell), opts)
		if err != nil {
			return "", start, err
		}
		headerCells.WriteString("<th")
		if aligns[i] != "" {
			headerCells.WriteString(` data-align="` + aligns[i] + `"`)
		}
		headerCells.WriteString(">" + inner + "</th>")
	}
	b.WriteString("<tr>" + headerCells.String() + "</tr>")

	i := start + 2
	for i < len(lines) {
		line := lines[i]
		if strings.TrimSpace(line) == "" || !strings.Contains(line, "|") {
			break
		}
		if isTableSep(line) {
			i++
			continue
		}
		cells := splitTableRow(line)
		if len(cells) > len(header) {
			return "", start, fmt.Errorf("table row has %d cells, header has %d", len(cells), len(header))
		}
		var row strings.Builder
		row.WriteString("<tr>")
		for c := 0; c < len(header); c++ {
			content := ""
			if c < len(cells) {
				content = strings.TrimSpace(cells[c])
			}
			inner, err := renderInline(content, opts)
			if err != nil {
				return "", start, err
			}
			row.WriteString("<td")
			if aligns[c] != "" {
				row.WriteString(` data-align="` + aligns[c] + `"`)
			}
			row.WriteString(">" + inner + "</td>")
		}
		row.WriteString("</tr>")
		b.WriteString(row.String())
		i++
	}
	b.WriteString("</tbody></table>")
	return b.String(), i, nil
}

// isTableSep reports whether a line is a GFM table separator (must contain a pipe).
func isTableSep(line string) bool {
	return strings.Contains(line, "|") && reTableSep.MatchString(line)
}

// splitTableRow splits a GFM table row into trimmed cells.
func splitTableRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

var reStandaloneImage = regexp.MustCompile(`^!\[([^\]]*)\]\((<[^>]+>|[^)\s]+)(?:\s+["']([^"']*)["'])?\)$`)

func parseStandaloneImage(text string) (alt, src, title string, ok bool) {
	m := reStandaloneImage.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return "", "", "", false
	}
	return m[1], strings.Trim(m[2], "<>"), m[3], true
}

// renderInline converts inline Markdown marks to HTML.
func renderInline(text string, opts Options) (string, error) {
	var b strings.Builder
	i := 0
	for i < len(text) {
		c := text[i]
		switch {
		case c == '\\' && i+1 < len(text):
			b.WriteString(html.EscapeString(string(text[i+1])))
			i += 2
		case c == '`':
			if end := strings.IndexByte(text[i+1:], '`'); end >= 0 {
				content := text[i+1 : i+1+end]
				b.WriteString("<code>" + html.EscapeString(content) + "</code>")
				i += end + 2
				continue
			}
			b.WriteString("`")
			i++
		case strings.HasPrefix(text[i:], "!["):
			if rendered, next, ok, err := parseInlineImage(text, i, opts); err != nil {
				return "", err
			} else if ok {
				b.WriteString(rendered)
				i = next
				continue
			}
			b.WriteString("!")
			i++
		case c == '[':
			if rendered, next, ok, err := parseInlineLink(text, i, opts); err != nil {
				return "", err
			} else if ok {
				b.WriteString(rendered)
				i = next
				continue
			}
			b.WriteString("[")
			i++
		case strings.HasPrefix(text[i:], "**") || strings.HasPrefix(text[i:], "__"):
			delim := text[i : i+2]
			if end := strings.Index(text[i+2:], delim); end >= 0 {
				inner, err := renderInline(text[i+2:i+2+end], opts)
				if err != nil {
					return "", err
				}
				b.WriteString("<strong>" + inner + "</strong>")
				i += 2 + end + 2
				continue
			}
			b.WriteString(html.EscapeString(delim))
			i += 2
		case c == '*' || c == '_':
			delim := text[i : i+1]
			if c == '_' && i > 0 && i+1 < len(text) && isWordByte(text[i-1]) && isWordByte(text[i+1]) {
				b.WriteString("_")
				i++
				continue
			}
			if end := strings.Index(text[i+1:], delim); end >= 0 && end > 0 {
				inner, err := renderInline(text[i+1:i+1+end], opts)
				if err != nil {
					return "", err
				}
				b.WriteString("<em>" + inner + "</em>")
				i += 1 + end + 1
				continue
			}
			b.WriteString(html.EscapeString(delim))
			i++
		default:
			// Accumulate plain text until the next special character.
			start := i
			i++
			for i < len(text) && !isInlineSpecial(text, i) {
				i++
			}
			b.WriteString(html.EscapeString(text[start:i]))
		}
	}
	return b.String(), nil
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func isInlineSpecial(text string, i int) bool {
	switch text[i] {
	case '\\', '`', '!', '[', '*', '_':
		return true
	}
	return false
}

// parseInlineLink parses "[text](href)" at position i.
func parseInlineLink(text string, i int, opts Options) (string, int, bool, error) {
	closeBracket := strings.IndexByte(text[i+1:], ']')
	if closeBracket < 0 {
		return "", 0, false, nil
	}
	after := i + 1 + closeBracket
	if after+1 >= len(text) || text[after+1] != '(' {
		return "", 0, false, nil
	}
	closeParen := strings.IndexByte(text[after+2:], ')')
	if closeParen < 0 {
		return "", 0, false, nil
	}
	label := text[i+1 : after]
	target := strings.TrimSpace(text[after+2 : after+2+closeParen])
	href, _, _ := splitTarget(target)
	href, err := ValidateHref(href)
	if err != nil {
		return "", 0, false, err
	}
	inner, err := renderInline(label, opts)
	if err != nil {
		return "", 0, false, err
	}
	next := after + 2 + closeParen + 1
	return `<a href="` + escapeAttr(href) + `">` + inner + "</a>", next, true, nil
}

// parseInlineImage parses "![alt](src)" at position i.
func parseInlineImage(text string, i int, opts Options) (string, int, bool, error) {
	closeBracket := strings.IndexByte(text[i+2:], ']')
	if closeBracket < 0 {
		return "", 0, false, nil
	}
	after := i + 2 + closeBracket
	if after+1 >= len(text) || text[after+1] != '(' {
		return "", 0, false, nil
	}
	closeParen := strings.IndexByte(text[after+2:], ')')
	if closeParen < 0 {
		return "", 0, false, nil
	}
	alt := text[i+2 : after]
	target := strings.TrimSpace(text[after+2 : after+2+closeParen])
	src, title, _ := splitTarget(target)
	resolved, err := resolveImage(src, opts)
	if err != nil {
		return "", 0, false, err
	}
	rendered := `<img src="` + escapeAttr(resolved) + `" alt="` + escapeAttr(alt) + `"`
	if title != "" {
		rendered += ` title="` + escapeAttr(title) + `"`
	}
	rendered += ">"
	next := after + 2 + closeParen + 1
	return rendered, next, true, nil
}

// splitTarget splits a Markdown target into (dest, title) handling <dest>.
func splitTarget(target string) (dest, title string, ok bool) {
	rest := target
	if strings.HasPrefix(rest, "<") {
		if end := strings.IndexByte(rest, '>'); end >= 0 {
			dest = rest[1:end]
			rest = strings.TrimSpace(rest[end+1:])
		} else {
			return target, "", false
		}
	} else {
		if sp := strings.IndexAny(rest, " \t"); sp >= 0 {
			dest = rest[:sp]
			rest = strings.TrimSpace(rest[sp+1:])
		} else {
			dest = rest
			rest = ""
		}
	}
	if len(rest) >= 2 && (rest[0] == '"' || rest[0] == '\'') && rest[len(rest)-1] == rest[0] {
		title = rest[1 : len(rest)-1]
	}
	return dest, title, true
}

func escapeAttr(v string) string {
	return html.EscapeString(v)
}
