<script lang="ts">
  import * as AppBindings from '../../../bindings/task-todo/app';
  import type * as models from '../../../bindings/task-todo/internal/models';
  import { Dialogs } from '@wailsio/runtime';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import Icon from '../ui/Icon.svelte';
  import VirtualList from './VirtualList.svelte';
  import { t } from '../i18n/index.svelte.ts';
  import { toastSuccess } from '../stores/toasts.svelte.ts';
  import { errorMessage } from '../utils/errors';
  import { todayISO } from '../utils/dates';

  const ROW_HEIGHT = 56;
  const RECENT_LIMIT = 20;
  const SEARCH_DEBOUNCE_MS = 250;

  let {
    open = false,
    onClose = () => {},
    onExported = () => {},
  }: {
    open?: boolean;
    onClose?: () => void;
    onExported?: () => void;
  } = $props();

  let tasks = $state<models.TaskSummary[]>([]);
  // Ordered selection: the right column shows the export order.
  let selectedIds = $state<number[]>([]);
  let search = $state('');
  let debouncedSearch = $state('');
  let showAll = $state(false);
  let loading = $state(false);
  let busy = $state(false);
  let error = $state('');

  $effect(() => {
    const term = search;
    const timer = setTimeout(() => {
      debouncedSearch = term;
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  });

  const selectedSet = $derived(new Set(selectedIds));
  const isSearching = $derived(debouncedSearch.trim().length > 0);
  const unselected = $derived(tasks.filter((task) => !selectedSet.has(task.id)));
  const matches = $derived.by(() => {
    const q = debouncedSearch.trim().toLowerCase();
    return q ? unselected.filter((task) => task.title.toLowerCase().includes(q)) : unselected;
  });
  // Without a search the left list starts with only the most recent tasks and
  // expands to the whole catalog on demand.
  const isCollapsed = $derived(!isSearching && !showAll && unselected.length > RECENT_LIMIT);
  const available = $derived.by(() => {
    if (isSearching) return matches;
    if (showAll || unselected.length <= RECENT_LIMIT) return unselected;
    return unselected.slice(0, RECENT_LIMIT);
  });
  const scopeLabel = $derived.by(() => {
    if (isSearching) return t('transfer.searchResults');
    if (isCollapsed) return t('transfer.recent');
    return t('transfer.allAvailable');
  });
  const scopeIcon = $derived(isSearching ? 'search' : isCollapsed ? 'clock' : 'list');
  const selectAllLabel = $derived.by(() => {
    const count = available.length;
    if (isSearching) {
      return count === 1
        ? t('transfer.selectAllMatchesOne')
        : t('transfer.selectAllMatches', { count });
    }
    if (isCollapsed) {
      return count === 1
        ? t('transfer.selectAllRecentOne')
        : t('transfer.selectAllRecent', { count });
    }
    return count === 1
      ? t('transfer.selectAllAvailableOne')
      : t('transfer.selectAllAvailable', { count });
  });
  const selectedTasks = $derived(
    selectedIds
      .map((id) => tasks.find((task) => task.id === id))
      .filter((task): task is models.TaskSummary => task !== undefined),
  );

  $effect(() => {
    if (open) void load();
    else {
      search = '';
      debouncedSearch = '';
      error = '';
    }
  });

  async function load() {
    loading = true;
    error = '';
    selectedIds = [];
    search = '';
    debouncedSearch = '';
    showAll = false;
    try {
      tasks = await AppBindings.ListExportableTasks();
    } catch (e) {
      error = errorMessage(e);
    } finally {
      loading = false;
    }
  }

  function addTask(id: number) {
    if (!selectedIds.includes(id)) selectedIds = [...selectedIds, id];
  }

  function removeTask(id: number) {
    selectedIds = selectedIds.filter((value) => value !== id);
  }

  function addAllVisible() {
    const next = [...selectedIds];
    for (const task of available) {
      if (!next.includes(task.id)) next.push(task.id);
    }
    selectedIds = next;
  }

  async function exportSelected() {
    const ids = selectedIds;
    if (ids.length === 0) return;
    busy = true;
    error = '';
    try {
      const path = await Dialogs.SaveFile({
        Title: t('transfer.exportTitle'),
        Filename: `kantick-tareas-${todayISO()}.zip`,
        Filters: [{ DisplayName: 'KanTick tasks', Pattern: '*.zip' }],
        ButtonText: t('transfer.exportButton'),
      });
      if (!path) return;
      const result = await AppBindings.ExportTasks(ids, path);
      toastSuccess(
        t('transfer.exportDone', {
          tasks: result.tasks,
          attachments: result.attachments,
        }),
      );
      onExported();
      onClose();
    } catch (e) {
      error = errorMessage(e);
    } finally {
      busy = false;
    }
  }
</script>

{#snippet availableRow(task: models.TaskSummary)}
  <button
    type="button"
    class="virtual-row flex h-full w-full items-center gap-2 border-b px-3 text-left text-sm"
    style="border-color: var(--border)"
    title={t('transfer.export')}
    onclick={() => addTask(task.id)}
  >
    <span class="min-w-0 flex-1 truncate" style="color: var(--text)">{task.title}</span>
    <span class="flex-shrink-0 text-xs tabular-nums" style="color: var(--text-muted)">
      #{task.id}
    </span>
    <span
      class="flex h-6 w-6 flex-shrink-0 items-center justify-center rounded-md"
      style="background: var(--bg-hover); color: var(--text-secondary)"
    >
      <Icon name="chevron-right" size={14} />
    </span>
  </button>
{/snippet}

{#snippet selectedRow(task: models.TaskSummary)}
  <button
    type="button"
    class="virtual-row flex h-full w-full items-center gap-2 border-b px-3 text-left text-sm"
    style="border-color: var(--border)"
    title={t('transfer.clearSelection')}
    onclick={() => removeTask(task.id)}
  >
    <span
      class="flex h-6 w-6 flex-shrink-0 items-center justify-center rounded-md"
      style="background: var(--bg-hover); color: var(--text-secondary)"
    >
      <Icon name="chevron-left" size={14} />
    </span>
    <span class="min-w-0 flex-1 truncate" style="color: var(--text)">{task.title}</span>
    <span class="flex-shrink-0 text-xs tabular-nums" style="color: var(--text-muted)">
      #{task.id}
    </span>
  </button>
{/snippet}

<Modal {open} {onClose} size="xl" ariaLabelledBy="export-tasks-title">
  <div class="flex max-h-[86vh] flex-col">
    <div class="flex items-start gap-3 px-6 pt-6">
      <div
        class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl"
        style="background: var(--accent-soft); color: var(--accent)"
      >
        <Icon name="download" size={20} />
      </div>
      <div class="min-w-0 flex-1">
        <h2 id="export-tasks-title" class="text-base font-semibold" style="color: var(--text)">
          {t('transfer.exportTitle')}
        </h2>
        <p class="mt-1 text-sm" style="color: var(--text-secondary)">
          {t('transfer.exportHint')}
        </p>
        <p class="mt-2 inline-flex items-center gap-1.5 text-xs" style="color: var(--text-muted)">
          <Icon name="info" size={13} />
          {t('transfer.metaExport')}
        </p>
      </div>
    </div>

    <div class="mt-4 px-6">
      <div class="relative">
        <span
          class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2"
          style="color: var(--text-muted)"
        >
          <Icon name="search" size={15} />
        </span>
        <input
          class="input pl-9"
          placeholder={t('transfer.filterPlaceholder')}
          bind:value={search}
          data-autofocus
        />
      </div>
    </div>

    {#if error}
      <div
        class="mx-6 mt-3 flex items-start gap-2 rounded-lg px-3 py-2 text-sm"
        role="alert"
        style="background: var(--danger-soft); color: var(--danger)"
      >
        <Icon name="alert" size={15} />
        <span>{error}</span>
      </div>
    {/if}

    {#if loading}
      <div
        class="flex flex-1 flex-col items-center justify-center gap-2 p-10 text-sm"
        style="color: var(--text-muted)"
      >
        <span class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"
        ></span>
        {t('common.loading')}
      </div>
    {:else}
      <div class="mt-3 grid h-[30rem] grid-cols-1 gap-3 px-6 md:h-[24rem] md:grid-cols-2">
        <!-- Available (left) -->
        <div
          class="flex min-h-0 flex-col overflow-hidden rounded-xl border"
          style="border-color: var(--border); background: var(--bg-surface)"
        >
          <div
            class="flex flex-shrink-0 items-center justify-between gap-2 border-b px-3 py-2"
            style="border-color: var(--border)"
          >
            <span
              class="inline-flex min-w-0 items-center gap-1.5 text-sm font-medium"
              style="color: var(--text)"
            >
              <span class="truncate">{t('transfer.available')}</span>
              <span class="badge">{available.length}</span>
              {#if available.length !== unselected.length}
                <span class="text-xs font-normal" style="color: var(--text-muted)">
                  {t('transfer.ofTotal', { total: unselected.length })}
                </span>
              {/if}
            </span>
            {#if !isSearching && unselected.length > RECENT_LIMIT}
              <Button variant="ghost" size="sm" onclick={() => (showAll = !showAll)}>
                {showAll
                  ? t('transfer.showRecent')
                  : t('transfer.showAllCount', { count: unselected.length })}
              </Button>
            {/if}
          </div>
          <div
            class="flex flex-shrink-0 items-center justify-between gap-2 border-b px-3 py-1.5"
            style="border-color: var(--border)"
          >
            <span
              class="inline-flex min-w-0 items-center gap-1.5 text-xs"
              style="color: var(--text-muted)"
            >
              <Icon name={scopeIcon} size={13} />
              <span class="truncate">{scopeLabel}</span>
            </span>
            <Button
              variant="secondary"
              size="sm"
              disabled={available.length === 0}
              onclick={addAllVisible}
            >
              {selectAllLabel}
            </Button>
          </div>
          <VirtualList
            items={available}
            itemHeight={ROW_HEIGHT}
            resetKey={isSearching ? debouncedSearch : showAll ? 'all' : 'recent'}
            emptyIcon={isSearching ? 'search' : 'inbox'}
            emptyText={isSearching ? t('common.noResults') : t('transfer.noAvailable')}
          >
            {#snippet children(task)}
              {@render availableRow(task)}
            {/snippet}
          </VirtualList>
        </div>

        <!-- Selected to export (right) -->
        <div
          class="flex min-h-0 flex-col overflow-hidden rounded-xl border"
          style="border-color: var(--border); background: var(--bg-subtle)"
        >
          <div
            class="flex flex-shrink-0 items-center justify-between gap-2 border-b px-3 py-2"
            style="border-color: var(--border)"
          >
            <span
              class="inline-flex items-center gap-1.5 text-sm font-medium"
              style="color: var(--text)"
            >
              {t('transfer.selectedTitle')}
              <span class="badge">{selectedTasks.length}</span>
            </span>
            <Button
              variant="secondary"
              size="sm"
              disabled={selectedIds.length === 0}
              onclick={() => (selectedIds = [])}
            >
              {t('transfer.clearSelection')}
            </Button>
          </div>
          <VirtualList
            items={selectedTasks}
            itemHeight={ROW_HEIGHT}
            emptyIcon="download"
            emptyText={t('transfer.noSelected')}
          >
            {#snippet children(task)}
              {@render selectedRow(task)}
            {/snippet}
          </VirtualList>
        </div>
      </div>
    {/if}

    <div
      class="mt-4 flex items-center justify-between gap-3 border-t px-6 py-4"
      style="border-color: var(--border)"
    >
      <span class="text-xs" style="color: var(--text-muted)">
        {t('transfer.selectedOf', { selected: selectedIds.length, total: tasks.length })}
      </span>
      <div class="flex gap-2">
        <Button variant="secondary" onclick={onClose}>{t('common.cancel')}</Button>
        <Button
          variant="primary"
          icon="download"
          loading={busy}
          disabled={selectedIds.length === 0 || busy}
          onclick={exportSelected}
        >
          {busy
            ? t('transfer.working')
            : selectedIds.length === 1
              ? t('transfer.exportButtonOne')
              : t('transfer.exportButtonCount', { count: selectedIds.length })}
        </Button>
      </div>
    </div>
  </div>
</Modal>
