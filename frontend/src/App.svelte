<script lang="ts">
  import { onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import './app.css';
  import { getCurrentView, navigate, type View } from './lib/stores/views.svelte.ts';
  import { requestRefresh } from './lib/stores/refresh.svelte.ts';
  import { jsonEqual } from './lib/utils/equal';
  import { getTheme, cycleTheme, applyTheme, setTheme } from './lib/stores/theme.svelte.ts';
  import { resolvePaletteId } from './lib/themes.ts';
  import { getSettings, loadSettings, updateSetting } from './lib/stores/settings.svelte.ts';
  import { toastError, toastSuccess } from './lib/stores/toasts.svelte.ts';
  import { applySavedLocale, t } from './lib/i18n/index.svelte.ts';
  import type { MessageKey } from './lib/i18n/messages.ts';
  import Backlog from './views/Backlog.svelte';
  import Tablero from './views/Tablero.svelte';
  import Metricas from './views/Metricas.svelte';
  import Config from './views/Config.svelte';
  import TaskModal from './lib/components/TaskModal.svelte';
  import ExportTasksDialog from './lib/components/ExportTasksDialog.svelte';
  import ImportTasksDialog from './lib/components/ImportTasksDialog.svelte';
  import TimerPendingDialog from './lib/components/TimerPendingDialog.svelte';
  import ToastContainer from './lib/components/ToastContainer.svelte';
  import Icon from './lib/ui/Icon.svelte';
  import IconButton from './lib/ui/IconButton.svelte';
  import Button from './lib/ui/Button.svelte';
  import { dismissable } from './lib/ui/dismissable';
  import { portal } from './lib/ui/portal';
  import { anchored } from './lib/ui/anchored';
  import type { IconName } from './lib/ui/icons';
  import * as AppBindings from '../bindings/task-todo/app';
  import type * as models from '../bindings/task-todo/internal/models';
  import { errorMessage } from './lib/utils/errors';

  /** Navigation tab definitions. */
  /** Navigation tab definitions: the text is resolved with t() to follow the locale. */
  const tabs: { id: View; key: MessageKey; icon: IconName }[] = [
    { id: 'backlog', key: 'nav.backlog', icon: 'list' },
    { id: 'tablero', key: 'nav.board', icon: 'board' },
    { id: 'metricas', key: 'nav.metrics', icon: 'chart' },
    { id: 'config', key: 'nav.config', icon: 'settings' },
  ];

  // New task modal state
  let showNewTaskModal = $state(false);
  let showImportDialog = $state(false);
  let showExportDialog = $state(false);
  let showTransferMenu = $state(false);
  let transferMenuButton = $state<HTMLElement | null>(null);
  let transferMenuEl = $state<HTMLDivElement | null>(null);
  // Bumped after creating a task from the global modal so the active view
  // remounts and reloads its data (otherwise it keeps showing stale lists).
  let taskRevision = $state(0);
  let columns = $state<models.Column[]>([]);
  let categories = $state<models.Category[]>([]);
  let startupError = $state('');
  // Views mount only after settings, locale and first-run defaults are ready.
  let appReady = $state(false);

  const themeIcon: IconName = $derived(
    getTheme() === 'dark' ? 'moon' : getTheme() === 'light' ? 'sun' : 'monitor',
  );

  function getSetting(key: string, fallback: string): string {
    return getSettings()[key] ?? fallback;
  }

  async function loadInitialData() {
    try {
      startupError = await AppBindings.GetStartupError();
      if (startupError) toastError(t('app.startupError', { message: errorMessage(startupError) }));
    } catch (e) {
      console.error('Error checking startup status:', e);
    }
    await loadSettings();
    const locale = applySavedLocale(getSettings());
    if (!getSettings().language) {
      try {
        await updateSetting('language', locale);
      } catch (e) {
        console.warn('No se pudo guardar el idioma por defecto:', e);
      }
    }
    try {
      await AppBindings.EnsureDefaults(locale);
    } catch (e) {
      console.error('Error ensuring default columns and category:', e);
      toastError(t('app.startupError', { message: errorMessage(e) }));
    }
    const savedTheme = getSettings().theme;
    if (savedTheme === 'system' || savedTheme === 'light' || savedTheme === 'dark') {
      setTheme(savedTheme);
    }
    applyTheme(getTheme(), resolvePaletteId(getSettings().theme_palette));
    try {
      const [cols, cats] = await Promise.all([
        AppBindings.GetColumns(),
        AppBindings.GetCategories(),
      ]);
      columns = cols;
      categories = cats;
    } catch (e) {
      console.error('Error loading data for new task button:', e);
    }
  }

  async function handleCycleTheme() {
    cycleTheme();
    try {
      await updateSetting('theme', getTheme());
    } catch (e) {
      toastError(t('toast.themeError', { message: errorMessage(e) }));
    }
  }

  function handleGlobalKeydown(e: KeyboardEvent) {
    if (!(e.ctrlKey || e.metaKey)) return;
    // Don't trigger global shortcuts over an open dialog.
    if (document.querySelector('[role="dialog"]')) return;
    const key = e.key.toLowerCase();
    if (key === 'n') {
      e.preventDefault();
      showNewTaskModal = true;
    } else if (key === 'k') {
      e.preventDefault();
      const input = document.querySelector<HTMLInputElement>('[data-search-input]');
      input?.focus();
      input?.select();
    }
  }

  // External refresh (e.g. `kantick refresh`): coalesce bursts of events, then
  // reload settings/catalogs and bump the revision so the active view refreshes
  // its data in place (keeping the current view, filters and scroll).
  let refreshTimer: ReturnType<typeof setTimeout> | undefined;

  function handleExternalRefresh() {
    if (refreshTimer) clearTimeout(refreshTimer);
    refreshTimer = setTimeout(() => {
      refreshTimer = undefined;
      void performExternalRefresh();
    }, 120);
  }

  async function performExternalRefresh() {
    try {
      await loadSettings();
    } catch (e) {
      console.warn('Could not reload settings on refresh:', e);
    }
    try {
      const [cols, cats] = await Promise.all([
        AppBindings.GetColumns(),
        AppBindings.GetCategories(),
      ]);
      if (!jsonEqual(columns, cols)) columns = cols;
      if (!jsonEqual(categories, cats)) categories = cats;
    } catch (e) {
      console.error('Error refreshing catalogs:', e);
    }
    requestRefresh();
  }

  // Initialize theme and settings on mount
  onMount(() => {
    applyTheme(getTheme());
    void loadInitialData().finally(() => {
      appReady = true;
    });
    window.addEventListener('keydown', handleGlobalKeydown);
    window.addEventListener('kantick:refresh', handleExternalRefresh);

    let removeMediaListener: (() => void) | undefined;
    if (typeof window !== 'undefined' && window.matchMedia) {
      const mq = window.matchMedia('(prefers-color-scheme: dark)');
      const handler = () => {
        if (getTheme() === 'system') applyTheme('system');
      };
      mq.addEventListener('change', handler);
      removeMediaListener = () => mq.removeEventListener('change', handler);
    }
    return () => {
      window.removeEventListener('keydown', handleGlobalKeydown);
      window.removeEventListener('kantick:refresh', handleExternalRefresh);
      if (refreshTimer) clearTimeout(refreshTimer);
      removeMediaListener?.();
    };
  });

  async function handleCreateTask(data: models.Task) {
    try {
      await AppBindings.CreateTask(data);
      showNewTaskModal = false;
      taskRevision += 1;
      toastSuccess(t('toast.taskCreated'));
    } catch (e) {
      console.error('Error creating task:', e);
      toastError(t('toast.saveTaskError', { message: errorMessage(e) }));
    }
  }

  async function openNewTask() {
    // Re-query catalogs so changes made in Config show up without a restart.
    // On failure keep the previous arrays and open the modal anyway.
    try {
      const [cols, cats] = await Promise.all([
        AppBindings.GetColumns(),
        AppBindings.GetCategories(),
      ]);
      columns = cols;
      categories = cats;
    } catch (e) {
      console.error('Error refreshing data for new task button:', e);
    }
    showNewTaskModal = true;
  }
</script>

<!-- Header -->
<header
  class="flex flex-none items-center justify-between gap-3 border-b px-4 py-2.5 lg:gap-5 lg:px-5 lg:py-3"
  style="border-color: var(--border); background: color-mix(in srgb, var(--bg-surface) 92%, transparent); backdrop-filter: blur(8px)"
>
  <div class="flex min-w-0 items-center gap-3 lg:gap-5">
    <div class="flex items-center gap-2.5">
      <svg
        class="h-8 w-8 flex-shrink-0 rounded-lg shadow-sm"
        viewBox="0 0 512 512"
        aria-hidden="true"
      >
        <rect width="512" height="512" rx="112" fill="#18181B" />
        <rect x="64" y="152" width="104" height="208" rx="30" fill="#FAFAFA" />
        <path
          d="M248 260 L304 316 L408 200"
          fill="none"
          stroke="#A3E635"
          stroke-width="80"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
      <div class="leading-tight">
        <h1 class="text-sm font-semibold tracking-tight" style="color: var(--text)">
          {t('app.name')}
        </h1>
        <p class="hidden text-[11px] lg:block" style="color: var(--text-muted)">
          {t('app.subtitle')}
        </p>
      </div>
    </div>
    <nav class="segmented" aria-label={t('nav.views')}>
      {#each tabs as tab (tab.id)}
        <button
          class="segment {getCurrentView() === tab.id ? 'active' : ''}"
          onclick={() => navigate(tab.id)}
          aria-current={getCurrentView() === tab.id ? 'page' : undefined}
        >
          <Icon name={tab.icon} size={15} />
          {t(tab.key)}
        </button>
      {/each}
    </nav>
  </div>

  <div class="flex flex-none items-center gap-1.5">
    <div
      class="relative"
      bind:this={transferMenuButton}
      use:dismissable={{
        enabled: showTransferMenu,
        onDismiss: () => (showTransferMenu = false),
        extra: () => transferMenuEl,
      }}
    >
      <Button
        variant="secondary"
        size="sm"
        icon="swap"
        title={t('transfer.menu')}
        onclick={() => (showTransferMenu = !showTransferMenu)}
      >
        {t('transfer.menu')}
      </Button>
      {#if showTransferMenu}
        <div
          bind:this={transferMenuEl}
          class="menu-surface fixed z-30 w-72 p-1.5"
          use:portal
          use:anchored={{ anchor: transferMenuButton, align: 'right', offset: 6 }}
        >
          <button
            type="button"
            class="transfer-menu-item"
            onclick={() => {
              showTransferMenu = false;
              showExportDialog = true;
            }}
          >
            <span class="transfer-menu-icon"><Icon name="download" size={16} /></span>
            <span class="flex min-w-0 flex-col items-start">
              <span class="text-sm font-medium" style="color: var(--text)">
                {t('transfer.export')}
              </span>
              <span class="mt-0.5 text-xs" style="color: var(--text-muted)">
                {t('transfer.exportMenuHint')}
              </span>
            </span>
          </button>
          <button
            type="button"
            class="transfer-menu-item"
            onclick={() => {
              showTransferMenu = false;
              showImportDialog = true;
            }}
          >
            <span class="transfer-menu-icon"><Icon name="upload" size={16} /></span>
            <span class="flex min-w-0 flex-col items-start">
              <span class="text-sm font-medium" style="color: var(--text)">
                {t('transfer.import')}
              </span>
              <span class="mt-0.5 text-xs" style="color: var(--text-muted)">
                {t('transfer.importMenuHint')}
              </span>
            </span>
          </button>
        </div>
      {/if}
    </div>
    <Button variant="primary" icon="plus" onclick={openNewTask}>{t('app.newTask')}</Button>
    <IconButton
      icon={themeIcon}
      label={t('app.toggleTheme')}
      title={t('app.toggleTheme')}
      onclick={handleCycleTheme}
    />
  </div>
</header>

{#if startupError}
  <div
    class="flex flex-none items-center gap-2 border-b px-5 py-2 text-sm"
    role="alert"
    style="border-color: color-mix(in srgb, var(--danger) 35%, transparent); background: var(--danger-soft); color: var(--danger)"
  >
    <Icon name="alert" size={16} />
    <span>{t('app.startupError', { message: errorMessage(startupError) })}</span>
  </div>
{/if}

<!-- Main content with view transitions (each view owns its own scroll area) -->
<main class="min-h-0 flex-1 overflow-hidden">
  {#if appReady}
    {#key `${getCurrentView()}-${taskRevision}`}
      <div class="h-full overflow-hidden" transition:fade={{ duration: 160 }}>
        {#if getCurrentView() === 'backlog'}
          <Backlog />
        {:else if getCurrentView() === 'tablero'}
          <Tablero />
        {:else if getCurrentView() === 'metricas'}
          <Metricas />
        {:else if getCurrentView() === 'config'}
          <Config />
        {/if}
      </div>
    {/key}
  {/if}
</main>

<!-- New task modal (global) -->
<TaskModal
  open={showNewTaskModal}
  task={null}
  {columns}
  {categories}
  durationFormat={getSetting('duration_format', '1h 30min')}
  hoursPerDay={parseFloat(getSetting('hours_per_day', '8')) || 8}
  onSave={handleCreateTask}
  onClose={() => (showNewTaskModal = false)}
/>

<!-- Import / export dialogs (top menu) -->
<ExportTasksDialog open={showExportDialog} onClose={() => (showExportDialog = false)} />
<ImportTasksDialog
  open={showImportDialog}
  onClose={() => (showImportDialog = false)}
  onImported={() => void performExternalRefresh()}
/>

<!-- Global timer confirmation (survives card unmounts) -->
<TimerPendingDialog />

<!-- Toast notifications -->
<ToastContainer />
