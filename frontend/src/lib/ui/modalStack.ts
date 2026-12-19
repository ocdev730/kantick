/**
 * Global modal stack: a single keyboard listener handles only the top modal
 * (Escape and Tab trap). It avoids one listener per component and guarantees
 * that Escape closes the right dialog when modals are nested.
 */
export interface ModalEntry {
  id: number;
  getPanel: () => HTMLElement | null;
  onEscape: () => void;
  ignoreSelector?: string;
}

const stack: ModalEntry[] = [];
let nextId = 1;
let listenerAttached = false;

function focusableElements(panel: HTMLElement): HTMLElement[] {
  const selector = [
    'a[href]',
    'button:not([disabled])',
    'input:not([disabled]):not([type="hidden"])',
    'select:not([disabled])',
    'textarea:not([disabled])',
    '[tabindex]:not([tabindex="-1"])',
  ].join(',');
  return Array.from(panel.querySelectorAll<HTMLElement>(selector)).filter(
    (el) => el.getClientRects().length > 0 || el === document.activeElement,
  );
}

function handleKeydown(event: KeyboardEvent): void {
  const top = stack[stack.length - 1];
  if (!top) return;

  if (event.key === 'Escape') {
    if (event.isComposing) return;
    const target = event.target instanceof Element ? event.target : null;
    if (target && top.ignoreSelector && target.closest(top.ignoreSelector)) return;
    event.preventDefault();
    event.stopPropagation();
    top.onEscape();
    return;
  }

  if (event.key === 'Tab') {
    const panel = top.getPanel();
    if (!panel) return;
    const focusables = focusableElements(panel);
    if (!focusables.length) {
      event.preventDefault();
      panel.focus();
      return;
    }
    const first = focusables[0];
    const last = focusables[focusables.length - 1];
    const active = document.activeElement as HTMLElement | null;
    if (event.shiftKey) {
      if (active === first || !active || !panel.contains(active)) {
        event.preventDefault();
        last.focus();
      }
    } else if (active === last || !active || !panel.contains(active)) {
      event.preventDefault();
      first.focus();
    }
  }
}

/**
 * Registers an open modal in the stack. Returns the function that unregisters it.
 * @param entry - Panel and Escape callback.
 * @returns Cleanup that removes it from the stack and restores the previous focus.
 */
export function registerModal(entry: Omit<ModalEntry, 'id'>): () => void {
  const item: ModalEntry = { id: nextId++, ...entry };
  const previouslyFocused =
    document.activeElement instanceof HTMLElement ? document.activeElement : null;
  stack.push(item);

  if (!listenerAttached && typeof window !== 'undefined') {
    window.addEventListener('keydown', handleKeydown, true);
    listenerAttached = true;
  }

  return () => {
    const index = stack.findIndex((candidate) => candidate.id === item.id);
    if (index >= 0) stack.splice(index, 1);
    if (!stack.length && listenerAttached && typeof window !== 'undefined') {
      window.removeEventListener('keydown', handleKeydown, true);
      listenerAttached = false;
    }
    if (previouslyFocused && document.contains(previouslyFocused)) {
      try {
        previouslyFocused.focus();
      } catch {
        // The previous element may have been disabled or removed from the DOM.
      }
    }
  };
}
