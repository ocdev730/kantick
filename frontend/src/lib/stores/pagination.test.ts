import { describe, it, expect } from 'vitest';
import {
  getPageSize,
  setPageSize,
  getCurrentPage,
  setCurrentPage,
  totalPages,
  pageLabel,
  canGoPrev,
  canGoNext,
} from './pagination.svelte.ts';

describe('pagination store', () => {
  it('defaults to page size 50', () => {
    expect(getPageSize()).toBe(50);
  });

  it('setPageSize updates the page size', () => {
    setPageSize(20);
    expect(getPageSize()).toBe(20);
    setPageSize(100);
    expect(getPageSize()).toBe(100);
    // Reset
    setPageSize(50);
  });

  it('defaults current page to 1 for any view', () => {
    expect(getCurrentPage('backlog')).toBe(1);
    expect(getCurrentPage('tablero')).toBe(1);
  });

  it('setCurrentPage updates page per view independently', () => {
    setCurrentPage('backlog', 3);
    setCurrentPage('tablero', 5);
    expect(getCurrentPage('backlog')).toBe(3);
    expect(getCurrentPage('tablero')).toBe(5);
    // Reset
    setCurrentPage('backlog', 1);
    setCurrentPage('tablero', 1);
  });

  it('setCurrentPage clamps to minimum 1', () => {
    setCurrentPage('backlog', 0);
    expect(getCurrentPage('backlog')).toBe(1);
    setCurrentPage('backlog', -5);
    expect(getCurrentPage('backlog')).toBe(1);
  });

  it('totalPages returns 0 for 0 items', () => {
    expect(totalPages(0)).toBe(0);
  });

  it('totalPages returns 1 for items <= page size', () => {
    expect(totalPages(30)).toBe(1);
    expect(totalPages(50)).toBe(1);
  });

  it('totalPages rounds up correctly', () => {
    setPageSize(20);
    expect(totalPages(51)).toBe(3);
    expect(totalPages(100)).toBe(5);
    setPageSize(50);
  });

  it('pageLabel shows correct range', () => {
    setPageSize(20);
    setCurrentPage('backlog', 1);
    expect(pageLabel('backlog', 45)).toBe('Mostrando 1-20 de 45');
    setCurrentPage('backlog', 3);
    expect(pageLabel('backlog', 45)).toBe('Mostrando 41-45 de 45');
    setPageSize(50);
    setCurrentPage('backlog', 1);
  });

  it('pageLabel handles empty result', () => {
    setCurrentPage('backlog', 1);
    expect(pageLabel('backlog', 0)).toBe('0 resultados');
  });

  it('canGoPrev is false on page 1', () => {
    setCurrentPage('backlog', 1);
    expect(canGoPrev('backlog')).toBe(false);
  });

  it('canGoPrev is true on page > 1', () => {
    setCurrentPage('backlog', 2);
    expect(canGoPrev('backlog')).toBe(true);
    setCurrentPage('backlog', 1);
  });

  it('canGoNext is true when not on last page', () => {
    setPageSize(20);
    setCurrentPage('backlog', 1);
    expect(canGoNext('backlog', 45)).toBe(true);
    setCurrentPage('backlog', 3);
    expect(canGoNext('backlog', 45)).toBe(false);
    setPageSize(50);
    setCurrentPage('backlog', 1);
  });

  it('canGoNext is false on last page', () => {
    setCurrentPage('backlog', 1);
    expect(canGoNext('backlog', 30)).toBe(false);
  });
});
