/**
 * Svelte action that dismisses a popover/dropdown when the user clicks outside
 * the node or presses Escape. Attach it to a wrapper that contains both the
 * trigger and the menu so clicking the trigger doesn't immediately re-open it.
 */
export interface DismissableOptions {
  enabled?: boolean;
  onDismiss: () => void;
  /** Additional portaled nodes considered inside the popover. */
  extra?: () => Node | Array<Node | null> | null;
}

function isInsideExtra(target: Node, extra: Node | Array<Node | null> | null | undefined): boolean {
  if (!extra) return false;
  const nodes = Array.isArray(extra) ? extra : [extra];
  return nodes.some((node) => node?.contains(target));
}

export function dismissable(node: HTMLElement, params: DismissableOptions) {
  let options = params;

  function handlePointerDown(event: PointerEvent) {
    if (!options.enabled) return;
    const target = event.target as Node;
    if (!node.contains(target) && !isInsideExtra(target, options.extra?.())) {
      options.onDismiss();
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (!options.enabled || event.key !== 'Escape') return;
    event.stopPropagation();
    options.onDismiss();
  }

  document.addEventListener('pointerdown', handlePointerDown, true);
  document.addEventListener('keydown', handleKeydown);

  return {
    update(next: DismissableOptions) {
      options = next;
    },
    destroy() {
      document.removeEventListener('pointerdown', handlePointerDown, true);
      document.removeEventListener('keydown', handleKeydown);
    },
  };
}
