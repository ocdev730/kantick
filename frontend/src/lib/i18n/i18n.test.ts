import { describe, it, expect, beforeEach, vi } from 'vitest';
import {
  DEFAULT_LOCALE,
  LOCALES,
  LOCALE_TAGS,
  detectLocale,
  detectPreferredLocale,
  isLocale,
  matchLocale,
  messages,
  resolveLocale,
  type Locale,
} from './messages';
import {
  applyLocale,
  detectSystemLocale,
  getLocale,
  getLocaleTag,
  initLocale,
  setLocale,
  t,
} from './index.svelte.ts';
import { applySavedLocale } from './index.svelte.ts';

const locales: Locale[] = ['es', 'en', 'pt'];
const placeholders = (value: string): string[] =>
  [...value.matchAll(/\{(\w+)\}/g)].map((m) => m[1]).sort();

describe('diccionario de mensajes', () => {
  it('expone los tres idiomas soportados', () => {
    expect(LOCALES.map((l) => l.id)).toEqual(['es', 'en', 'pt']);
    for (const tag of Object.values(LOCALE_TAGS)) expect(tag).toMatch(/^[a-z]{2}-[A-Z]{2}$/);
  });

  it('en y pt tienen exactamente las mismas claves que es', () => {
    const reference = Object.keys(messages.es).sort();
    expect(Object.keys(messages.en).sort()).toEqual(reference);
    expect(Object.keys(messages.pt).sort()).toEqual(reference);
  });

  it('ningún idioma deja textos vacíos', () => {
    for (const locale of locales) {
      for (const [key, value] of Object.entries(messages[locale])) {
        expect(value.trim(), `${locale}.${key}`).not.toBe('');
      }
    }
  });

  it('los placeholders coinciden entre idiomas', () => {
    for (const key of Object.keys(messages.es) as (keyof typeof messages.es)[]) {
      const expected = placeholders(messages.es[key]);
      for (const locale of ['en', 'pt'] as const) {
        expect(placeholders(messages[locale][key]), `${locale}.${key}`).toEqual(expected);
      }
    }
  });

  it('no deja anglicismos sueltos en es/pt', () => {
    const anglicisms = [
      'board',
      'task',
      'inline',
      'settings',
      'search',
      'save',
      'drag',
      'drop',
      'deadline',
      'backlog',
      'top',
    ];
    for (const locale of ['es', 'pt'] as const) {
      for (const [key, value] of Object.entries(messages[locale])) {
        if (key === 'app.name') continue; // product name
        const text = value.replace(/\{[a-zA-Z]+\}/g, ' ').toLowerCase();
        for (const word of anglicisms) {
          const re = new RegExp(`(^|[^a-záéíóúãõçüñ])${word}($|[^a-záéíóúãõçüñ])`, 'i');
          expect(re.test(text), `${locale}.${key}: «${value}» contiene «${word}»`).toBe(false);
        }
      }
    }
  });

  it('resuelve locales desconocidos al inglés', () => {
    expect(DEFAULT_LOCALE).toBe('en');
    expect(resolveLocale('pt')).toBe('pt');
    expect(resolveLocale('fr')).toBe('en');
    expect(resolveLocale(undefined)).toBe('en');
    expect(isLocale('en')).toBe(true);
    expect(isLocale('de')).toBe(false);
  });

  it('detecta el idioma del sistema por tag BCP-47', () => {
    expect(detectLocale('es-AR')).toBe('es');
    expect(detectLocale('es_MX')).toBe('es');
    expect(detectLocale('pt-BR')).toBe('pt');
    expect(detectLocale('en-US')).toBe('en');
    expect(detectLocale('pt_BR')).toBe('pt');
    expect(detectLocale('fr-FR')).toBe('en');
    expect(detectLocale(undefined)).toBe('en');
  });

  it('elige el primer idioma soportado de la lista de preferencias', () => {
    expect(matchLocale('fr-FR')).toBeNull();
    expect(detectPreferredLocale(['fr-FR', 'pt-BR', 'en-US'])).toBe('pt');
    expect(detectPreferredLocale(['de-DE', 'en-GB'])).toBe('en');
    expect(detectPreferredLocale(['fr-FR'])).toBe('en');
    expect(detectPreferredLocale([])).toBe('en');
    expect(detectPreferredLocale(undefined)).toBe('en');
  });
});

describe('runtime i18n', () => {
  beforeEach(() => {
    setLocale('es');
    applyLocale('es');
  });

  it('traduce sin parámetros', () => {
    expect(t('nav.board')).toBe('Tablero');
    setLocale('en');
    expect(t('nav.board')).toBe('Board');
    setLocale('pt');
    expect(t('nav.metrics')).toBe('Métricas');
  });

  it('interpola parámetros y deja intactos los desconocidos', () => {
    setLocale('es');
    expect(t('card.open', { title: 'Comprar pan' })).toBe('Abrir tarea Comprar pan');
    expect(t('common.page', { page: 2, total: 7 })).toBe('Pág. 2 de 7');
    expect(t('card.open', {})).toBe('Abrir tarea {title}');
  });

  it('applyLocale actualiza <html lang> y el tag de Intl', () => {
    applyLocale('pt');
    expect(document.documentElement.lang).toBe('pt');
    expect(getLocaleTag()).toBe('pt-BR');
    expect(getLocale()).toBe('pt');
  });

  it('initLocale prioriza la preferencia guardada', () => {
    expect(initLocale('en')).toBe('en');
    expect(document.documentElement.lang).toBe('en');
  });

  it('sin preferencia válida usa el idioma de la máquina', () => {
    const languages = vi
      .spyOn(window.navigator, 'languages', 'get')
      .mockReturnValue(['fr-FR', 'pt-BR', 'en-US']);
    const language = vi.spyOn(window.navigator, 'language', 'get').mockReturnValue('fr-FR');
    try {
      expect(detectSystemLocale()).toBe('pt');
      expect(initLocale(undefined)).toBe('pt');
      expect(initLocale('fr')).toBe('pt');
      expect(document.documentElement.lang).toBe('pt');
    } finally {
      languages.mockRestore();
      language.mockRestore();
    }
  });

  it('usa navigator.language si navigator.languages no trae un idioma soportado', () => {
    const languages = vi.spyOn(window.navigator, 'languages', 'get').mockReturnValue(['fr-FR']);
    const language = vi.spyOn(window.navigator, 'language', 'get').mockReturnValue('en-US');
    try {
      expect(detectSystemLocale()).toBe('en');
    } finally {
      languages.mockRestore();
      language.mockRestore();
    }
  });

  it('applySavedLocale lee la preferencia desde settings', () => {
    expect(applySavedLocale({ language: 'pt', theme: 'dark' })).toBe('pt');
    expect(document.documentElement.lang).toBe('pt');
    expect(t('nav.board')).toBe('Quadro');
  });
});
