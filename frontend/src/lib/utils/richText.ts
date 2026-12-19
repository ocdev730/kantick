/**
 * richText.ts — boundary between the stored HTML and the editor document.
 *
 * `description` is still an HTML string in the database. The editor works
 * with a tree model, so this module handles the two conversions the component
 * needs:
 *
 *   HTML -> document JSON   (when a task is opened)
 *   document -> HTML        (the library itself does it when serializing)
 *
 * Sanitization is isolated here so it can be tested without mounting the
 * contenteditable.
 */
import DOMPurify from 'dompurify';
import type { MarkJSON, NodeJSON } from 'text-rich-editor-ts';

/** Serialized document as accepted by `DocNode.fromJSON`. */
export interface DocJSON {
  type: 'doc';
  content: NodeJSON[];
}

/** Minimal DOMPurify configuration we use (HTML-only profile). */
const SANITIZE_CONFIG = {
  USE_PROFILES: { html: true },
  ADD_ATTR: ['data-width', 'data-align'],
} as const;

/** Allowed widths/alignments for block images (mirrors the editor schema). */
const IMAGE_WIDTHS = new Set([25, 50, 75, 100]);
const IMAGE_ALIGNS = new Set(['left', 'center', 'right']);

/** Minimal shape of an already instantiated purifier. */
interface Purifier {
  sanitize(dirty: string, config?: Record<string, unknown>): string;
}

/** Memoized instance: the DOMPurify factory should not run on every keystroke. */
let cachedPurifier: Purifier | null = null;

/**
 * Resolves the DOMPurify instance.
 *
 * DOMPurify exports an instance when `window` exists and the factory when it
 * does not (`isSupported === false`); in that second case it has to be
 * instantiated. The key is memoized only when usable, so an early failure
 * (for example before hydration) does not poison the cache.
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

/**
 * @param source - Any text. @returns True when it looks like it contains tags.
 */
function looksLikeHtml(source: string): boolean {
  return /<[a-z][\s\S]*?>/i.test(source);
}

/** @param html - HTML. @returns Plain text without tags (fallback). */
function stripTags(html: string): string {
  return html.replace(/<[^>]+>/g, '');
}

/**
 * Visible text of an HTML description (for counts and simple searches).
 * @param html - Stored HTML.
 * @returns Plain text normalized to a single space between words.
 */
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

/** @returns An empty paragraph. */
function emptyParagraph(): NodeJSON {
  return { type: 'paragraph' };
}

/**
 * Converts plain text (legacy descriptions) into paragraphs.
 * @param text - Text with line breaks.
 * @returns A valid document.
 */
export function plainTextToDocJSON(text: string): DocJSON {
  const lines = text.replace(/\r\n?/g, '\n').split('\n');
  const content: NodeJSON[] = lines.map((line) =>
    line ? { type: 'paragraph', content: [{ type: 'text', text: line }] } : emptyParagraph(),
  );
  return { type: 'doc', content: content.length ? content : [emptyParagraph()] };
}

/** @param marks - Accumulated marks. @param mark - New mark. @returns Marks without duplicating the same type. */
function withMark(marks: MarkJSON[], mark: MarkJSON): MarkJSON[] {
  const rest = marks.filter((existing) => existing.type !== mark.type);
  return [...rest, mark];
}

/**
 * @param href - Link exactly as it comes from the HTML. @returns The href when it is safe, or null.
 */
function safeHref(href: string | null): string | null {
  if (!href) return null;
  const trimmed = href.trim();
  if (!trimmed || /[\s"'<>]/.test(trimmed)) return null;
  if (trimmed.startsWith('//')) return null;
  if (/^(https?:|mailto:|#|\/|\.\/|\.\.\/|[^:]*$)/i.test(trimmed)) return trimmed;
  return null;
}

/** @param href - Candidate link. @returns True when the href is safe to store. */
export function isSafeLinkHref(href: string): boolean {
  return safeHref(href) !== null;
}

/**
 * Validates an image `src`: http(s) URLs, embedded data images (no SVG),
 * our own attachments `/attachments/<hash>.<ext>` and relative paths.
 * @param src - Candidate `src` attribute.
 * @returns True when the src is safe.
 */
export function isSafeImageSrc(src: string): boolean {
  const trimmed = src.trim();
  if (!trimmed || /[\s"'<>]/.test(trimmed)) return false;
  if (/^https?:\/\//i.test(trimmed)) return true;
  if (/^data:image\/(?:png|jpe?g|gif|webp);base64,[a-z0-9+/=]+$/i.test(trimmed)) return true;
  if (trimmed.startsWith('/attachments/')) {
    return /^\/attachments\/[a-f0-9]{64}\.(?:png|jpg|jpeg|gif|webp)$/i.test(trimmed);
  }
  if (/^[a-z][a-z0-9+.-]*:/i.test(trimmed)) return false;
  if (trimmed.startsWith('//')) return false;
  return /^(?:\/|\.{1,2}\/)?[^\s"'<>]+$/i.test(trimmed);
}

/**
 * @param src - `src` attribute from the HTML.
 * @returns The normalized src when it is safe, or null.
 */
function safeImageSrc(src: string | null): string | null {
  if (!src) return null;
  const trimmed = src.trim();
  return isSafeImageSrc(trimmed) ? trimmed : null;
}

/**
 * Walks inline content and turns it into text/mark/atom nodes.
 * @param node - DOM node to walk.
 * @param marks - Active marks.
 * @param out - Inline node accumulator.
 * @param preserveWhitespace - True inside a code block.
 */
function collectInline(
  node: Node,
  marks: MarkJSON[],
  out: NodeJSON[],
  preserveWhitespace = false,
): void {
  if (node.nodeType === Node.TEXT_NODE) {
    const text = node.textContent ?? '';
    if (!text) return;
    if (!preserveWhitespace && !text.trim()) {
      // Whitespace between inline tags: kept as a single space.
      if (out.length && text.includes(' ')) {
        const last = out[out.length - 1];
        if (last.type === 'text' && last.text && !/\s$/.test(last.text)) {
          out[out.length - 1] = { ...last, text: `${last.text} ` };
        }
      }
      return;
    }
    out.push(marks.length ? { type: 'text', text, marks } : { type: 'text', text });
    return;
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return;

  const element = node as HTMLElement;
  const tag = element.tagName.toLowerCase();

  switch (tag) {
    case 'br':
      out.push({ type: 'hard_break' });
      return;
    case 'img': {
      const src = safeImageSrc(element.getAttribute('src'));
      if (src) {
        out.push({
          type: 'image',
          attrs: {
            src,
            alt: element.getAttribute('alt'),
            title: element.getAttribute('title'),
          },
        });
      }
      return;
    }
    case 'strong':
    case 'b':
      for (const child of Array.from(element.childNodes)) {
        collectInline(child, withMark(marks, { type: 'strong' }), out, preserveWhitespace);
      }
      return;
    case 'em':
    case 'i':
      for (const child of Array.from(element.childNodes)) {
        collectInline(child, withMark(marks, { type: 'em' }), out, preserveWhitespace);
      }
      return;
    case 'code':
      for (const child of Array.from(element.childNodes)) {
        collectInline(child, withMark(marks, { type: 'code' }), out, preserveWhitespace);
      }
      return;
    case 'a': {
      const href = safeHref(element.getAttribute('href'));
      const nextMarks = href
        ? withMark(marks, { type: 'link', attrs: { href, title: element.getAttribute('title') } })
        : marks;
      for (const child of Array.from(element.childNodes)) {
        collectInline(child, nextMarks, out, preserveWhitespace);
      }
      return;
    }
    default:
      for (const child of Array.from(element.childNodes)) {
        collectInline(child, marks, out, preserveWhitespace);
      }
  }
}

/**
 * Trims whitespace from both ends of inline content.
 * @param nodes - Inline nodes.
 * @returns A new trimmed list.
 */
function trimInline(nodes: NodeJSON[]): NodeJSON[] {
  const result = [...nodes];
  while (result.length) {
    const first = result[0];
    if (first.type !== 'text' || !first.text) break;
    const text = first.text.replace(/^\s+/, '');
    if (text) {
      result[0] = { ...first, text };
      break;
    }
    result.shift();
  }
  while (result.length) {
    const last = result[result.length - 1];
    if (last.type !== 'text' || !last.text) break;
    const text = last.text.replace(/\s+$/, '');
    if (text) {
      result[result.length - 1] = { ...last, text };
      break;
    }
    result.pop();
  }
  return result;
}

/**
 * Inline content of an element.
 * @param element - DOM element.
 * @returns Trimmed inline nodes.
 */
function inlineContent(element: HTMLElement): NodeJSON[] {
  const out: NodeJSON[] = [];
  for (const child of Array.from(element.childNodes)) collectInline(child, [], out);
  return trimInline(out);
}

/**
 * Build a block image node from an `<img>` element.
 * @param element - `<img>` element.
 * @returns block_image node, or null when the src is missing/unsafe.
 */
function blockImageFrom(element: HTMLElement): NodeJSON | null {
  const src = safeImageSrc(element.getAttribute('src'));
  if (!src) return null;
  const widthAttr = Number.parseInt(element.getAttribute('data-width') ?? '100', 10);
  const width = IMAGE_WIDTHS.has(widthAttr) ? widthAttr : 100;
  const alignAttr = element.getAttribute('data-align') ?? 'center';
  const align = IMAGE_ALIGNS.has(alignAttr) ? alignAttr : 'center';
  return {
    type: 'block_image',
    attrs: {
      src,
      alt: element.getAttribute('alt'),
      title: element.getAttribute('title'),
      width,
      align,
    },
  };
}

/**
 * Returns the only child image of a paragraph, if the paragraph holds just it.
 * @param element - `<p>` element.
 * @returns The image element, or null.
 */
function onlyImageChild(element: HTMLElement): HTMLElement | null {
  const images = Array.from(element.children).filter(
    (child) => child.tagName.toLowerCase() === 'img',
  ) as HTMLElement[];
  if (images.length !== 1 || element.children.length !== 1) return null;
  const hasText = Array.from(element.childNodes).some(
    (node) => node.nodeType === Node.TEXT_NODE && (node.textContent ?? '').trim() !== '',
  );
  return hasText ? null : (images[0] as HTMLElement);
}

/**
 * Paragraph from an inline element.
 * @param element - DOM element.
 * @returns Paragraph node.
 */
function paragraphFromElement(element: HTMLElement): NodeJSON {
  const content = inlineContent(element);
  return content.length ? { type: 'paragraph', content } : emptyParagraph();
}

/**
 * Code block from a `<pre>`.
 * @param element - `<pre>` element.
 * @returns code_block node.
 */
function codeBlockFrom(element: HTMLElement): NodeJSON {
  const code = element.querySelector('code');
  const classMatch = code?.className.match(/language-([\w+#-]+)/);
  const language = classMatch?.[1] ?? element.getAttribute('data-language');
  const text = element.textContent ?? '';
  const node: NodeJSON = { type: 'code_block' };
  if (language) node.attrs = { language };
  if (text) node.content = [{ type: 'text', text }];
  return node;
}

/**
 * Blocks allowed inside a `<li>` (at least one paragraph).
 * @param item - `<li>` element.
 * @returns A valid list of blocks.
 */
function listItemBlocks(item: HTMLElement): NodeJSON[] {
  const blocks = parseBlocks(item);
  return blocks.length ? blocks : [emptyParagraph()];
}

/**
 * HTML list -> bullet_list / ordered_list / check_list.
 * @param element - `<ul>` or `<ol>`.
 * @returns List node (or a paragraph when there are no items).
 */
function listFrom(element: HTMLElement): NodeJSON {
  const items = Array.from(element.children).filter(
    (child) => child.tagName.toLowerCase() === 'li',
  ) as HTMLElement[];
  if (!items.length) return paragraphFromElement(element);

  const isCheck =
    element.classList.contains('pm-check-list') ||
    items.some((item) => item.hasAttribute('data-checked'));
  if (isCheck) {
    return {
      type: 'check_list',
      content: items.map((item) => ({
        type: 'check_item',
        attrs: { checked: item.getAttribute('data-checked') === 'true' },
        content: listItemBlocks(item),
      })),
    };
  }

  const ordered = element.tagName.toLowerCase() === 'ol';
  const start = ordered ? parseInt(element.getAttribute('start') ?? '1', 10) : 1;
  const node: NodeJSON = {
    type: ordered ? 'ordered_list' : 'bullet_list',
    content: items.map((item) => ({ type: 'list_item', content: listItemBlocks(item) })),
  };
  if (ordered && Number.isFinite(start) && start !== 1) node.attrs = { order: start };
  return node;
}

/**
 * Walks the children of a container and produces blocks of the basic schema.
 * @param parent - DOM container.
 * @returns Blocks (may be empty).
 */
function parseBlocks(parent: Node): NodeJSON[] {
  const blocks: NodeJSON[] = [];
  for (const child of Array.from(parent.childNodes)) {
    if (child.nodeType === Node.TEXT_NODE) {
      const text = child.textContent ?? '';
      if (!text.trim()) continue;
      blocks.push({ type: 'paragraph', content: [{ type: 'text', text }] });
      continue;
    }
    if (child.nodeType !== Node.ELEMENT_NODE) continue;

    const element = child as HTMLElement;
    const tag = element.tagName.toLowerCase();
    switch (tag) {
      case 'p': {
        const image = onlyImageChild(element);
        const imageBlock = image ? blockImageFrom(image) : null;
        if (imageBlock) blocks.push(imageBlock);
        else blocks.push(paragraphFromElement(element));
        break;
      }
      case 'img': {
        const imageBlock = blockImageFrom(element);
        if (imageBlock) blocks.push(imageBlock);
        break;
      }
      case 'h1':
      case 'h2':
      case 'h3': {
        const content = inlineContent(element);
        blocks.push({
          type: 'heading',
          attrs: { level: Number(tag[1]) },
          ...(content.length ? { content } : {}),
        });
        break;
      }
      case 'blockquote': {
        const inner = parseBlocks(element);
        blocks.push({ type: 'blockquote', content: inner.length ? inner : [emptyParagraph()] });
        break;
      }
      case 'pre':
        blocks.push(codeBlockFrom(element));
        break;
      case 'ul':
      case 'ol':
        blocks.push(listFrom(element));
        break;
      case 'li':
        blocks.push(paragraphFromElement(element));
        break;
      case 'br':
        blocks.push({ type: 'paragraph', content: [{ type: 'hard_break' }] });
        break;
      case 'hr':
        blocks.push(emptyParagraph());
        break;
      case 'div':
      case 'section':
      case 'article':
      case 'main':
      case 'header':
      case 'footer': {
        const inner = parseBlocks(element);
        if (inner.length) blocks.push(...inner);
        else {
          const paragraph = paragraphFromElement(element);
          if (paragraph.content?.length) blocks.push(paragraph);
        }
        break;
      }
      default: {
        // Tables, figure, block-level spans...: at least we do not lose text.
        const inline = inlineContent(element);
        if (inline.length) blocks.push({ type: 'paragraph', content: inline });
      }
    }
  }
  return blocks;
}

/**
 * Turns the stored HTML into a document of the basic schema.
 *
 * Accepts three inputs: empty, plain text (legacy descriptions, one line per
 * paragraph) and HTML. Unknown tags degrade to paragraphs; it never throws on
 * odd HTML.
 * @param html - Stored description.
 * @returns Document ready for `DocNode.fromJSON`.
 */
export function htmlToDocJSON(html: string): DocJSON {
  const source = html ?? '';
  if (!source.trim()) return { type: 'doc', content: [emptyParagraph()] };
  if (!looksLikeHtml(source)) return plainTextToDocJSON(source);
  if (typeof DOMParser === 'undefined') return plainTextToDocJSON(stripTags(source));

  const parsed = new DOMParser().parseFromString(source, 'text/html');
  const blocks = parseBlocks(parsed.body);
  return { type: 'doc', content: blocks.length ? blocks : [emptyParagraph()] };
}
