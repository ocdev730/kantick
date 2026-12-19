import { describe, it, expect } from 'vitest';
import {
  PALETTES,
  DEFAULT_PALETTE,
  REQUIRED_TOKENS,
  isPaletteId,
  resolvePaletteId,
  getPalette,
} from './themes';
import { messages } from './i18n/messages';

describe('catálogo de paletas', () => {
  it('expone el contrato de tokens (25 variables por modo)', () => {
    expect(REQUIRED_TOKENS).toHaveLength(25);
    expect(new Set(REQUIRED_TOKENS).size).toBe(REQUIRED_TOKENS.length);
    expect(REQUIRED_TOKENS).toContain('accent');
    expect(REQUIRED_TOKENS).toContain('accent-contrast');
    expect(REQUIRED_TOKENS).toContain('bg-surface');
  });

  it('los ids son únicos y el default existe', () => {
    const ids = PALETTES.map((p) => p.id);
    expect(new Set(ids).size).toBe(ids.length);
    expect(isPaletteId(DEFAULT_PALETTE)).toBe(true);
  });

  it('cada paleta trae nombre, descripción y muestras claras/oscuras', () => {
    for (const palette of PALETTES) {
      for (const locale of ['es', 'en', 'pt'] as const) {
        expect(messages[locale][palette.nameKey].length).toBeGreaterThan(0);
        expect(messages[locale][palette.hintKey].length).toBeGreaterThan(0);
      }
      for (const mode of ['light', 'dark'] as const) {
        const preview = palette[mode];
        for (const key of ['bg', 'surface', 'accent', 'text', 'border'] as const) {
          expect(preview[key], `${palette.id}.${mode}.${key}`).toMatch(/^#[0-9a-f]{6}$/i);
        }
      }
    }
  });

  it('resolvePaletteId cae al default con valores desconocidos', () => {
    expect(resolvePaletteId('bosque')).toBe('bosque');
    expect(resolvePaletteId('')).toBe(DEFAULT_PALETTE);
    expect(resolvePaletteId(undefined)).toBe(DEFAULT_PALETTE);
    expect(resolvePaletteId('neón')).toBe(DEFAULT_PALETTE);
  });

  it('getPalette devuelve la paleta pedida o la default', () => {
    expect(getPalette('oceano').id).toBe('oceano');
    expect(messages.es[getPalette('oceano').nameKey]).toBe('Océano');
    expect(getPalette('neón').id).toBe(DEFAULT_PALETTE);
  });
});
