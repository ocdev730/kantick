package richtext

import (
	"html"
	"strings"
)

type docNode struct {
	tag      string // "" for text/root
	attrs    map[string]string
	text     string
	children []*docNode
}

func (n *docNode) attr(name string) string {
	if n.attrs == nil {
		return ""
	}
	return n.attrs[name]
}

// parseLoose builds a best-effort DOM tree from stored HTML for read-only
// rendering (markdown/text). Unknown or malformed markup is tolerated.
func parseLoose(src string) *docNode {
	root := &docNode{}
	stack := []*docNode{root}
	appendText := func(text string) {
		if text == "" {
			return
		}
		parent := stack[len(stack)-1]
		if len(parent.children) > 0 {
			last := parent.children[len(parent.children)-1]
			if last.tag == "" {
				last.text += text
				return
			}
		}
		parent.children = append(parent.children, &docNode{text: text})
	}
	toks, _ := scanTokens(src, false)
	for _, t := range toks {
		parent := stack[len(stack)-1]
		switch t.kind {
		case tokText:
			appendText(html.UnescapeString(t.text))
		case tokStart:
			node := &docNode{tag: t.name, attrs: map[string]string{}}
			for _, a := range t.attrs {
				node.attrs[a.name] = a.value
			}
			parent.children = append(parent.children, node)
			if !voidTags[t.name] && !t.selfClose {
				stack = append(stack, node)
			}
		case tokEnd:
			// Pop to the matching tag if present; ignore stray ends.
			for idx := len(stack) - 1; idx > 0; idx-- {
				if stack[idx].tag == t.name {
					stack = stack[:idx]
					break
				}
			}
		}
	}
	return root
}

// CountBlocks returns the number of top-level blocks in the stored HTML.
func CountBlocks(src string) int {
	root := parseLoose(src)
	return len(root.children)
}

// HTMLToText returns the visible text of stored HTML (block boundaries become
// spaces).
func HTMLToText(src string) string {
	root := parseLoose(src)
	var b strings.Builder
	var walk func(n *docNode)
	walk = func(n *docNode) {
		if n.tag == "" {
			if len(n.children) == 0 {
				b.WriteString(n.text)
				return
			}
			for _, c := range n.children {
				walk(c)
			}
			return
		}
		if n.tag == "br" {
			b.WriteByte(' ')
			return
		}
		block := isBlockNode(n.tag)
		if block {
			b.WriteByte(' ')
		}
		for _, c := range n.children {
			walk(c)
		}
		if block {
			b.WriteByte(' ')
		}
	}
	walk(root)
	return strings.Join(strings.Fields(b.String()), " ")
}

func isBlockNode(tag string) bool {
	switch tag {
	case "p", "div", "h1", "h2", "h3", "h4", "h5", "h6", "li", "ul", "ol",
		"blockquote", "pre", "table", "tr", "td", "th", "hr", "section",
		"article", "header", "footer":
		return true
	}
	return false
}

// HTMLToMarkdown renders stored HTML to a readable Markdown approximation.
// This is a read-only view: constructs the CLI cannot express (merged cells,
// custom widths/alignments) are simplified.
func HTMLToMarkdown(src string) string {
	root := parseLoose(src)
	md := renderDocMarkdown(root)
	md = strings.TrimSpace(md)
	for strings.Contains(md, "\n\n\n") {
		md = strings.ReplaceAll(md, "\n\n\n", "\n\n")
	}
	if md == "" {
		return ""
	}
	return md + "\n"
}

func renderDocMarkdown(n *docNode) string {
	return renderNodes(n.children)
}

func renderNodes(nodes []*docNode) string {
	var b strings.Builder
	for _, c := range nodes {
		b.WriteString(renderNode(c))
	}
	return b.String()
}

func renderInlineNodes(nodes []*docNode) string {
	var b strings.Builder
	for _, c := range nodes {
		b.WriteString(renderNode(c))
	}
	return b.String()
}

func renderNode(n *docNode) string {
	if n.tag == "" {
		return n.text
	}
	switch n.tag {
	case "p":
		return renderInlineNodes(n.children) + "\n\n"
	case "h1", "h2", "h3":
		level := int(n.tag[1] - '0')
		return strings.Repeat("#", level) + " " + renderInlineNodes(n.children) + "\n\n"
	case "strong":
		return "**" + renderInlineNodes(n.children) + "**"
	case "em":
		return "*" + renderInlineNodes(n.children) + "*"
	case "code":
		return "`" + textContent(n) + "`"
	case "a":
		return "[" + renderInlineNodes(n.children) + "](" + n.attr("href") + ")"
	case "img":
		return "![" + n.attr("alt") + "](" + n.attr("src") + ")"
	case "br":
		return "  \n"
	case "hr":
		return "---\n\n"
	case "blockquote":
		inner := strings.TrimSpace(renderNodes(n.children))
		lines := strings.Split(inner, "\n")
		for i, l := range lines {
			lines[i] = "> " + l
		}
		return strings.Join(lines, "\n") + "\n\n"
	case "pre":
		lang := n.attr("data-language")
		for _, c := range n.children {
			if c.tag == "code" {
				if cls := c.attr("class"); strings.HasPrefix(cls, "language-") {
					lang = strings.TrimPrefix(cls, "language-")
				}
			}
		}
		return "```" + lang + "\n" + textContent(n) + "\n```\n\n"
	case "ul", "ol":
		return renderListMarkdown(n)
	case "table":
		return renderTableMarkdown(n)
	case "tbody", "thead", "tr", "td", "th", "li", "div":
		return renderNodes(n.children)
	}
	return renderNodes(n.children)
}

func renderListMarkdown(n *docNode) string {
	var b strings.Builder
	ordered := n.tag == "ol"
	index := 1
	for _, item := range n.children {
		if item.tag != "li" {
			continue
		}
		content := strings.ReplaceAll(renderNodes(item.children), "\n", " ")
		content = strings.Join(strings.Fields(content), " ")
		prefix := "- "
		if ordered {
			prefix = ""
			prefix = itoa(index) + ". "
			index++
		}
		if item.attr("data-checked") != "" {
			box := "[ ]"
			if item.attr("data-checked") == "true" {
				box = "[x]"
			}
			prefix = "- " + box + " "
		}
		b.WriteString(prefix + content + "\n")
	}
	b.WriteString("\n")
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	pos := len(buf)
	for n > 0 {
		pos--
		buf[pos] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func renderTableMarkdown(t *docNode) string {
	var rows [][]*docNode
	collectRows(t, &rows)
	if len(rows) == 0 {
		return ""
	}
	var b strings.Builder
	cols := 0
	for _, r := range rows {
		if len(r) > cols {
			cols = len(r)
		}
	}
	writeRow := func(cells []*docNode, header bool) {
		b.WriteString("|")
		for i := 0; i < cols; i++ {
			content := ""
			if i < len(cells) {
				content = renderInlineNodes(cells[i].children)
				content = strings.Join(strings.Fields(strings.ReplaceAll(content, "\n", " ")), " ")
				content = strings.ReplaceAll(content, "|", "\\|")
			}
			b.WriteString(" " + content + " |")
		}
		b.WriteString("\n")
		_ = header
	}
	writeRow(rows[0], true)
	b.WriteString("|")
	for i := 0; i < cols; i++ {
		align := ""
		if i < len(rows[0]) {
			align = rows[0][i].attr("data-align")
		}
		switch align {
		case "center":
			b.WriteString(" :---: |")
		case "right":
			b.WriteString(" ---: |")
		case "left":
			b.WriteString(" :--- |")
		default:
			b.WriteString(" --- |")
		}
	}
	b.WriteString("\n")
	for _, r := range rows[1:] {
		writeRow(r, false)
	}
	b.WriteString("\n")
	return b.String()
}

func collectRows(t *docNode, rows *[][]*docNode) {
	if t.tag == "tr" {
		var cells []*docNode
		for _, c := range t.children {
			if c.tag == "td" || c.tag == "th" {
				cells = append(cells, c)
			}
		}
		*rows = append(*rows, cells)
		return
	}
	for _, c := range t.children {
		collectRows(c, rows)
	}
}

func textContent(n *docNode) string {
	var b strings.Builder
	var walk func(*docNode)
	walk = func(node *docNode) {
		if node.tag == "" {
			b.WriteString(node.text)
			return
		}
		if node.tag == "br" {
			b.WriteByte('\n')
			return
		}
		for _, c := range node.children {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}
