/**
 * Settings store — cached application settings from the backend.
 */
import * as App from '../../../bindings/task-todo/app';
import { jsonEqual } from '../utils/equal';

interface SettingsMap {
  [key: string]: string;
}

const state = $state<{ settings: SettingsMap; loaded: boolean }>({
  settings: {},
  loaded: false,
});

/** Get the settings cache. */
export function getSettings(): SettingsMap {
  return state.settings;
}

/** Check if settings have been loaded. */
export function isLoaded(): boolean {
  return state.loaded;
}

/** Load settings from the backend. */
export async function loadSettings(): Promise<void> {
  try {
    const loaded = await App.GetSettings();
    const next = Object.fromEntries(
      Object.entries(loaded).filter((entry): entry is [string, string] => entry[1] !== undefined),
    );
    // Skip the in-place rewrite when nothing changed so views are not re-rendered.
    if (!jsonEqual(state.settings, next)) {
      replaceSettings(next);
    }
    state.loaded = true;
  } catch (e) {
    console.error('Error loading settings:', e);
    replaceSettings({});
    state.loaded = true;
  }
}

/** Mutate the cached object in place so existing references stay reactive. */
function replaceSettings(next: SettingsMap): void {
  for (const key of Object.keys(state.settings)) {
    delete state.settings[key];
  }
  Object.assign(state.settings, next);
}

/** Get a single setting value with fallback. */
export function getSettingValue(settings: SettingsMap, key: string, fallback: string): string {
  return settings[key] ?? fallback;
}

/** Update a single setting on the backend and refresh cache. Throws on failure. */
export async function updateSetting(key: string, value: string): Promise<void> {
  try {
    await App.UpdateSetting(key, value);
    state.settings[key] = value;
  } catch (e) {
    console.error('Error updating setting:', e);
    throw e;
  }
}
