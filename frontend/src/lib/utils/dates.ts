/**
 * Date helpers shared by filters, metrics and forms. All dates are handled in
 * the user's local timezone and serialized as YYYY-MM-DD (never via
 * toISOString, which shifts the day in negative UTC offsets).
 */
import { format, startOfMonth, endOfMonth, startOfWeek, endOfWeek, subMonths } from 'date-fns';
import { getLocale } from '../i18n/index.svelte.ts';
import { getSettingValue, getSettings } from '../stores/settings.svelte.ts';

export type DatePreset = 'today' | 'this_week' | 'this_month' | 'last_month' | 'custom' | '';

/** Format a Date as a local YYYY-MM-DD string. */
export function toISODate(date: Date): string {
  return format(date, 'yyyy-MM-dd');
}

/** Local today as YYYY-MM-DD. */
export function todayISO(): string {
  return toISODate(new Date());
}

/**
 * Resolve a date preset to an inclusive local date range.
 * Returns null for 'custom' or unknown presets.
 */
export function getDateRangeForPreset(
  preset: string,
  now: Date = new Date(),
): { from: string; to: string } | null {
  switch (preset) {
    case 'today': {
      const today = toISODate(now);
      return { from: today, to: today };
    }
    case 'this_week':
      return {
        from: toISODate(startOfWeek(now, { weekStartsOn: 1 })),
        to: toISODate(endOfWeek(now, { weekStartsOn: 1 })),
      };
    case 'this_month':
      return { from: toISODate(startOfMonth(now)), to: toISODate(endOfMonth(now)) };
    case 'last_month': {
      const last = subMonths(now, 1);
      return { from: toISODate(startOfMonth(last)), to: toISODate(endOfMonth(last)) };
    }
    default:
      return null;
  }
}

/** Resolve the active date pattern: explicit preference or locale default. */
export function resolveDatePattern(selected: string | undefined, locale = getLocale()): string {
  switch (selected) {
    case 'dd/MM/yyyy':
    case 'MM/dd/yyyy':
    case 'yyyy-MM-dd':
      return selected;
    default:
      return locale === 'en' ? 'MM/dd/yyyy' : 'dd/MM/yyyy';
  }
}

function activeDatePattern(): string {
  const selected = getSettingValue(getSettings(), 'date_format', 'auto');
  return resolveDatePattern(selected);
}

/** Date-only value using the configured date format (default follows locale). */
export function formatDate(value: string): string {
  const raw = value?.slice(0, 10);
  if (!raw) return '';
  const date = new Date(`${raw}T00:00:00`);
  if (Number.isNaN(date.getTime())) return raw;
  return format(date, activeDatePattern());
}

/**
 * Entry date + time using the configured date format (default follows the
 * active language).
 */
export function formatWorkDateTime(workDate: string, recordedAt: string): string {
  const rawDate = workDate?.slice(0, 10);
  if (!rawDate) return '';
  const date = new Date(`${rawDate}T00:00:00`);
  const datePart = Number.isNaN(date.getTime()) ? rawDate : format(date, activeDatePattern());
  const recorded = new Date(recordedAt);
  if (!recordedAt || Number.isNaN(recorded.getTime())) return datePart;
  return `${datePart} ${format(recorded, 'HH:mm')}`;
}

/** Date + time for audit log entries using the configured date format. */
export function formatDateTime(value: string): string {
  if (!value) return '';
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value.slice(0, 16).replace('T', ' ');
  return `${format(date, activeDatePattern())} ${format(date, 'HH:mm')}`;
}
