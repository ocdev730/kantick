import { describe, it, expect, beforeEach } from 'vitest';
import {
  getTheme,
  setTheme,
  getPaletteId,
  setPalette,
  getEffectiveMode,
  cycleTheme,
  applyTheme,
  prefersDark,
} from './theme.svelte.ts';
import { DEFAULT_PALETTE } from '../themes.ts';

describe('theme store', () => {
  beforeEach(() => {
    // Reset theme to default before each test
    setTheme('system');
    setPalette(DEFAULT_PALETTE);
    applyTheme('system', DEFAULT_PALETTE);
    // Reset document class
    document.documentElement.classList.remove('dark');
  });

  it('defaults to system theme', () => {
    expect(getTheme()).toBe('system');
  });

  it('defaults to the classic palette', () => {
    expect(getPaletteId()).toBe(DEFAULT_PALETTE);
  });

  it('cycleTheme cycles through system -> dark -> light -> system', () => {
    // Start at system
    expect(getTheme()).toBe('system');

    cycleTheme();
    expect(getTheme()).toBe('dark');

    cycleTheme();
    expect(getTheme()).toBe('light');

    cycleTheme();
    expect(getTheme()).toBe('system');
  });

  it('cycleTheme keeps the selected palette', () => {
    setPalette('bosque');
    applyTheme('light');
    cycleTheme();
    expect(getPaletteId()).toBe('bosque');
    expect(document.documentElement.dataset.palette).toBe('bosque');
  });

  it('applyTheme toggles dark class on html', () => {
    applyTheme('dark');
    expect(document.documentElement.classList.contains('dark')).toBe(true);

    applyTheme('light');
    expect(document.documentElement.classList.contains('dark')).toBe(false);
  });

  it('applyTheme exposes the palette as data-palette', () => {
    applyTheme('dark', 'amatista');
    expect(document.documentElement.dataset.palette).toBe('amatista');

    applyTheme('light', 'atardecer');
    expect(document.documentElement.dataset.palette).toBe('atardecer');
    expect(document.documentElement.classList.contains('dark')).toBe(false);
  });

  it('setPalette ignores unknown palettes', () => {
    setPalette('no-existe');
    expect(getPaletteId()).toBe(DEFAULT_PALETTE);
  });

  it('getEffectiveMode resolves the applied mode', () => {
    setTheme('dark');
    expect(getEffectiveMode()).toBe('dark');

    setTheme('light');
    expect(getEffectiveMode()).toBe('light');

    // jsdom no implementa matchMedia: system cae en light
    setTheme('system');
    expect(getEffectiveMode()).toBe('light');
  });

  it('prefersDark returns false when matchMedia is not available', () => {
    // jsdom doesn't implement matchMedia by default
    expect(prefersDark()).toBe(false);
  });

  it('mirrors theme and palette to localStorage and clears the bootstrap background', () => {
    applyTheme('dark', 'nord');
    expect(localStorage.getItem('kantick-theme')).toBe('dark');
    expect(localStorage.getItem('kantick-palette')).toBe('nord');

    document.documentElement.style.backgroundColor = '#18181b';
    applyTheme('light', 'clasico');
    expect(localStorage.getItem('kantick-theme')).toBe('light');
    expect(localStorage.getItem('kantick-palette')).toBe('clasico');
    expect(document.documentElement.style.backgroundColor).toBe('');
  });
});
