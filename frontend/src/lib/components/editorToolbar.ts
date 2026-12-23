/** Shared presentational contract for the rich editor toolbar. */
export type ToolbarMark = 'strong' | 'em' | 'code';
export type ToolbarListKind = 'bullet' | 'ordered' | 'check';

export interface ToolbarActions {
  onMark: (mark: ToolbarMark) => void;
  onBlock: (block: string) => void;
  onList: (kind: ToolbarListKind) => void;
  onIndent: () => void;
  onOutdent: () => void;
  onLink: () => void;
  onImage: () => void;
  onTable: () => void;
  onCodeBlock: () => void;
  onUndo: () => void;
  onRedo: () => void;
  onToggleOutlines: () => void;
}

const noop = () => {};

export const EMPTY_TOOLBAR_ACTIONS: ToolbarActions = {
  onMark: noop,
  onBlock: noop,
  onList: noop,
  onIndent: noop,
  onOutdent: noop,
  onLink: noop,
  onImage: noop,
  onTable: noop,
  onCodeBlock: noop,
  onUndo: noop,
  onRedo: noop,
  onToggleOutlines: noop,
};
