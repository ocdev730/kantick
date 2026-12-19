import { applyLocale, setLocale, t } from '../i18n/index.svelte.ts';
import { updateSetting as persistSetting } from '../stores/settings.svelte.ts';
import { applyTheme, setTheme } from '../stores/theme.svelte.ts';
import { toastError, toastSuccess } from '../stores/toasts.svelte.ts';
import { errorMessage } from '../utils/errors';

/**
 * Persists a setting and applies its side effects (theme/locale) with toast
 * feedback. Returns true on success, false after reporting the error.
 */
export async function updateSetting(key: string, value: string): Promise<boolean> {
  try {
    await persistSetting(key, value);
    if (key === 'theme') {
      setTheme(value as 'system' | 'light' | 'dark');
      applyTheme(value as 'system' | 'light' | 'dark');
    }
    if (key === 'language') {
      setLocale(value);
      applyLocale(value);
    }
    toastSuccess(t('toast.settingSaved'));
    return true;
  } catch (e) {
    console.error('Error updating setting:', e);
    toastError(t('toast.settingError', { message: errorMessage(e) }));
    return false;
  }
}
