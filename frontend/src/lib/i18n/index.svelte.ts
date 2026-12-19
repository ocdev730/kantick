/**
 * i18n runtime: reactive locale + `t()`.
 *
 * Used in components as `t('nav.board')`, `t('card.open', { title: task.title })`.
 * The keys come from `messages.ts` (typed), so a typo fails the type-check.
 * Switching language re-renders everything that uses `t()`, because it reads
 * the locale reactive state.
 */
import {
  DEFAULT_LOCALE,
  LOCALE_TAGS,
  LOCALES,
  detectPreferredLocale,
  isLocale,
  messages,
  resolveLocale,
  type Locale,
  type MessageKey,
} from './messages';

function systemLanguageTags(): string[] {
  if (typeof navigator === 'undefined') return [];
  const tags = Array.isArray(navigator.languages) ? [...navigator.languages] : [];
  if (navigator.language && !tags.includes(navigator.language)) tags.push(navigator.language);
  return tags;
}

/** Machine language on startup, before any stored preference is loaded. */
export function detectSystemLocale(): Locale {
  return detectPreferredLocale(systemLanguageTags());
}

const initialLocale = detectSystemLocale();
const state = $state<{ locale: Locale }>({ locale: initialLocale });
if (typeof document !== 'undefined') {
  document.documentElement.lang = initialLocale;
}

/** Active locale. */
export function getLocale(): Locale {
  return state.locale;
}

/** BCP-47 tag for Intl (dates and numbers). */
export function getLocaleTag(): string {
  return LOCALE_TAGS[state.locale];
}

/** Idiomas disponibles. */
export function getLocales(): { id: Locale; name: string }[] {
  return LOCALES;
}

/** Changes the locale without touching <html lang> (useful in tests). */
export function setLocale(locale: Locale | string): void {
  state.locale = resolveLocale(typeof locale === 'string' ? locale : locale);
}

/**
 * Applies the locale to the document (`<html lang>`) and makes it active.
 * Accepts an unknown stored value and falls back to the default.
 */
export function applyLocale(locale: string | undefined | null = state.locale): Locale {
  const next = resolveLocale(locale);
  state.locale = next;
  if (typeof document !== 'undefined') {
    document.documentElement.lang = next;
  }
  return next;
}

/** Initial locale: the stored preference, otherwise the machine language. */
export function initLocale(saved: string | undefined | null): Locale {
  const next = isLocale(saved) ? saved : detectSystemLocale();
  applyLocale(next);
  return next;
}

/** Applies the language stored in settings (`language`) on startup. */
export function applySavedLocale(settings: Record<string, string> | undefined): Locale {
  return initLocale(settings?.language);
}

/** Translates a key and replaces the `{name}` placeholders. */
export function t(key: MessageKey, params?: Record<string, string | number>): string {
  const template = messages[state.locale][key] ?? messages[DEFAULT_LOCALE][key] ?? key;
  if (!params) return template;
  return template.replace(/\{(\w+)\}/g, (match, name: string) =>
    name in params ? String(params[name]) : match,
  );
}
