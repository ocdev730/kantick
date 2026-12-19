import { describe, expect, it } from 'vitest';
import {
  countWords,
  getPurifier,
  htmlPlainText,
  htmlToDocJSON,
  isSafeImageSrc,
  isSafeLinkHref,
  plainTextToDocJSON,
  sanitizeHtml,
} from './richText';

/**
 * The project runs the tests with `environment: 'jsdom'`, so this file covers
 * the normal path (DOMPurify instantiated). `getPurifier()` returns null with no
 * DOM and `sanitizeHtml` returns '' in that case: never unsanitized HTML.
 */
describe('getPurifier', () => {
  it('devuelve una instancia utilizable con DOM disponible', () => {
    const purifier = getPurifier();
    expect(purifier).not.toBeNull();
    expect(typeof purifier?.sanitize).toBe('function');
  });

  it('memoiza la misma instancia', () => {
    expect(getPurifier()).toBe(getPurifier());
  });
});

describe('sanitizeHtml', () => {
  it('elimina scripts y manejadores inline', () => {
    const clean = sanitizeHtml('<p onclick="alert(1)">Hola</p><script>alert(1)</script>');
    expect(clean).toContain('Hola');
    expect(clean).not.toContain('script');
    expect(clean).not.toContain('onclick');
  });

  it('no rompe listas de chequeo ni atributos data-*', () => {
    const clean = sanitizeHtml('<ul class="pm-check-list"><li data-checked="true">Hecho</li></ul>');
    expect(clean).toContain('pm-check-list');
    expect(clean).toContain('data-checked="true"');
  });

  it('elimina hrefs javascript:', () => {
    expect(sanitizeHtml('<a href="javascript:alert(1)">x</a>')).not.toContain('javascript:');
  });

  it('conserva imágenes de adjuntos y externas', () => {
    const hash = 'b'.repeat(64);
    const attachment = sanitizeHtml(`<p><img src="/attachments/${hash}.webp" alt="foto"></p>`);
    expect(attachment).toContain(`/attachments/${hash}.webp`);
    const remote = sanitizeHtml('<p><img src="https://example.com/a.png"></p>');
    expect(remote).toContain('https://example.com/a.png');
  });

  it('descarta imágenes con esquemas peligrosos', () => {
    const clean = sanitizeHtml('<p><img src="javascript:alert(1)"></p>');
    expect(clean).not.toContain('javascript:');
  });
});

describe('htmlPlainText y countWords', () => {
  it('extrae texto visible sin etiquetas HTML', () => {
    const html = '<p>Hola <strong>mundo</strong></p><ul><li>Uno</li><li>Dos</li></ul>';
    expect(htmlPlainText(html)).toBe('Hola mundo Uno Dos');
  });

  it('cuenta palabras ignorando markup y espacios extra', () => {
    expect(countWords('<p>una  <em>dos</em></p><p>tres</p>')).toBe(3);
    expect(countWords('<p><br></p>')).toBe(0);
    expect(countWords('')).toBe(0);
  });
});

describe('isSafeImageSrc', () => {
  const hash = 'c'.repeat(64);

  it('acepta adjuntos, http(s) y data:image seguras', () => {
    expect(isSafeImageSrc(`/attachments/${hash}.webp`)).toBe(true);
    expect(isSafeImageSrc('https://example.com/a.png')).toBe(true);
    expect(isSafeImageSrc('http://example.com/a.jpg')).toBe(true);
    expect(isSafeImageSrc('data:image/png;base64,iVBORw0KGgo=')).toBe(true);
    expect(isSafeImageSrc('fotos/a.png')).toBe(true);
  });

  it('rechaza esquemas peligrosos, protocol-relative y SVG data', () => {
    expect(isSafeImageSrc('javascript:alert(1)')).toBe(false);
    expect(isSafeImageSrc('//evil.example/a.png')).toBe(false);
    expect(isSafeImageSrc('data:image/svg+xml;base64,PHN2Zz4=')).toBe(false);
    expect(isSafeImageSrc('/attachments/../../etc/passwd')).toBe(false);
    expect(isSafeImageSrc('https://example.com/a b.png')).toBe(false);
  });
});

describe('isSafeLinkHref', () => {
  it('acepta http(s), mailto y relativas; rechaza javascript y protocol-relative', () => {
    expect(isSafeLinkHref('https://example.com')).toBe(true);
    expect(isSafeLinkHref('mailto:a@b.com')).toBe(true);
    expect(isSafeLinkHref('#seccion')).toBe(true);
    expect(isSafeLinkHref('/docs')).toBe(true);
    expect(isSafeLinkHref('javascript:alert(1)')).toBe(false);
    expect(isSafeLinkHref('//evil.example')).toBe(false);
    expect(isSafeLinkHref('dos palabras')).toBe(false);
  });
});

describe('htmlToDocJSON', () => {
  it('convierte vacío en un párrafo vacío', () => {
    expect(htmlToDocJSON('')).toEqual({ type: 'doc', content: [{ type: 'paragraph' }] });
  });

  it('trata texto plano como párrafos por línea', () => {
    const json = htmlToDocJSON('primera\n\nsegunda');
    expect(json.content).toHaveLength(3);
    expect(json.content[0]).toEqual({
      type: 'paragraph',
      content: [{ type: 'text', text: 'primera' }],
    });
    expect(json.content[1]).toEqual({ type: 'paragraph' });
    expect(json.content[2]).toEqual({
      type: 'paragraph',
      content: [{ type: 'text', text: 'segunda' }],
    });
  });

  it('conserva los caracteres < y & del texto', () => {
    const json = htmlToDocJSON('<p>a &lt; b &amp; c</p>');
    const text = json.content[0]?.content?.[0];
    expect(text?.text).toBe('a < b & c');
  });

  it('mapea marcas inline, encabezados, listas y código', () => {
    expect(htmlToDocJSON('<p>Un <strong>texto</strong></p>').content[0]?.content?.[1]).toEqual({
      type: 'text',
      text: 'texto',
      marks: [{ type: 'strong' }],
    });
    expect(htmlToDocJSON('<h2>Hola</h2>').content[0]).toEqual({
      type: 'heading',
      attrs: { level: 2 },
      content: [{ type: 'text', text: 'Hola' }],
    });
    expect(htmlToDocJSON('<pre><code class="language-js">x</code></pre>').content[0]).toMatchObject(
      {
        type: 'code_block',
        attrs: { language: 'js' },
      },
    );
  });

  it('descarta enlaces con href inseguro y conserva su texto', () => {
    const json = htmlToDocJSON('<p><a href="javascript:alert(1)">x</a></p>');
    expect(JSON.stringify(json)).not.toContain('javascript:');
    expect(json.content[0]?.content?.[0]?.text).toBe('x');
  });

  it('descarta imágenes con src inseguro', () => {
    const json = htmlToDocJSON('<p><img src="javascript:alert(1)"></p>');
    expect(JSON.stringify(json)).not.toContain('javascript:');
  });

  it('no lanza con HTML roto', () => {
    expect(() => htmlToDocJSON('<p><strong>sin cerrar</p></div>')).not.toThrow();
    expect(JSON.stringify(htmlToDocJSON('<p><strong>sin cerrar</p></div>'))).toContain(
      'sin cerrar',
    );
  });
});

describe('plainTextToDocJSON', () => {
  it('siempre produce al menos un bloque', () => {
    expect(plainTextToDocJSON('').content).toHaveLength(1);
  });
});
