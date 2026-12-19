/**
 * Svelte action that positions a portaled floating element next to an anchor
 * with viewport clamping. Keeps it visible when the page/column scrolls.
 */
export interface AnchoredOptions {
  anchor: HTMLElement | null | undefined;
  align?: 'left' | 'right';
  offset?: number;
}

export function anchored(node: HTMLElement, initial: AnchoredOptions) {
  let options = initial;

  function update() {
    const anchor = options.anchor;
    if (!anchor) return;
    const margin = 8;
    const gap = options.offset ?? 4;
    const rect = anchor.getBoundingClientRect();
    const popover = node.getBoundingClientRect();
    const width = popover.width || node.offsetWidth;
    const height = popover.height || node.offsetHeight;

    let left = options.align === 'left' ? rect.left : rect.right - width;
    left = Math.max(margin, Math.min(left, window.innerWidth - width - margin));

    let top = rect.bottom + gap;
    if (top + height > window.innerHeight - margin && rect.top - gap - height >= margin) {
      top = rect.top - gap - height;
    }
    top = Math.max(margin, Math.min(top, window.innerHeight - height - margin));

    node.style.position = 'fixed';
    node.style.left = `${Math.round(left)}px`;
    node.style.top = `${Math.round(top)}px`;
  }

  update();
  window.addEventListener('resize', update);
  window.addEventListener('scroll', update, true);

  return {
    update(next: AnchoredOptions) {
      options = next;
      update();
    },
    destroy() {
      window.removeEventListener('resize', update);
      window.removeEventListener('scroll', update, true);
    },
  };
}
