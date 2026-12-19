/**
 * Catalogue of the app colour palettes.
 *
 * Every palette defines the same variables in light and dark mode; the actual
 * values live in `palettes.css` (OKLCH ramps with WCAG AA contrast verified)
 * under `:root` / `.dark` for the default KanTick palette and
 * `html[data-palette='<id>']` / `html.dark[data-palette='<id>']` for every
 * palette, including Clásico. The theme store only sets the `data-palette`
 * attribute on <html>.
 *
 * `preview` are the swatches drawn by the Config selector (mini mockup).
 */

/** Variables every palette must define, in both modes. */
export const REQUIRED_TOKENS = [
  'bg-app',
  'bg-surface',
  'bg-subtle',
  'bg-hover',
  'border',
  'border-strong',
  'text',
  'text-secondary',
  'text-muted',
  'accent',
  'accent-hover',
  'accent-soft',
  'accent-border',
  'accent-contrast',
  'danger',
  'danger-hover',
  'danger-soft',
  'danger-contrast',
  'success',
  'success-soft',
  'warning',
  'warning-soft',
  'shadow-sm',
  'shadow-md',
  'shadow-lg',
] as const;

export type ThemeToken = (typeof REQUIRED_TOKENS)[number];

import type { MessageKey } from './i18n/messages.ts';

/** Swatch colours for the palette selector. */
export interface PalettePreview {
  bg: string;
  surface: string;
  accent: string;
  text: string;
  border: string;
}

export interface Palette {
  id: string;
  /** i18n key of the visible name. */
  nameKey: MessageKey;
  /** i18n key of the short description. */
  hintKey: MessageKey;
  light: PalettePreview;
  dark: PalettePreview;
}

export const PALETTES: Palette[] = [
  {
    id: 'clasico',
    nameKey: 'palette.clasico',
    hintKey: 'palette.clasicoHint',
    light: {
      bg: '#edf4ff',
      surface: '#fbfeff',
      accent: '#1c65c8',
      text: '#192332',
      border: '#b9c3d2',
    },
    dark: {
      bg: '#0e141e',
      surface: '#19212c',
      accent: '#81bcff',
      text: '#ecf2fb',
      border: '#485364',
    },
  },
  {
    id: 'oceano',
    nameKey: 'palette.oceano',
    hintKey: 'palette.oceanoHint',
    light: {
      bg: '#e8f7f7',
      surface: '#f9ffff',
      accent: '#008387',
      text: '#0d2828',
      border: '#b2c8c7',
    },
    dark: {
      bg: '#071717',
      surface: '#122424',
      accent: '#00d6d6',
      text: '#e8f5f5',
      border: '#3e5858',
    },
  },
  {
    id: 'bosque',
    nameKey: 'palette.bosque',
    hintKey: 'palette.bosqueHint',
    light: {
      bg: '#ecf7ee',
      surface: '#fbfffb',
      accent: '#008231',
      text: '#17271b',
      border: '#b8c7bb',
    },
    dark: {
      bg: '#0c170f',
      surface: '#18241b',
      accent: '#6dd48d',
      text: '#ebf5ed',
      border: '#46584a',
    },
  },
  {
    id: 'amatista',
    nameKey: 'palette.amatista',
    hintKey: 'palette.amatistaHint',
    light: {
      bg: '#f5f1fd',
      surface: '#fefdff',
      accent: '#7a4aba',
      text: '#251f30',
      border: '#c5bfd0',
    },
    dark: {
      bg: '#15121c',
      surface: '#221e2a',
      accent: '#c9a5ff',
      text: '#f3f0fa',
      border: '#554f62',
    },
  },
  {
    id: 'atardecer',
    nameKey: 'palette.atardecer',
    hintKey: 'palette.atardecerHint',
    light: {
      bg: '#fef0ec',
      surface: '#fffcfa',
      accent: '#b53900',
      text: '#301e17',
      border: '#d1beb7',
    },
    dark: {
      bg: '#1c100c',
      surface: '#2b1d18',
      accent: '#ff9973',
      text: '#fbefeb',
      border: '#634d45',
    },
  },
  {
    id: 'dracula',
    nameKey: 'palette.dracula',
    hintKey: 'palette.draculaHint',
    light: {
      bg: '#f3f1f8',
      surface: '#fdfcff',
      accent: '#6f42c1',
      text: '#282a36',
      border: '#c3bdd3',
    },
    dark: {
      bg: '#21222c',
      surface: '#282a36',
      accent: '#bd93f9',
      text: '#f8f8f2',
      border: '#565b78',
    },
  },
  {
    id: 'nord',
    nameKey: 'palette.nord',
    hintKey: 'palette.nordHint',
    light: {
      bg: '#e5e9f0',
      surface: '#f8f9fc',
      accent: '#2c6b93',
      text: '#242933',
      border: '#b5c0d0',
    },
    dark: {
      bg: '#242933',
      surface: '#2e3440',
      accent: '#88c0d0',
      text: '#eceff4',
      border: '#606b82',
    },
  },
  {
    id: 'tokyo-night',
    nameKey: 'palette.tokyoNight',
    hintKey: 'palette.tokyoNightHint',
    light: {
      bg: '#e9eaf2',
      surface: '#fbfbff',
      accent: '#2f5fc4',
      text: '#1a1b26',
      border: '#b5b9cc',
    },
    dark: {
      bg: '#16161e',
      surface: '#1a1b26',
      accent: '#7aa2f7',
      text: '#c0caf5',
      border: '#4c5678',
    },
  },
  {
    id: 'catppuccin',
    nameKey: 'palette.catppuccin',
    hintKey: 'palette.catppuccinHint',
    light: {
      bg: '#e6e9ef',
      surface: '#f7f8fb',
      accent: '#1a5ce0',
      text: '#4c4f69',
      border: '#b6bcc9',
    },
    dark: {
      bg: '#11111b',
      surface: '#1e1e2e',
      accent: '#89b4fa',
      text: '#cdd6f4',
      border: '#45475a',
    },
  },
  {
    id: 'gruvbox',
    nameKey: 'palette.gruvbox',
    hintKey: 'palette.gruvboxHint',
    light: {
      bg: '#f0e4bd',
      surface: '#fdf8e2',
      accent: '#8a5406',
      text: '#3c3836',
      border: '#c9b99a',
    },
    dark: {
      bg: '#1d2021',
      surface: '#282828',
      accent: '#fabd2f',
      text: '#ebdbb2',
      border: '#665c54',
    },
  },
  {
    id: 'one-dark',
    nameKey: 'palette.oneDark',
    hintKey: 'palette.oneDarkHint',
    light: {
      bg: '#edf0f4',
      surface: '#fbfcfd',
      accent: '#2f64cf',
      text: '#24262c',
      border: '#bfc5d0',
    },
    dark: {
      bg: '#21252b',
      surface: '#282c34',
      accent: '#61afef',
      text: '#d7dae0',
      border: '#4b5263',
    },
  },
  {
    id: 'kantick',
    nameKey: 'palette.kantick',
    hintKey: 'palette.kantickHint',
    light: {
      bg: '#f4f4f5',
      surface: '#fcfcfc',
      accent: '#3f6212',
      text: '#18181b',
      border: '#a1a1aa',
    },
    dark: {
      bg: '#18181b',
      surface: '#232327',
      accent: '#a3e635',
      text: '#fafafa',
      border: '#52525b',
    },
  },
];

export const DEFAULT_PALETTE = 'kantick';

/** True when `value` is a palette id from the catalogue. */
export function isPaletteId(value: string | undefined | null): boolean {
  if (!value) return false;
  return PALETTES.some((p) => p.id === value);
}

/** Returns the valid palette id, or the default when missing or unknown. */
export function resolvePaletteId(value: string | undefined | null): string {
  return isPaletteId(value) ? (value as string) : DEFAULT_PALETTE;
}

/** Looks up a palette by id (always returns one: falls back to the default). */
export function getPalette(id: string): Palette {
  const resolved = resolvePaletteId(id);
  return PALETTES.find((p) => p.id === resolved) ?? (PALETTES[0] as Palette);
}
