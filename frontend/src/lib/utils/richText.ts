/**
 * richText.ts — KanTick boundary between stored HTML and the editor document.
 *
 * The generic HTML -> document parser lives in `text-rich-editor-ts`; this
 * module owns the app policy around it: DOMPurify sanitization, allowed link/
 * image schemes and visible-text helpers used by task cards/search.
 */
import DOMPurify from 'dompurify';
import {
  htmlToDocJSON as parseHTMLToDocJSON,
  plainTextToDocJSON,
  type DocJSON,
  type HTMLParseOptions,
} from 'text-rich-editor-ts/html';

export { plainTextToDocJSON };
export type { DocJSON };

/** Minimal DOMPurify configuration we use (HTML-only profile). */
const SANITIZE_CONFIG = {
  USE_PROFILES: { html: true },
  ADD_ATTR: ['data-width', 'data-align', 'data-indent'],
} as const;

/** Minimal shape of an already instantiated purifier. */
interface Purifier {
  sanitize(dirty: string, config?: Record<string, unknown>): string;
}

/** Memoized instance: the DOMPurify factory should not run on every keystroke. */
let cachedPurifier: Purifier | null = null;

/**
 * Resolves the DOMPurify instance.
 * @returns A ready purifier, or null if there is no DOM to sanitize against.
 */
export function getPurifier(): Purifier | null {
  if (cachedPurifier) return cachedPurifier;
  const candidate = DOMPurify as unknown;
  const sanitize = (candidate as Purifier | undefined)?.sanitize;
  if (typeof sanitize === 'function') {
    cachedPurifier = candidate as Purifier;
    return cachedPurifier;
  }
  if (typeof globalThis.window !== 'undefined' && typeof candidate === 'function') {
    const instance = (candidate as (window: Window) => Purifier)(globalThis.window);
    if (typeof instance?.sanitize === 'function') {
      cachedPurifier = instance;
      return cachedPurifier;
    }
  }
  return null;
}

/**
 * Sanitizes the HTML stored in the description.
 * @param html - Untrusted HTML.
 * @returns Safe HTML (empty string when there is no DOM to sanitize against).
 */
export function sanitizeHtml(html: string): string {
  if (!html) return '';
  const purifier = getPurifier();
  if (!purifier) return '';
  return purifier.sanitize(html, SANITIZE_CONFIG);
}

/** @param html - HTML. @returns Plain text without tags (fallback). */
function stripTags(html: string): string {
  return html.replace(/<[^>]+>/g, '');
}

const BLOCK_HTML_TAGS = new Set([
  'p',
  'div',
  'li',
  'ul',
  'ol',
  'h1',
  'h2',
  'h3',
  'h4',
  'h5',
  'h6',
  'blockquote',
  'pre',
  'table',
  'tr',
  'td',
  'th',
  'section',
  'article',
  'header',
  'footer',
  'hr',
  'br',
]);

function nodeText(node: Node): string {
  if (node.nodeType === Node.TEXT_NODE) return node.textContent ?? '';
  if (node.nodeType !== Node.ELEMENT_NODE) return '';
  const el = node as HTMLElement;
  const tag = el.tagName.toLowerCase();
  if (tag === 'br') return ' ';
  if (tag === 'img') return '';
  const inner = Array.from(el.childNodes)
    .map((child) => nodeText(child))
    .join('');
  return BLOCK_HTML_TAGS.has(tag) ? ` ${inner} ` : inner;
}

/**
 * Visible text of an HTML description (for counts and simple searches).
 * @param html - Stored HTML.
 * @returns Plain text normalized to a single space between words.
 */
export function htmlPlainText(html: string): string {
  if (!html) return '';
  if (typeof DOMParser !== 'undefined') {
    try {
      const doc = new DOMParser().parseFromString(html, 'text/html');
      return nodeText(doc.body).replace(/\s+/g, ' ').trim();
    } catch {
      // fall back to the DOM-less path
    }
  }
  return stripTags(html).replace(/\s+/g, ' ').trim();
}

/** @param html - HTML description. @returns Number of visible words. */
export function countWords(html: string): number {
  const text = htmlPlainText(html);
  return text ? text.split(' ').length : 0;
}

/**
 * Validates and normalizes a link href according to KanTick's policy.
 * @param href - Link exactly as it comes from the HTML.
 * @returns The href when it is safe, or null.
 */
export function sanitizeHref(href: string | null): string | null {
  if (!href) return null;
  const trimmed = href.trim();
  if (!trimmed || /[\s"'<>]/.test(trimmed)) return null;
  if (trimmed.startsWith('//')) return null;
  if (/^(https?:|mailto:|#|\/|\.\/|\.\.\/|[^:]*$)/i.test(trimmed)) return trimmed;
  return null;
}

/**
 * Validates and normalizes an image `src`: http(s) URLs, embedded data images
 * (no SVG), our own attachments and relative paths.
 * @param src - Candidate `src` attribute.
 * @returns The normalized src when it is safe, or null.
 */
export function sanitizeImageSrc(src: string | null): string | null {
  if (!src) return null;
  const trimmed = src.trim();
  if (!trimmed || /[\s"'<>]/.test(trimmed)) return null;
  if (/^https?:\/\//i.test(trimmed)) return trimmed;
  if (/^data:image\/(?:png|jpe?g|gif|webp);base64,[a-z0-9+/=]+$/i.test(trimmed)) return trimmed;
  if (trimmed.startsWith('/attachments/')) {
    return /^\/attachments\/[a-f0-9]{64}\.(?:png|jpg|jpeg|gif|webp)$/i.test(trimmed)
      ? trimmed
      : null;
  }
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed) || trimmed.startsWith('//')) return null;
  return /^(?:\/|\.{1,2}\/)?[^\s"'<>]+$/i.test(trimmed) ? trimmed : null;
}

/**
 * KanTick-aware HTML -> document JSON wrapper: applies the app's link/image
 * security policy while delegating structure parsing to the library.
 * @param html - Stored description HTML or legacy plain text.
 * @param options - Parser options (boundary whitespace).
 * @returns Document JSON ready for `DocNode.fromJSON`.
 */
export function htmlToDocJSON(html: string, options: HTMLParseOptions = {}): DocJSON {
  return parseHTMLToDocJSON(html, {
    ...options,
    validateHref: sanitizeHref,
    validateImageSrc: sanitizeImageSrc,
  });
}
