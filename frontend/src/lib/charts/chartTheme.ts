/** Read the current design tokens so Chart.js canvas text/grid match the theme. */
export interface ChartThemeColors {
  text: string;
  grid: string;
  accent: string;
  surface: string;
}

/** Applies an alpha channel to a hex colour token; other formats are returned as-is. */
export function withAlpha(color: string, alpha: number): string {
  const hex = color.trim();
  const match = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(hex);
  if (!match) return color;
  const raw = match[1];
  const full =
    raw.length === 3
      ? raw
          .split('')
          .map((c) => c + c)
          .join('')
      : raw;
  const r = parseInt(full.slice(0, 2), 16);
  const g = parseInt(full.slice(2, 4), 16);
  const b = parseInt(full.slice(4, 6), 16);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

export function getChartThemeColors(): ChartThemeColors {
  const read = (name: string, fallback: string): string => {
    if (typeof document === 'undefined') return fallback;
    const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    return value || fallback;
  };
  return {
    text: read('--text-muted', '#6b7280'),
    grid: read('--border', '#e5e7eb'),
    accent: read('--accent', '#2563eb'),
    surface: read('--bg-surface', '#ffffff'),
  };
}
