import type { ToolbarState } from 'text-rich-editor-ts/controller';

/** Fallback toolbar state used before the editor controller mounts. */
export const EMPTY_TOOLBAR_STATE: ToolbarState = {
  blockType: 'paragraph',
  headingLevel: null,
  inBlockquote: false,
  inCodeBlock: false,
  listKind: null,
  marks: { strong: false, em: false, code: false, link: false },
  linkHref: null,
};
