<script lang="ts">
  import { onMount } from 'svelte';
  import * as App from '../../../../bindings/task-todo/app';
  import {
    getSettings as getSharedSettings,
    isLoaded,
    loadSettings as loadSharedSettings,
  } from '../../stores/settings.svelte.ts';
  import { updateSetting } from '../../services/settings';
  import { toastError } from '../../stores/toasts.svelte.ts';
  import { getLocale, getLocales, t } from '../../i18n/index.svelte.ts';

  let settingsLoaded = $state(isLoaded());
  // Database location, as reported by the backend (absolute when the DB lives
  // outside the user's home folder).
  let databasePath = $state('');

  const DURATION_FORMATS = [
    { value: '1h 30min', label: '1h 30min' },
    { value: '1:30', label: '1:30' },
    { value: '1:30:45', label: '1:30:45' },
    { value: '1.5h', label: '1.5h' },
    { value: '90min', label: '90min' },
  ];

  const DATE_FORMATS = [
    { value: 'auto', key: 'config.dateFormatAuto' as const },
    { value: 'dd/MM/yyyy', label: 'dd/MM/yyyy HH:mm' },
    { value: 'MM/dd/yyyy', label: 'MM/dd/yyyy HH:mm' },
    { value: 'yyyy-MM-dd', label: 'yyyy-MM-dd HH:mm' },
  ];

  const TOAST_POSITIONS = [
    { value: 'bottom-right', key: 'config.toastPos.bottomRight' as const },
    { value: 'bottom-left', key: 'config.toastPos.bottomLeft' as const },
    { value: 'bottom-center', key: 'config.toastPos.bottomCenter' as const },
    { value: 'top-right', key: 'config.toastPos.topRight' as const },
    { value: 'top-left', key: 'config.toastPos.topLeft' as const },
    { value: 'top-center', key: 'config.toastPos.topCenter' as const },
  ];

  onMount(() => {
    void loadSettings();
    void loadDatabasePath();
  });

  async function loadDatabasePath() {
    try {
      databasePath = await App.GetDatabasePath();
    } catch (e) {
      console.error('Error loading database path:', e);
    }
  }

  async function loadSettings() {
    await loadSharedSettings();
    settingsLoaded = true;
  }

  function getSetting(key: string, fallback: string): string {
    return getSharedSettings()[key] ?? fallback;
  }

  async function updateHoursPerDay(e: Event) {
    const input = e.target as HTMLInputElement;
    const parsed = Number(input.value);
    if (!Number.isFinite(parsed) || parsed < 1 || parsed > 24) {
      toastError(t('toast.hoursRange'));
      input.value = getSetting('hours_per_day', '8');
      return;
    }
    const ok = await updateSetting('hours_per_day', String(parsed));
    if (!ok) input.value = getSetting('hours_per_day', '8');
  }
</script>

<div class="card max-w-2xl p-5">
  <h2 class="mb-4 text-base font-semibold" style="color: var(--text)">
    {t('config.preferencesTitle')}
  </h2>

  {#if !settingsLoaded}
    <p class="text-sm" style="color: var(--text-muted)">{t('config.loadingPreferences')}</p>
  {:else}
    <div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
      <!-- Language -->
      <div>
        <label
          for="language"
          class="mb-1 block text-sm font-medium"
          style="color: var(--text-secondary)"
        >
          {t('config.language')}
        </label>
        <select
          id="language"
          value={getLocale()}
          onchange={(e) => void updateSetting('language', (e.target as HTMLSelectElement).value)}
          class="select"
        >
          {#each getLocales() as locale (locale.id)}
            <option value={locale.id}>{locale.name}</option>
          {/each}
        </select>
        <p class="mt-1 text-xs" style="color: var(--text-muted)">
          {t('config.languageHint')}
        </p>
      </div>
      <!-- Hours per day -->
      <div>
        <label
          for="hours-per-day"
          class="mb-1 block text-sm font-medium"
          style="color: var(--text-secondary)"
        >
          {t('config.hoursPerDay')}
        </label>
        <input
          id="hours-per-day"
          type="number"
          value={getSetting('hours_per_day', '8')}
          onchange={updateHoursPerDay}
          min="1"
          max="24"
          step="0.5"
          class="input"
        />
        <p class="mt-1 text-xs" style="color: var(--text-muted)">
          {t('config.hoursPerDayHint')}
        </p>
      </div>

      <!-- Duration format -->
      <div>
        <label
          for="duration-format"
          class="mb-1 block text-sm font-medium"
          style="color: var(--text-secondary)"
        >
          {t('config.durationFormat')}
        </label>
        <select
          id="duration-format"
          value={getSetting('duration_format', '1h 30min')}
          onchange={(e) =>
            void updateSetting('duration_format', (e.target as HTMLSelectElement).value)}
          class="select"
        >
          {#each DURATION_FORMATS as fmt (fmt.value)}
            <option value={fmt.value}>{fmt.label}</option>
          {/each}
        </select>
      </div>
      <!-- Date format -->
      <div>
        <label
          for="date-format"
          class="mb-1 block text-sm font-medium"
          style="color: var(--text-secondary)"
        >
          {t('config.dateFormat')}
        </label>
        <select
          id="date-format"
          value={getSetting('date_format', 'auto')}
          onchange={(e) => void updateSetting('date_format', (e.target as HTMLSelectElement).value)}
          class="select"
        >
          {#each DATE_FORMATS as fmt (fmt.value)}
            <option value={fmt.value}>{fmt.label ?? t(fmt.key)}</option>
          {/each}
        </select>
        <p class="mt-1 text-xs" style="color: var(--text-muted)">
          {t('config.dateFormatHint')}
        </p>
      </div>
      <!-- Toast position -->
      <div>
        <label
          for="toast-position"
          class="mb-1 block text-sm font-medium"
          style="color: var(--text-secondary)"
        >
          {t('config.toastPosition')}
        </label>
        <select
          id="toast-position"
          value={getSetting('toast_position', 'bottom-right')}
          onchange={(e) =>
            void updateSetting('toast_position', (e.target as HTMLSelectElement).value)}
          class="select"
        >
          {#each TOAST_POSITIONS as pos (pos.value)}
            <option value={pos.value}>{t(pos.key)}</option>
          {/each}
        </select>
        <p class="mt-1 text-xs" style="color: var(--text-muted)">
          {t('config.toastPositionHint')}
        </p>
      </div>
      <!-- Database location (read-only, as reported by the backend) -->
      {#if databasePath}
        <div>
          <span class="mb-1 block text-sm font-medium" style="color: var(--text-secondary)">
            {t('config.dataLocation')}
          </span>
          <code
            class="block rounded-md border px-2 py-1 text-xs break-all"
            style="border-color: var(--border); background: var(--bg-subtle); color: var(--text-muted)"
            title={databasePath}
          >
            {databasePath}
          </code>
          <p class="mt-1 text-xs" style="color: var(--text-muted)">
            {t('config.dataLocationHint')}
          </p>
        </div>
      {/if}
    </div>
  {/if}
</div>
