package richtext

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type tokenKind int

const (
	tokText tokenKind = iota
	tokStart
	tokEnd
)

type htmlAttr struct {
	name  string
	value string
}

type htmlToken struct {
	kind      tokenKind
	name      string
	attrs     []htmlAttr
	text      string
	selfClose bool
}

var (
	reEntity     = regexp.MustCompile(`^&(#\d+|#x[0-9A-Fa-f]+|[A-Za-z][A-Za-z0-9]+);`)
	rePMType     = regexp.MustCompile(`^[a-z_]+$`)
	reLangClass  = regexp.MustCompile(`^language-[\w+#.-]+$`)
	reDigitsOnly = regexp.MustCompile(`^\d+$`)
)

// scanTokens tokenizes HTML into text/start/end tokens. In strict mode any
// malformed tag or attribute is an error; in lenient mode malformed markup is
// handled as plain text where possible.
func scanTokens(s string, strict bool) ([]htmlToken, error) {
	var toks []htmlToken
	i := 0
	for i < len(s) {
		if s[i] != '<' {
			start := i
			for i < len(s) && s[i] != '<' {
				i++
			}
			toks = append(toks, htmlToken{kind: tokText, text: s[start:i]})
			continue
		}
		// Comment.
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				if strict {
					return nil, fmt.Errorf("unclosed HTML comment")
				}
				i = len(s)
				continue
			}
			i += 4 + end + 3
			continue
		}
		// Declaration / processing instruction: dropped.
		if strings.HasPrefix(s[i:], "<!") || strings.HasPrefix(s[i:], "<?") {
			end := strings.IndexByte(s[i+2:], '>')
			if end < 0 {
				if strict {
					return nil, fmt.Errorf("unclosed HTML declaration")
				}
				i = len(s)
				continue
			}
			i += 2 + end + 1
			continue
		}
		// Closing tag.
		if i+1 < len(s) && s[i+1] == '/' {
			j := i + 2
			nameStart := j
			for j < len(s) && isTagNameChar(s[j]) {
				j++
			}
			name := strings.ToLower(s[nameStart:j])
			if name == "" {
				if strict {
					return nil, fmt.Errorf("invalid closing tag")
				}
				toks = append(toks, htmlToken{kind: tokText, text: "<"})
				i++
				continue
			}
			for j < len(s) && isSpaceByte(s[j]) {
				j++
			}
			if j >= len(s) || s[j] != '>' {
				if strict {
					return nil, fmt.Errorf("malformed closing tag </%s>", name)
				}
				i = j
				continue
			}
			toks = append(toks, htmlToken{kind: tokEnd, name: name})
			i = j + 1
			continue
		}
		// Opening tag.
		if i+1 < len(s) && isASCIILetter(s[i+1]) {
			j := i + 1
			nameStart := j
			for j < len(s) && isTagNameChar(s[j]) {
				j++
			}
			name := strings.ToLower(s[nameStart:j])
			var attrs []htmlAttr
			selfClose := false
			malformed := false
			for j < len(s) {
				for j < len(s) && isSpaceByte(s[j]) {
					j++
				}
				if j >= len(s) {
					malformed = true
					break
				}
				if s[j] == '>' {
					j++
					break
				}
				if s[j] == '/' && j+1 < len(s) && s[j+1] == '>' {
					selfClose = true
					j += 2
					break
				}
				// Attribute name.
				attrStart := j
				for j < len(s) && isAttrNameChar(s[j]) {
					j++
				}
				if attrStart == j {
					malformed = true
					break
				}
				attrName := strings.ToLower(s[attrStart:j])
				for j < len(s) && isSpaceByte(s[j]) {
					j++
				}
				value := ""
				if j < len(s) && s[j] == '=' {
					j++
					for j < len(s) && isSpaceByte(s[j]) {
						j++
					}
					if j >= len(s) {
						malformed = true
						break
					}
					switch s[j] {
					case '"', '\'':
						quote := s[j]
						j++
						valStart := j
						for j < len(s) && s[j] != quote {
							j++
						}
						if j >= len(s) {
							malformed = true
							break
						}
						value = s[valStart:j]
						j++
					default:
						valStart := j
						for j < len(s) && !isSpaceByte(s[j]) && s[j] != '>' && s[j] != '/' {
							j++
						}
						value = s[valStart:j]
					}
				}
				attrs = append(attrs, htmlAttr{name: attrName, value: value})
			}
			if malformed {
				if strict {
					return nil, fmt.Errorf("malformed tag <%s>", name)
				}
				toks = append(toks, htmlToken{kind: tokText, text: "<"})
				i++
				continue
			}
			toks = append(toks, htmlToken{kind: tokStart, name: name, attrs: attrs, selfClose: selfClose})
			i = j
			continue
		}
		// Literal '<' that does not start a tag.
		if strict {
			return nil, fmt.Errorf("unexpected '<' character in HTML")
		}
		toks = append(toks, htmlToken{kind: tokText, text: "<"})
		i++
	}
	return toks, nil
}

func isSpaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func isTagNameChar(b byte) bool {
	return isASCIILetter(b) || (b >= '0' && b <= '9') || b == '-' || b == ':'
}

func isAttrNameChar(b byte) bool {
	return isASCIILetter(b) || (b >= '0' && b <= '9') || b == '-' || b == '_' || b == ':'
}

var allowedTags = map[string]bool{
	"p": true, "h1": true, "h2": true, "h3": true,
	"strong": true, "em": true, "code": true, "pre": true,
	"blockquote": true, "ul": true, "ol": true, "li": true,
	"a": true, "table": true, "tbody": true, "thead": true,
	"tr": true, "th": true, "td": true, "img": true, "hr": true, "br": true,
}

var voidTags = map[string]bool{"br": true, "hr": true, "img": true}

var htmlEntityRe = regexp.MustCompile(`^&(#\d+|#x[0-9A-Fa-f]+|[A-Za-z][A-Za-z0-9]+);`)

func escapeHTMLText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		switch s[i] {
		case '&':
			if m := htmlEntityRe.FindString(s[i:]); m != "" {
				b.WriteString(m)
				i += len(m)
			} else {
				b.WriteString("&amp;")
				i++
			}
		case '<':
			b.WriteString("&lt;")
			i++
		case '>':
			b.WriteString("&gt;")
			i++
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

// SanitizeHTML validates raw HTML against the editor's canonical schema. Any
// unknown element, attribute or out-of-policy URL is rejected with an error
// (it never silently rewrites the document).
func SanitizeHTML(src string) (string, error) {
	toks, err := scanTokens(src, true)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	var stack []string

	writeStart := func(name string, attrs []htmlAttr) {
		out.WriteString("<" + name)
		for _, a := range attrs {
			out.WriteString(` ` + a.name + `="` + escapeAttrValue(a.value) + `"`)
		}
		out.WriteString(">")
	}

	for _, t := range toks {
		switch t.kind {
		case tokText:
			out.WriteString(escapeHTMLText(t.text))
		case tokStart:
			if !allowedTags[t.name] {
				return "", fmt.Errorf("HTML tag not allowed: <%s>", t.name)
			}
			attrs, err := sanitizeAttrs(t.name, t.attrs)
			if err != nil {
				return "", err
			}
			if voidTags[t.name] {
				if !t.selfClose {
					// HTML5 void elements have no closing tag; tolerate and emit
					// the canonical form either way.
				}
				writeStart(t.name, attrs)
				continue
			}
			if t.selfClose {
				writeStart(t.name, attrs)
				out.WriteString("</" + t.name + ">")
				continue
			}
			writeStart(t.name, attrs)
			stack = append(stack, t.name)
		case tokEnd:
			if !allowedTags[t.name] {
				return "", fmt.Errorf("HTML tag not allowed: </%s>", t.name)
			}
			if voidTags[t.name] {
				return "", fmt.Errorf("tag <%s> cannot be closed", t.name)
			}
			if len(stack) == 0 || stack[len(stack)-1] != t.name {
				return "", fmt.Errorf("unbalanced HTML close: </%s>", t.name)
			}
			stack = stack[:len(stack)-1]
			out.WriteString("</" + t.name + ">")
		}
	}
	if len(stack) > 0 {
		return "", fmt.Errorf("unclosed HTML tag: <%s>", stack[len(stack)-1])
	}
	return out.String(), nil
}

// sanitizeAttrs validates the attributes of one allowed element and returns
// them in canonical (sorted) order.
func sanitizeAttrs(tag string, attrs []htmlAttr) ([]htmlAttr, error) {
	seen := map[string]bool{}
	var clean []htmlAttr
	for _, a := range attrs {
		if seen[a.name] {
			return nil, fmt.Errorf("duplicate attribute %q on <%s>", a.name, tag)
		}
		seen[a.name] = true
		value, err := validateAttr(tag, a.name, a.value)
		if err != nil {
			return nil, err
		}
		clean = append(clean, htmlAttr{name: a.name, value: value})
	}
	// Required attributes.
	switch tag {
	case "img":
		if !seen["src"] {
			return nil, fmt.Errorf("<img> requires the src attribute")
		}
	}
	sort.Slice(clean, func(i, j int) bool { return clean[i].name < clean[j].name })
	return clean, nil
}

func validateAttr(tag, name, value string) (string, error) {
	bad := func() (string, error) {
		return "", fmt.Errorf("attribute not allowed %s=%q on <%s>", name, value, tag)
	}
	if name == "data-pm-type" {
		if !rePMType.MatchString(value) {
			return bad()
		}
		return value, nil
	}
	switch name {
	case "class":
		switch {
		case tag == "ul" && value == "pm-check-list":
			return value, nil
		case tag == "table" && value == "pm-table":
			return value, nil
		case tag == "img" && value == "pm-block-image":
			return value, nil
		case tag == "code" && reLangClass.MatchString(value):
			return value, nil
		}
		return bad()
	case "href":
		if tag != "a" {
			return bad()
		}
		href, err := ValidateHref(value)
		if err != nil {
			return "", err
		}
		return href, nil
	case "src":
		if tag != "img" {
			return bad()
		}
		src, err := ValidateImageSrc(value)
		if err != nil {
			return "", err
		}
		return src, nil
	case "alt", "title":
		if tag != "img" && !(name == "title" && tag == "a") {
			return bad()
		}
		return value, nil
	case "data-width":
		if tag != "img" && tag != "table" {
			return bad()
		}
		switch value {
		case "25", "50", "75", "100":
			return value, nil
		}
		return bad()
	case "data-align":
		if tag != "img" && tag != "table" && tag != "td" && tag != "th" {
			return bad()
		}
		switch value {
		case "left", "center", "right":
			return value, nil
		}
		return bad()
	case "data-checked":
		if tag != "li" || (value != "true" && value != "false") {
			return bad()
		}
		return value, nil
	case "data-indent":
		if tag != "li" {
			return bad()
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 || n > 8 {
			return bad()
		}
		return strconv.Itoa(n), nil
	case "start":
		if tag != "ol" {
			return bad()
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 1000000 {
			return bad()
		}
		return strconv.Itoa(n), nil
	case "colspan", "rowspan":
		if tag != "td" && tag != "th" {
			return bad()
		}
		if !reDigitsOnly.MatchString(value) {
			return bad()
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 100 {
			return bad()
		}
		return strconv.Itoa(n), nil
	case "draggable":
		if tag != "img" || (value != "true" && value != "false") {
			return bad()
		}
		return value, nil
	case "data-language":
		if tag != "pre" {
			return bad()
		}
		if !reLang.MatchString(value) {
			return bad()
		}
		return value, nil
	}
	return bad()
}

func escapeAttrValue(v string) string {
	v = strings.ReplaceAll(v, "&", "&amp;")
	v = strings.ReplaceAll(v, `"`, "&#34;")
	v = strings.ReplaceAll(v, "<", "&lt;")
	v = strings.ReplaceAll(v, ">", "&gt;")
	return v
}
