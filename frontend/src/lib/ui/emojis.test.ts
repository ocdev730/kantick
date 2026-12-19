import { describe, it, expect } from 'vitest';
import { EMOJI_GROUPS } from './emojis';
import { messages } from '../i18n/messages';

describe('catálogo de emojis', () => {
  it('no repite emojis entre grupos', () => {
    const all = EMOJI_GROUPS.flatMap((group) => group.emojis.map((item) => item.emoji));
    expect(new Set(all).size).toBe(all.length);
  });

  it('cada grupo tiene etiqueta traducida y emojis con palabras clave', () => {
    for (const group of EMOJI_GROUPS) {
      for (const locale of ['es', 'en', 'pt'] as const) {
        expect(messages[locale][group.labelKey].length).toBeGreaterThan(0);
      }
      expect(group.emojis.length).toBeGreaterThanOrEqual(10);
      for (const item of group.emojis) {
        expect(item.emoji.length).toBeGreaterThan(0);
        expect(item.keywords.trim().length).toBeGreaterThan(0);
      }
    }
  });
});
