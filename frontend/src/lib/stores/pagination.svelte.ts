/**
 * Pagination store — page size and current page per view.
 */
import { t } from '../i18n/index.svelte.ts';

const pageSizeState = $state<{ value: number }>({ value: 50 });

// Current page per view: key = view name
const currentPageState = $state<Record<string, number>>({
  backlog: 1,
  tablero: 1,
  metricas: 1,
  config: 1,
});

/** Get the global page size. */
export function getPageSize(): number {
  return pageSizeState.value;
}

/** Set the global page size. */
export function setPageSize(size: number): void {
  pageSizeState.value = size;
}

/** Get the current page for a specific view. */
export function getCurrentPage(view: string): number {
  return currentPageState[view] ?? 1;
}

/** Set the current page for a specific view (clamped to >= 1). */
export function setCurrentPage(view: string, page: number): void {
  currentPageState[view] = Math.max(1, page);
}

/** Calculate total pages for a given item count using current page size. */
export function totalPages(totalItems: number): number {
  if (totalItems === 0) return 0;
  return Math.ceil(totalItems / pageSizeState.value);
}

/** Builds a human-readable pagination label such as "Showing 1-20 of 45". */
export function pageLabel(view: string, totalItems: number): string {
  if (totalItems === 0) return t('common.noResults');
  const page = getCurrentPage(view);
  const size = pageSizeState.value;
  const from = (page - 1) * size + 1;
  const to = Math.min(page * size, totalItems);
  return t('common.showing', { from, to, total: totalItems });
}

/** Whether it's possible to go to the previous page. */
export function canGoPrev(view: string): boolean {
  return getCurrentPage(view) > 1;
}

/** Whether it's possible to go to the next page given total items. */
export function canGoNext(view: string, totalItems: number): boolean {
  return getCurrentPage(view) < totalPages(totalItems);
}
