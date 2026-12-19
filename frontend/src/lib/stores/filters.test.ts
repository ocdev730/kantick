import { describe, it, expect } from 'vitest';
import { todayISO } from '../utils/dates';
import {
  getFilters,
  setDateFrom,
  setDateTo,
  setSearch,
  setCategoryIds,
  toggleCategoryId,
  toggleColumnHidden,
  isColumnHidden,
  setSortBy,
  getSortBy,
  setDatePreset,
} from './filters.svelte.ts';

describe('filters store', () => {
  it('defaults search to empty', () => {
    expect(getFilters().search).toBe('');
  });

  it('setSearch updates the search term', () => {
    setSearch('test task');
    expect(getFilters().search).toBe('test task');
    setSearch('');
  });

  it('setDateFrom updates date_from', () => {
    setDateFrom('2025-06-01');
    expect(getFilters().date_from).toBe('2025-06-01');
    setDateFrom('');
  });

  it('setDateTo updates date_to', () => {
    setDateTo('2025-06-30');
    expect(getFilters().date_to).toBe('2025-06-30');
    setDateTo('');
  });

  it('setCategoryIds updates category filter', () => {
    setCategoryIds([1, 2, 3]);
    const ids = getFilters().category_ids;
    expect(ids).toHaveLength(3);
    expect(ids).toContain(1);
    expect(ids).toContain(2);
    expect(ids).toContain(3);
    setCategoryIds([]);
  });

  it('toggleCategoryId adds and removes ids', () => {
    toggleCategoryId(1);
    expect(getFilters().category_ids).toContain(1);
    toggleCategoryId(2);
    expect(getFilters().category_ids).toHaveLength(2);
    toggleCategoryId(1);
    expect(getFilters().category_ids).not.toContain(1);
    expect(getFilters().category_ids).toHaveLength(1);
    // Cleanup
    toggleCategoryId(2);
  });

  it('hides no columns by default', () => {
    expect(getFilters().hidden_columns).toEqual([]);
  });

  it('toggleColumnHidden adds and removes hidden column IDs', () => {
    toggleColumnHidden(1);
    expect(isColumnHidden(1)).toBe(true);
    expect(isColumnHidden(2)).toBe(false);
    toggleColumnHidden(2);
    expect(isColumnHidden(2)).toBe(true);
    toggleColumnHidden(1);
    expect(isColumnHidden(1)).toBe(false);
    expect(isColumnHidden(2)).toBe(true);
    // Reset
    toggleColumnHidden(2);
  });

  it('setSortBy stores sort per column', () => {
    setSortBy(1, 'recent');
    expect(getSortBy(1)).toBe('recent');
    setSortBy(2, 'oldest');
    expect(getSortBy(2)).toBe('oldest');
    setSortBy(1, '');
  });

  it('getSortBy defaults to empty string', () => {
    expect(getSortBy(999)).toBe('');
  });

  it('setDatePreset "today" sets date_from and date_to to local today', () => {
    setDatePreset('today');
    const today = todayISO();
    expect(getFilters().date_from).toBe(today);
    expect(getFilters().date_to).toBe(today);
    expect(getFilters().date_preset).toBe('today');
    setDatePreset('');
  });

  it('setDatePreset empty clears the date range and preset', () => {
    setDatePreset('this_month');
    expect(getFilters().date_from).toBeTruthy();
    setDatePreset('');
    expect(getFilters().date_preset).toBe('');
    expect(getFilters().date_from).toBe('');
    expect(getFilters().date_to).toBe('');
  });

  it('setDatePreset "this_week" sets to start/end of current week', () => {
    setDatePreset('this_week');
    expect(getFilters().date_from).toBeTruthy();
    expect(getFilters().date_to).toBeTruthy();
    setDatePreset('');
  });

  it('setDatePreset "this_month" sets to start/end of current month', () => {
    setDatePreset('this_month');
    expect(getFilters().date_from).toBeTruthy();
    expect(getFilters().date_to).toBeTruthy();
    expect(
      getFilters().date_to.endsWith('-31') ||
        getFilters().date_to.endsWith('-30') ||
        getFilters().date_to.endsWith('-28') ||
        getFilters().date_to.endsWith('-29'),
    ).toBe(true);
    setDatePreset('');
  });

  it('setDatePreset "last_month" sets to previous month', () => {
    setDatePreset('last_month');
    expect(getFilters().date_from).toBeTruthy();
    expect(getFilters().date_to).toBeTruthy();
    setDatePreset('');
  });

  it('setDatePreset "custom" keeps the current dates', () => {
    setDateFrom('2025-03-01');
    setDateTo('2025-03-15');
    setDatePreset('custom');
    expect(getFilters().date_preset).toBe('custom');
    expect(getFilters().date_from).toBe('2025-03-01');
    expect(getFilters().date_to).toBe('2025-03-15');
    setDatePreset('');
  });
});
