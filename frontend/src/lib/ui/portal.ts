/**
 * Svelte action that moves an element to `document.body` so floating UI
 * escapes overflow/scroll containers and stacking contexts.
 */
export function portal(node: HTMLElement) {
  if (typeof document !== 'undefined') {
    document.body.appendChild(node);
  }
  return {
    destroy() {
      node.remove();
    },
  };
}

/**
 * Moves `node` into `target` while keeping a comment anchor in its original
 * place, so it can return home when `target` becomes null (or move when the
 * target element is replaced).
 */
export function portalTo(node: HTMLElement, target?: HTMLElement | null) {
  const anchor = document.createComment('portal-to');
  if (node.parentNode) node.parentNode.insertBefore(anchor, node);
  else document.body.appendChild(anchor);

  const apply = (next?: HTMLElement | null) => {
    if (next) {
      if (node.parentNode !== next) next.appendChild(node);
      return;
    }
    if (anchor.parentNode && node.nextSibling !== anchor) {
      anchor.parentNode.insertBefore(node, anchor);
    }
  };

  apply(target);
  return {
    update(next?: HTMLElement | null) {
      apply(next);
    },
    destroy() {
      node.remove();
      anchor.remove();
    },
  };
}
