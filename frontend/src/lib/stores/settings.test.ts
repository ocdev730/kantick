import { describe, it, expect, beforeEach, vi } from 'vitest';

vi.mock('../../lib/wailsjs/wailsjs/go/main/App', () => ({
  GetSettings: vi.fn(async () => ({ theme: 'system', language: 'es' })),
  UpdateSetting: vi.fn(async () => undefined),
}));

import * as App from '../../lib/wailsjs/wailsjs/go/main/App';
import { getSettingValue, getSettings, loadSettings, updateSetting } from './settings.svelte.ts';

describe('settings store', () => {
  beforeEach(async () => {
    vi.mocked(App.UpdateSetting).mockClear();
    vi.mocked(App.GetSettings).mockResolvedValue({ theme: 'system', language: 'es' });
    await loadSettings();
  });

  it('carga los settings del backend', () => {
    expect(getSettings()).toEqual({ theme: 'system', language: 'es' });
    expect(getSettingValue(getSettings(), 'language', 'es')).toBe('es');
    expect(getSettingValue(getSettings(), 'missing', 'fallback')).toBe('fallback');
  });

  it('persiste el idioma y actualiza la caché', async () => {
    await updateSetting('language', 'pt');

    expect(App.UpdateSetting).toHaveBeenCalledWith('language', 'pt');
    expect(getSettings().language).toBe('pt');
  });

  it('propaga el error del backend sin tocar la caché', async () => {
    vi.mocked(App.UpdateSetting).mockRejectedValueOnce(new Error('boom'));

    await expect(updateSetting('language', 'fr')).rejects.toThrow('boom');
    expect(getSettings().language).toBe('es');
  });
});
