import { describe, expect, it } from 'vitest';
import { DocNode, basicSchema, docToClipboardHTML } from 'text-rich-editor-ts';
import type { NodeJSON } from 'text-rich-editor-ts';
import { htmlToDocJSON, sanitizeHtml } from './richText';
import type { DocJSON } from './richText';

/** Converts document JSON to HTML with the library's real serializer. */
function toHtml(json: DocJSON | NodeJSON): string {
  return docToClipboardHTML(DocNode.fromJSON(basicSchema, json).content, basicSchema);
}

/**
 * Round-trip against the real library: stored HTML -> document -> HTML.
 * It is the guarantee that no content is lost when opening and saving a task.
 */
describe('round-trip con la librería', () => {
  it('conserva marcas inline', () => {
    const html = toHtml(htmlToDocJSON('<p>Un <strong>texto</strong> y <em>otro</em></p>'));
    expect(html).toContain('<strong>texto</strong>');
    expect(html).toContain('<em>otro</em>');
  });

  it('conserva listas anidadas', () => {
    const html = toHtml(
      htmlToDocJSON('<ul><li>Uno</li><li>Dos<ul><li>Anidado</li></ul></li></ul>'),
    );
    expect(html.match(/<li/g)?.length).toBeGreaterThanOrEqual(3);
    expect(html).toContain('Anidado');
  });

  it('conserva listas de chequeo y su estado', () => {
    const html = toHtml(
      htmlToDocJSON('<ul class="pm-check-list"><li data-checked="true"><p>Hecho</p></li></ul>'),
    );
    expect(html).toContain('pm-check-list');
    expect(html).toContain('data-checked="true"');
  });

  it('conserva bloques de código y su lenguaje', () => {
    const html = toHtml(htmlToDocJSON('<pre><code class="language-js">const a = 1;</code></pre>'));
    expect(html).toContain('data-language="js"');
    expect(html).toContain('const a = 1;');
  });

  it('degrada etiquetas desconocidas sin perder texto', () => {
    expect(toHtml(htmlToDocJSON('<section><span>Hola</span></section>'))).toContain('Hola');
  });

  it('es estable: HTML -> doc -> HTML -> doc -> HTML', () => {
    const first = toHtml(
      htmlToDocJSON('<p>Uno <strong>dos</strong></p><blockquote><p>cita</p></blockquote>'),
    );
    expect(toHtml(htmlToDocJSON(first))).toBe(first);
  });

  it('una imagen sin texto NO se serializa como vacío (pérdida de datos)', () => {
    const json = htmlToDocJSON('<p><img src="https://example.com/a.png" alt="a"></p>');
    expect(json.content[0]).toMatchObject({ type: 'block_image' });
    const html = sanitizeHtml(toHtml(json));
    expect(html).toContain('example.com/a.png');
    expect(html).toContain('pm-block-image');
  });

  it('conserva el tamaño y la alineación de una imagen de bloque', () => {
    const src = '/attachments/' + 'a'.repeat(64) + '.webp';
    const json = htmlToDocJSON(
      `<img class="pm-block-image" src="${src}" alt="foto" data-width="50" data-align="right">`,
    );
    expect(json.content[0]).toMatchObject({
      type: 'block_image',
      attrs: { src, alt: 'foto', width: 50, align: 'right' },
    });
    const html = toHtml(json);
    expect(html).toContain('data-width="50"');
    expect(html).toContain('data-align="right"');
    const sanitized = sanitizeHtml(html);
    expect(sanitized).toContain('pm-block-image');
    expect(sanitized).toContain('data-width="50"');
    expect(sanitized).toContain('data-align="right"');
    expect(toHtml(htmlToDocJSON(sanitized))).toBe(html);
  });

  it('normaliza tamaño y alineación inválidos al abrir una imagen de bloque', () => {
    const json = htmlToDocJSON(
      '<img class="pm-block-image" src="https://example.com/a.png" data-width="33" data-align="diagonal">',
    );
    expect(json.content[0]).toMatchObject({
      type: 'block_image',
      attrs: { width: 100, align: 'center' },
    });
  });

  it('el HTML serializado pasa por DOMPurify sin perder data-pm-type', () => {
    const html = sanitizeHtml(toHtml(htmlToDocJSON('<p>Texto</p>')));
    expect(html).toContain('Texto');
    expect(html).toContain('data-pm-type="paragraph"');
  });
});
