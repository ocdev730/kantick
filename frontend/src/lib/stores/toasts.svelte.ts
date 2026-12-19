/**
 * Toasts store — global toast notification system.
 * Auto-dismisses after 4 seconds by default.
 */
export type ToastType = 'success' | 'error' | 'info' | 'warning';

export interface Toast {
  id: number;
  message: string;
  type: ToastType;
  timeoutId?: ReturnType<typeof setTimeout>;
}

let nextId = 1;
const state = $state<{ toasts: Toast[] }>({ toasts: [] });

/** Get the current toast list. */
export function getToasts(): Toast[] {
  return state.toasts;
}

/** Add a toast notification. */
export function addToast(message: string, type: ToastType = 'info', durationMs = 4000): void {
  const id = nextId++;
  const toast: Toast = { id, message, type };

  toast.timeoutId = setTimeout(() => {
    removeToast(id);
  }, durationMs);

  state.toasts.push(toast);
}

/** Remove a toast by ID. */
export function removeToast(id: number): void {
  const idx = state.toasts.findIndex((t) => t.id === id);
  if (idx >= 0) {
    const [toast] = state.toasts.splice(idx, 1);
    if (toast.timeoutId) {
      clearTimeout(toast.timeoutId);
    }
  }
}

/** Convenience: success toast. */
export function toastSuccess(message: string): void {
  addToast(message, 'success');
}

/** Convenience: error toast. */
export function toastError(message: string): void {
  addToast(message, 'error');
}

/** Convenience: warning toast. */
export function toastWarning(message: string): void {
  addToast(message, 'warning');
}

/** Convenience: info toast. */
export function toastInfo(message: string): void {
  addToast(message, 'info');
}
