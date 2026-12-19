<script lang="ts">
  import {
    applyTheme,
    getEffectiveMode,
    getPaletteId,
    setPalette,
  } from '../../stores/theme.svelte.ts';
  import { getSettings as getSharedSettings } from '../../stores/settings.svelte.ts';
  import { updateSetting } from '../../services/settings';
  import { PALETTES, resolvePaletteId } from '../../themes.ts';
  import Icon from '../../ui/Icon.svelte';
  import { t } from '../../i18n/index.svelte.ts';

  const THEME_OPTIONS = [
    { value: 'system', key: 'config.themeSystem' as const },
    { value: 'light', key: 'config.themeLight' as const },
    { value: 'dark', key: 'config.themeDark' as const },
  ];

  function getSetting(key: string, fallback: string): string {
    return getSharedSettings()[key] ?? fallback;
  }

  async function applyPalette(id: string) {
    if (id === getPaletteId()) return;
    const previous = getPaletteId();
    setPalette(id);
    applyTheme();
    const ok = await updateSetting('theme_palette', id);
    if (!ok) {
      setPalette(resolvePaletteId(previous));
      applyTheme();
    }
  }
</script>

<div class="card max-w-2xl p-5">
  <h2 class="mb-4 text-base font-semibold" style="color: var(--text)">
    {t('config.appearanceTitle')}
  </h2>

  <div class="space-y-5">
    <!-- Theme -->
    <div>
      <label
        for="theme"
        class="mb-1 block text-sm font-medium"
        style="color: var(--text-secondary)"
      >
        {t('config.theme')}
      </label>
      <select
        id="theme"
        value={getSetting('theme', 'system')}
        onchange={(e) => void updateSetting('theme', (e.target as HTMLSelectElement).value)}
        class="select"
      >
        {#each THEME_OPTIONS as opt (opt.value)}
          <option value={opt.value}>{t(opt.key)}</option>
        {/each}
      </select>
    </div>

    <!-- Palette -->
    <div>
      <span class="mb-1 block text-sm font-medium" style="color: var(--text-secondary)">
        {t('config.palette')}
      </span>
      <div class="grid gap-2 sm:grid-cols-2">
        {#each PALETTES as palette (palette.id)}
          {@const preview = getEffectiveMode() === 'dark' ? palette.dark : palette.light}
          {@const selected = getPaletteId() === palette.id}
          <button
            type="button"
            class="card flex items-center gap-3 p-2.5 text-left"
            style={selected
              ? 'border-color: var(--accent); box-shadow: 0 0 0 2px var(--accent-border)'
              : ''}
            aria-pressed={selected}
            aria-label={t('config.paletteLabel', { name: t(palette.nameKey) })}
            onclick={() => void applyPalette(palette.id)}
          >
            <span
              class="flex h-10 w-14 flex-shrink-0 flex-col justify-between rounded-md border p-1"
              style="background: {preview.bg}; border-color: {preview.border}"
            >
              <span class="block h-2 rounded-sm" style="background: {preview.surface}"></span>
              <span class="flex items-center gap-1">
                <span
                  class="block h-2 w-2 flex-shrink-0 rounded-full"
                  style="background: {preview.accent}"
                ></span>
                <span
                  class="block h-1 flex-1 rounded-full"
                  style="background: {preview.text}; opacity: 0.55"
                ></span>
              </span>
            </span>
            <span class="min-w-0 flex-1">
              <span class="block text-sm font-medium" style="color: var(--text)">
                {t(palette.nameKey)}
              </span>
              <span class="block text-xs" style="color: var(--text-muted)">
                {t(palette.hintKey)}
              </span>
            </span>
            {#if selected}
              <span class="flex-shrink-0" style="color: var(--accent)">
                <Icon name="check" size={16} />
              </span>
            {/if}
          </button>
        {/each}
      </div>
      <p class="mt-1 text-xs" style="color: var(--text-muted)">
        {t('config.paletteHint')}
      </p>
    </div>
  </div>
</div>
