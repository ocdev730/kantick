import { describe, it, expect } from 'vitest';
import { getCatalogGroups, normalizeSearch, stripVariation } from './emojiCatalog';

describe('catálogo completo de emojis', () => {
  it('incluye los emojis base y las variantes de tono de piel', () => {
    const groups = getCatalogGroups('es');
    const base = groups.flatMap((group) => group.emojis);
    const skins = base.flatMap((item) => item.skins);
    expect(base.length).toBeGreaterThan(1900);
    expect(base.length + skins.length).toBeGreaterThan(3900);

    const wave = base.find((item) => item.emoji === '👋');
    expect(wave?.skins.length).toBe(5);
    expect(wave?.skins.every((skin) => skin.length > 0)).toBe(true);
  });

  it('etiqueta y busca en el idioma activo', () => {
    const rocketEs = getCatalogGroups('es')
      .flatMap((group) => group.emojis)
      .find((item) => item.emoji === '🚀');
    const rocketEn = getCatalogGroups('en')
      .flatMap((group) => group.emojis)
      .find((item) => item.emoji === '🚀');
    expect(rocketEs?.label).toBe('cohete');
    expect(rocketEn?.label).toBe('rocket');
    expect(rocketEs?.search).toContain(normalizeSearch('cohete'));
    expect(rocketEs?.search).toContain('rocket'); // curated keywords merged in
  });

  it('normaliza acentos y selectores de variación', () => {
    expect(normalizeSearch('Diseño')).toBe('diseno');
    expect(stripVariation('☑️')).toBe(stripVariation('☑'));
  });
});
