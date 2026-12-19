import { afterEach, describe, it, expect } from 'vitest';
import { setLocale } from '../i18n/index.svelte.ts';
import {
  toISODate,
  getDateRangeForPreset,
  formatDate,
  formatWorkDateTime,
  formatDateTime,
  resolveDatePattern,
} from './dates';

describe('dates utils', () => {
  afterEach(() => setLocale('es'));

  it('formats local dates as YYYY-MM-DD without UTC shifting', () => {
    const local = new Date(2025, 11, 31, 23, 30, 0);
    expect(toISODate(local)).toBe('2025-12-31');
  });

  it('resolves today preset in local time', () => {
    const now = new Date(2025, 0, 15, 22, 0, 0);
    expect(getDateRangeForPreset('today', now)).toEqual({ from: '2025-01-15', to: '2025-01-15' });
  });

  it('resolves this_month preset to full month bounds', () => {
    const now = new Date(2025, 1, 10, 22, 0, 0);
    expect(getDateRangeForPreset('this_month', now)).toEqual({
      from: '2025-02-01',
      to: '2025-02-28',
    });
  });

  it('resolves last_month preset across year boundary', () => {
    const now = new Date(2025, 0, 10, 22, 0, 0);
    expect(getDateRangeForPreset('last_month', now)).toEqual({
      from: '2024-12-01',
      to: '2024-12-31',
    });
  });

  it('returns null for custom preset', () => {
    expect(getDateRangeForPreset('custom')).toBeNull();
  });

  it('formats dates and invalid input safely', () => {
    setLocale('es');
    expect(formatDate('2025-02-03')).toBe('03/02/2025');
    setLocale('en');
    expect(formatDate('2025-02-03')).toBe('02/03/2025');
    setLocale('es');
    expect(formatDate('')).toBe('');
    expect(formatDate('no-es-fecha')).toBe('no-es-fech');
    setLocale('es');
    expect(resolveDatePattern('auto')).toBe('dd/MM/yyyy');
    setLocale('en');
    expect(resolveDatePattern('auto')).toBe('MM/dd/yyyy');
    expect(resolveDatePattern('yyyy-MM-dd', 'en')).toBe('yyyy-MM-dd');
    expect(resolveDatePattern('dd/MM/yyyy', 'en')).toBe('dd/MM/yyyy');
    setLocale('es');
    expect(formatWorkDateTime('2025-02-03', '2025-02-03T14:05:00')).toBe('03/02/2025 14:05');
    setLocale('pt');
    expect(formatWorkDateTime('2025-02-03', '2025-02-03T14:05:00')).toBe('03/02/2025 14:05');
    setLocale('en');
    expect(formatWorkDateTime('2025-02-03', '2025-02-03T14:05:00')).toBe('02/03/2025 14:05');
    setLocale('es');
    expect(formatWorkDateTime('', '2025-02-03T14:05:00')).toBe('');
    expect(formatWorkDateTime('2025-02-03', '')).toBe('03/02/2025');
    expect(formatDateTime('2025-02-03T10:20:30Z')).not.toBe('');
    expect(formatDateTime('')).toBe('');
  });
});
