package richtext

import (
	"strings"
	"testing"
)

func TestRenderMarkdownCanonical(t *testing.T) {
	md := "# Plan de release\n\n" +
		"Texto con **negrita**, *cursiva* y `código`, ver [docs](https://example.com).\n\n" +
		"- [ ] revisar tests\n- [x] actualizar changelog\n\n" +
		"- uno\n- dos\n\n" +
		"1. primero\n2. segundo\n\n" +
		"| Tarea | Estado |\n| --- | :---: |\n| Tests | ok |\n| Deploy | pendiente |\n\n" +
		"> Cita final\n\n" +
		"```go\nfmt.Println(\"hola\")\n```\n\n" +
		"---\n"
	got, err := RenderMarkdown(md, Options{})
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	want := `<h1>Plan de release</h1>` +
		`<p data-pm-type="paragraph">Texto con <strong>negrita</strong>, <em>cursiva</em> y <code>código</code>, ver <a href="https://example.com">docs</a>.</p>` +
		`<ul class="pm-check-list"><li data-checked="false"><p data-pm-type="paragraph">revisar tests</p></li><li data-checked="true"><p data-pm-type="paragraph">actualizar changelog</p></li></ul>` +
		`<ul><li><p data-pm-type="paragraph">uno</p></li><li><p data-pm-type="paragraph">dos</p></li></ul>` +
		`<ol><li><p data-pm-type="paragraph">primero</p></li><li><p data-pm-type="paragraph">segundo</p></li></ol>` +
		`<table class="pm-table" data-width="100" data-align="left"><tbody><tr><th>Tarea</th><th data-align="center">Estado</th></tr><tr><td>Tests</td><td data-align="center">ok</td></tr><tr><td>Deploy</td><td data-align="center">pendiente</td></tr></tbody></table>` +
		`<blockquote><p data-pm-type="paragraph">Cita final</p></blockquote>` +
		`<pre data-language="go"><code>fmt.Println(&#34;hola&#34;)</code></pre>` +
		`<hr>`
	if got != want {
		t.Errorf("RenderMarkdown mismatch\n got: %s\nwant: %s", got, want)
	}
}

func TestRenderMarkdownStandaloneImageAndLinkPolicy(t *testing.T) {
	got, err := RenderMarkdown("![diagrama](https://example.com/a.png)\n", Options{})
	if err != nil {
		t.Fatalf("RenderMarkdown: %v", err)
	}
	want := `<img class="pm-block-image" src="https://example.com/a.png" alt="diagrama" title="" data-width="100" data-align="center" draggable="true">`
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}

	// Local image goes through the resolver.
	fakeURL := "/attachments/" + strings.Repeat("a", 64) + ".png"
	got, err = RenderMarkdown("![foto](foto.png)\n", Options{
		ImageResolver: func(src string) (string, error) {
			if src != "foto.png" {
				t.Errorf("resolver got %q", src)
			}
			return fakeURL, nil
		},
	})
	if err != nil {
		t.Fatalf("RenderMarkdown local image: %v", err)
	}
	if !strings.Contains(got, `src="`+fakeURL+`"`) {
		t.Errorf("expected resolved attachment URL in %s", got)
	}

	if _, err := RenderMarkdown("![x](foto.png)", Options{}); err == nil {
		t.Error("expected error for local image without resolver")
	}
}

func TestRenderMarkdownRejects(t *testing.T) {
	cases := []struct {
		name string
		md   string
	}{
		{"h4 not supported", "#### titulo"},
		{"javascript link", "[x](javascript:alert(1))"},
		{"bad image scheme", "![x](ftp://host/a.png)"},
		{"unclosed fence", "```go\nfmt.Println()"},
		{"table too many cells", "| a | b |\n| --- | --- |\n| 1 | 2 | 3 |"},
		{"bad table separator columns", "| a | b |\n| --- |\n| 1 | 2 |"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := RenderMarkdown(tc.md, Options{}); err == nil {
				t.Errorf("expected error for %q", tc.md)
			}
		})
	}
}

func TestRenderText(t *testing.T) {
	got := RenderText("Hola <mundo> & cia\nsegunda línea\n\nOtro párrafo")
	want := `<p data-pm-type="paragraph">Hola &lt;mundo&gt; &amp; cia<br>segunda línea</p><p data-pm-type="paragraph">Otro párrafo</p>`
	if got != want {
		t.Errorf("RenderText\n got: %s\nwant: %s", got, want)
	}
	if RenderText("   \n\n ") != "" {
		t.Error("empty input should render empty")
	}
}

func TestSanitizeHTML(t *testing.T) {
	valid := `<p data-pm-type="paragraph">Hola <strong>mundo</strong> <a href="https://example.com">link</a></p>` +
		`<ul class="pm-check-list"><li data-checked="true"><p data-pm-type="paragraph">ok</p></li></ul>` +
		`<table class="pm-table" data-width="100" data-align="left"><tbody><tr><th>Tarea</th><td data-align="center" colspan="2">x</td></tr></tbody></table>` +
		`<img class="pm-block-image" src="/attachments/` + strings.Repeat("a", 64) + `.png" alt="x" title="" data-width="50" data-align="center" draggable="true">` +
		`<pre data-language="go"><code>fmt.Println(&#34;x&#34;)</code></pre><hr>`
	got, err := SanitizeHTML(valid)
	if err != nil {
		t.Fatalf("SanitizeHTML valid: %v", err)
	}
	// Attributes are sorted deterministically; the content must still contain key parts.
	for _, want := range []string{
		`<p data-pm-type="paragraph">Hola <strong>mundo</strong> <a href="https://example.com">link</a></p>`,
		`<li data-checked="true">`,
		`colspan="2"`,
		`data-width="50"`,
		`src="/attachments/` + strings.Repeat("a", 64) + `.png"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("SanitizeHTML output missing %q\ngot: %s", want, got)
		}
	}

	bad := []struct {
		name string
		in   string
	}{
		{"script tag", `<p>hola</p><script>alert(1)</script>`},
		{"event attr", `<img src="https://example.com/a.png" onerror="alert(1)">`},
		{"javascript href", `<a href="javascript:alert(1)">x</a>`},
		{"svg data image", `<img src="data:image/svg+xml;base64,PHN2Zz4=">`},
		{"iframe", `<iframe src="https://example.com"></iframe>`},
		{"unknown attr", `<p style="color:red">x</p>`},
		{"unclosed tag", `<p>hola`},
		{"unbalanced close", `<p>hola</strong></p>`},
		{"bad width", `<img src="https://example.com/a.png" data-width="33">`},
		{"bad align", `<td data-align="justify">x</td>`},
		{"duplicate attr", `<p data-pm-type="paragraph" data-pm-type="paragraph">x</p>`},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			if out, err := SanitizeHTML(tc.in); err == nil {
				t.Errorf("expected error, got %q", out)
			}
		})
	}

	// Comments are dropped and entities/text escaped.
	got, err = SanitizeHTML(`<!-- hidden --><p>a &amp; b &lt; c</p>`)
	if err != nil {
		t.Fatalf("SanitizeHTML comment: %v", err)
	}
	if got != `<p>a &amp; b &lt; c</p>` {
		t.Errorf("got %q", got)
	}
	if _, err := SanitizeHTML(`<p>a < b</p>`); err == nil {
		t.Error("expected error for raw '<' in text")
	}
}

func TestHTMLToMarkdownAndText(t *testing.T) {
	html := `<h1>Plan</h1><p data-pm-type="paragraph">Texto con <strong>negrita</strong>, <em>cursiva</em> y <code>código</code>, ver <a href="https://example.com">docs</a>.</p>` +
		`<ul class="pm-check-list"><li data-checked="true"><p data-pm-type="paragraph">uno</p></li></ul>` +
		`<table class="pm-table" data-width="100" data-align="left"><tbody><tr><th>A</th><th data-align="center">B</th></tr><tr><td>1</td><td>2</td></tr></tbody></table>`
	md := HTMLToMarkdown(html)
	for _, want := range []string{
		"# Plan",
		"Texto con **negrita**, *cursiva* y `código`, ver [docs](https://example.com).",
		"- [x] uno",
		"| A | B |",
		"| --- | :---: |",
		"| 1 | 2 |",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown missing %q\ngot:\n%s", want, md)
		}
	}
	text := HTMLToText(html)
	if !strings.Contains(text, "Texto con negrita, cursiva y código, ver docs.") {
		t.Errorf("plain text unexpected: %q", text)
	}
	if CountBlocks(html) != 4 {
		t.Errorf("CountBlocks = %d, want 4", CountBlocks(html))
	}
}
