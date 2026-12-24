/**
 * Revision counter bumped when an external refresh is requested (e.g. the CLI
 * running `kantick refresh`). Mounted views watch this revision and reload
 * their data in place, preserving the active view, filters and scroll.
 */
const state = $state<{ revision: number }>({ revision: 0 });

/** Current refresh revision. */
export function getRefreshRevision(): number {
  return state.revision;
}

/** Request every mounted view to reload its data in place. */
export function requestRefresh(): void {
  state.revision += 1;
}
