import type { CompactEmoji } from 'emojibase';
import enData from 'emojibase-data/en/compact.json';
import esData from 'emojibase-data/es/compact.json';
import ptData from 'emojibase-data/pt/compact.json';
import type { Locale, MessageKey } from '../i18n/messages.ts';
import { EMOJI_GROUPS } from './emojis';

export type CatalogGroupId =
  | 'smileys'
  | 'people'
  | 'nature'
  | 'food'
  | 'travel'
  | 'activities'
  | 'objects'
  | 'symbols'
  | 'flags';

export interface CatalogEmoji {
  emoji: string;
  label: string;
  /** Lowercase, unaccented `label + tags + curated keywords` for search. */
  search: string;
  /** Skin-tone variants of this emoji (empty when it has none). */
  skins: string[];
}

export interface CatalogGroup {
  id: CatalogGroupId;
  labelKey: MessageKey;
  emojis: CatalogEmoji[];
}

const GROUP_DEFS: { id: CatalogGroupId; labelKey: MessageKey; groups: (number | null)[] }[] = [
  { id: 'smileys', labelKey: 'config.emojiGroupSmileys', groups: [0] },
  // Group 2 holds skin-tone/hair components, kept with people.
  { id: 'people', labelKey: 'config.emojiGroupPeople', groups: [1, 2] },
  { id: 'nature', labelKey: 'config.emojiGroupNature', groups: [3] },
  { id: 'food', labelKey: 'config.emojiGroupFood', groups: [4] },
  { id: 'travel', labelKey: 'config.emojiGroupTravel', groups: [5] },
  { id: 'activities', labelKey: 'config.emojiGroupActivities', groups: [6] },
  { id: 'objects', labelKey: 'config.emojiGroupObjects', groups: [7] },
  { id: 'symbols', labelKey: 'config.emojiGroupSymbols', groups: [8] },
  // Regional indicators (no group) are part of the flag set.
  { id: 'flags', labelKey: 'config.emojiGroupFlags', groups: [9, null] },
];

const SOURCES: Record<Locale, CompactEmoji[]> = {
  en: enData as CompactEmoji[],
  es: esData as CompactEmoji[],
  pt: ptData as CompactEmoji[],
};

const curatedKeywords = new Map<string, string>();
for (const group of EMOJI_GROUPS) {
  for (const item of group.emojis) {
    curatedKeywords.set(stripVariation(item.emoji), item.keywords);
  }
}

/** Removes variation selectors so `☑️` and `☑` compare equal. */
export function stripVariation(emoji: string): string {
  return emoji.replace(/\uFE0F/g, '');
}

/** Lowercase and remove diacritics so `diseño` matches `diseno`. */
export function normalizeSearch(text: string): string {
  return text
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .trim();
}

const cache = new Map<Locale, CatalogGroup[]>();

/** Full emojibase catalog (base emojis + skin variants) grouped for the picker. */
export function getCatalogGroups(locale: Locale): CatalogGroup[] {
  const cached = cache.get(locale);
  if (cached) return cached;

  const source = SOURCES[locale] ?? SOURCES.es;
  const result = GROUP_DEFS.map((def) => {
    const emojis = source
      .filter((entry) => def.groups.includes(entry.group ?? null))
      .sort((a, b) => (a.order ?? 0) - (b.order ?? 0))
      .map<CatalogEmoji>((entry) => {
        const extra = curatedKeywords.get(stripVariation(entry.unicode)) ?? '';
        const search = normalizeSearch(
          [entry.label, ...(entry.tags ?? []), extra].filter(Boolean).join(' '),
        );
        return {
          emoji: entry.unicode,
          label: entry.label,
          search,
          skins: (entry.skins ?? []).map((skin) => skin.unicode),
        };
      });
    return { id: def.id, labelKey: def.labelKey, emojis };
  });

  cache.set(locale, result);
  return result;
}
