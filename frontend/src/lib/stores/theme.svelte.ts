/**
 * Theme store — mode (light/dark/system) + colour palette.
 *
 * The mode lives in the `dark` class on <html> (Tailwind and Chart.js use it)
 * and the palette in the `data-palette` attribute; the colour values are in
 * app.css.
 */
import { DEFAULT_PALETTE, resolvePaletteId } from '../themes.ts';

/** Theme mode for the application. */
export type ThemeMode = 'system' | 'light' | 'dark';

/** Mode actually applied once `system` has been resolved. */
export type EffectiveMode = 'light' | 'dark';

// $state cannot be directly exported if reassigned, so we use a reactive object.
// revision bumps every time the theme is applied so canvas charts can redraw.
const state = $state<{ value: ThemeMode; palette: string; revision: number }>({
  value: 'system',
  palette: DEFAULT_PALETTE,
  revision: 0,
});

/** Get the current theme value. */
export function getTheme(): ThemeMode {
  return state.value;
}

/** Set the current theme value. */
export function setTheme(mode: ThemeMode): void {
  state.value = mode;
}

/** Get the current palette id. */
export function getPaletteId(): string {
  return state.palette;
}

/** Set the current palette id (validated against the catalog). */
export function setPalette(id: string): void {
  state.palette = resolvePaletteId(id);
}

/** Monotonic counter bumped whenever applyTheme runs (reactive for canvas charts). */
export function getThemeRevision(): number {
  return state.revision;
}

/** Testable helper to check if system prefers dark mode. */
export function prefersDark(): boolean {
  if (typeof window === 'undefined' || !window.matchMedia) return false;
  return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

/** Effective mode (light/dark) for the current mode. */
export function getEffectiveMode(): EffectiveMode {
  if (state.value === 'dark') return 'dark';
  if (state.value === 'light') return 'light';
  return prefersDark() ? 'dark' : 'light';
}

/**
 * Apply the current theme to the document element.
 * With no arguments it applies the current state; with arguments it updates it.
 */
export function applyTheme(mode: ThemeMode = state.value, palette?: string): void {
  state.value = mode;
  if (palette !== undefined) state.palette = resolvePaletteId(palette);
  state.revision += 1;
  if (typeof document === 'undefined') return;

  const html = document.documentElement;
  const dark = mode === 'dark' || (mode === 'system' && prefersDark());
  html.classList.toggle('dark', dark);
  html.dataset.palette = state.palette;
  // Drop the bootstrap inline background from index.html so the palette tokens
  // take over, and mirror the choice for the next startup's early theme paint.
  html.style.removeProperty('background-color');
  try {
    localStorage.setItem('kantick-theme', state.value);
    localStorage.setItem('kantick-palette', state.palette);
  } catch {
    // localStorage can be unavailable (private mode); the DB remains the source.
  }
}

/** Cycle through system -> dark -> light -> system (the palette does not change). */
export function cycleTheme(): void {
  const order: ThemeMode[] = ['system', 'dark', 'light'];
  const currentIndex = order.indexOf(state.value);
  const nextIndex = (currentIndex + 1) % order.length;
  state.value = order[nextIndex];
  applyTheme(state.value);
}
