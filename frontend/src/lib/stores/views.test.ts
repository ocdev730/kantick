import { describe, it, expect } from 'vitest';
import { getCurrentView, navigate } from './views.svelte.ts';

describe('views store', () => {
  it('defaults to tablero', () => {
    expect(getCurrentView()).toBe('tablero');
  });

  it('navigate changes the view', () => {
    navigate('backlog');
    expect(getCurrentView()).toBe('backlog');

    navigate('metricas');
    expect(getCurrentView()).toBe('metricas');
  });

  it('navigate accepts all valid views', () => {
    const views = ['backlog', 'tablero', 'metricas', 'config'] as const;
    for (const v of views) {
      navigate(v);
      expect(getCurrentView()).toBe(v);
    }
  });
});
