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
