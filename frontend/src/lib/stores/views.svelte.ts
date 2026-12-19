/** View type for the main navigation tabs. */
export type View = 'backlog' | 'tablero' | 'metricas' | 'config';

// Svelte 5 runes: $state cannot be directly exported if reassigned
const state = $state<{ value: View }>({ value: 'tablero' });

/** Get the current active view. */
export function getCurrentView(): View {
  return state.value;
}

/** Navigate to a different view. */
export function navigate(view: View): void {
  state.value = view;
}
