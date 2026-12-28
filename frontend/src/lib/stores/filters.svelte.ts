/**
 * Filters store — reactive filter state shared between Backlog and Tablero views.
 */
import { getDateRangeForPreset } from '../utils/dates';

export const ASSIGNEE_UNASSIGNED = '__unassigned__';

export interface FilterState {
  date_from: string;
  date_to: string;
  date_preset: string;
  search: string;
  category_ids: number[];
  /** '' = everyone, ASSIGNEE_UNASSIGNED = no assignee, otherwise the name. */
  assignee: string;
  /** Column IDs hidden from the board (empty = all visible). */
  hidden_columns: number[];
  sort_by: Record<number, string>; // column_id -> sort key
}

const state = $state<FilterState>({
  date_from: '',
  date_to: '',
  date_preset: '',
  search: '',
  category_ids: [],
  assignee: '',
  hidden_columns: [],
  sort_by: {},
});

/** Get the full filter state. */
export function getFilters(): FilterState {
  return state;
}

/** Set the date_from filter. */
export function setDateFrom(val: string): void {
  state.date_from = val;
}

/** Set the date_to filter. */
export function setDateTo(val: string): void {
  state.date_to = val;
}

/** Set the text search term. */
export function setSearch(val: string): void {
  state.search = val;
}

/** Set the assignee filter ('' = all, ASSIGNEE_UNASSIGNED = none, or a name). */
export function setAssignee(val: string): void {
  state.assignee = val;
}

/** Set category IDs filter (replaces current selection). */
export function setCategoryIds(ids: number[]): void {
  state.category_ids = ids;
}

/** Toggle a single category ID in the filter (add if absent, remove if present). */
export function toggleCategoryId(id: number): void {
  const idx = state.category_ids.indexOf(id);
  if (idx >= 0) {
    state.category_ids.splice(idx, 1);
  } else {
    state.category_ids = [...state.category_ids, id];
  }
}

/** Hide or show a column on the board. */
export function toggleColumnHidden(columnId: number): void {
  const idx = state.hidden_columns.indexOf(columnId);
  if (idx >= 0) {
    state.hidden_columns.splice(idx, 1);
  } else {
    state.hidden_columns = [...state.hidden_columns, columnId];
  }
}

/** True when the column is currently hidden from the board. */
export function isColumnHidden(columnId: number): boolean {
  return state.hidden_columns.includes(columnId);
}

/** Set the sort override for a specific column. */
export function setSortBy(columnId: number, sort: string): void {
  state.sort_by[columnId] = sort;
}

/** Get the sort override for a specific column (empty string = use column default). */
export function getSortBy(columnId: number): string {
  return state.sort_by[columnId] ?? '';
}

/** Reset all filters to their default values. */
/**
 * Apply a date preset to the date_from/date_to filters. Empty preset clears the
 * range; 'custom' keeps the current dates (the user edits them manually).
 */
export function setDatePreset(preset: string): void {
  state.date_preset = preset;
  if (preset === '') {
    state.date_from = '';
    state.date_to = '';
    return;
  }
  if (preset === 'custom') return;
  const range = getDateRangeForPreset(preset);
  if (range) {
    state.date_from = range.from;
    state.date_to = range.to;
  }
}
