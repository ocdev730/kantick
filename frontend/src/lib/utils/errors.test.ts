/// <reference types="node" />
import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { afterEach, describe, expect, it } from 'vitest';
import { setLocale } from '../i18n/index.svelte.ts';
import { messages } from '../i18n/messages.ts';
import { ERROR_KEYS, errorMessage } from './errors';

describe('errorMessage', () => {
  afterEach(() => setLocale('es'));

  it('traduce los códigos de error del backend', () => {
    setLocale('es');
    expect(errorMessage('apperr:not_found: column 3 not found')).toBe('El elemento ya no existe.');

    setLocale('en');
    expect(errorMessage(new Error('apperr:image_too_large: image too large'))).toBe(
      'The image is too large.',
    );

    setLocale('pt');
    expect(errorMessage('apperr:task_title_required: task title is required')).toBe(
      'O título da tarefa é obrigatório.',
    );
  });

  it('traduce el código de posición de toast inválida', () => {
    setLocale('en');
    expect(errorMessage('apperr:toast_position_invalid: invalid toast position "x"')).toBe(
      'Invalid notification position.',
    );
  });

  it('traduce los errores de orden de columnas', () => {
    setLocale('es');
    expect(errorMessage('apperr:column_sort_invalid: bad sort')).toBe(
      'El orden por defecto de la columna no es válido.',
    );
    expect(errorMessage('apperr:column_order_invalid: bad order')).toBe(
      'El orden de las columnas no es válido.',
    );
  });

  it('deja los errores técnicos sin código tal cual', () => {
    expect(errorMessage('query tasks: database is locked')).toBe('query tasks: database is locked');
  });

  it('todos los códigos apperr de Go tienen traducción en es/en/pt', () => {
    const candidates = [
      resolve(process.cwd(), '../internal/apperr/errors.go'),
      resolve(process.cwd(), 'internal/apperr/errors.go'),
    ];
    const goFile = candidates.find((path) => existsSync(path));
    if (!goFile) throw new Error('internal/apperr/errors.go not found from the test cwd');
    const goSource = readFileSync(goFile, 'utf8');
    const codes = [...goSource.matchAll(/Code\w+\s+Code = "([a-z0-9_]+)"/g)].map((m) => m[1]);
    expect(codes.length).toBeGreaterThan(0);

    for (const code of codes) {
      const key = ERROR_KEYS[code];
      if (!key) throw new Error(`Missing frontend mapping for apperr code ${code}`);
      for (const locale of ['es', 'en', 'pt'] as const) {
        if (!messages[locale][key]) {
          throw new Error(`Missing ${locale} translation for apperr code ${code} (${key})`);
        }
      }
    }
  });
});
