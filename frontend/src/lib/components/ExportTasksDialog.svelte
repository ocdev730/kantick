<script lang="ts">
  import * as AppBindings from '../../../bindings/task-todo/app';
  import type * as models from '../../../bindings/task-todo/internal/models';
  import { Dialogs } from '@wailsio/runtime';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';
  import { toastSuccess } from '../stores/toasts.svelte.ts';
  import { errorMessage } from '../utils/errors';
  import { todayISO } from '../utils/dates';

  let {
    open = false,
    onClose = () => {},
    onExported = () => {},
  }: {
    open?: boolean;
    onClose?: () => void;
    onExported?: () => void;
  } = $props();

  let tasks = $state<models.BoardTask[]>([]);
  let selected = $state<Record<number, boolean>>({});
  let search = $state('');
  let loading = $state(false);
  let busy = $state(false);
  let error = $state('');

  const filtered = $derived.by(() => {
    const q = search.trim().toLowerCase();
    if (!q) return tasks;
    return tasks.filter((task) => task.title.toLowerCase().includes(q));
  });
  const selectedIds = $derived(tasks.filter((task) => selected[task.id]).map((task) => task.id));
  const allFilteredSelected = $derived(
    filtered.length > 0 && filtered.every((task) => selected[task.id]),
  );

  $effect(() => {
    if (open) void load();
    else {
      search = '';
      error = '';
    }
  });

  async function load() {
    loading = true;
    error = '';
    selected = {};
    search = '';
    try {
      tasks = await AppBindings.ListActiveTasks();
    } catch (e) {
      error = errorMessage(e);
    } finally {
      loading = false;
    }
  }

  function toggle(id: number) {
    selected = { ...selected, [id]: !selected[id] };
  }

  function toggleAllFiltered() {
    if (allFilteredSelected) {
      const next = { ...selected };
      for (const task of filtered) delete next[task.id];
      selected = next;
    } else {
      const next = { ...selected };
      for (const task of filtered) next[task.id] = true;
      selected = next;
    }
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

<Modal {open} {onClose} size="lg" ariaLabelledBy="export-tasks-title">
  <div class="flex max-h-[84vh] flex-col">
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

    <div class="mt-4 flex flex-wrap items-center gap-2 px-6">
      <div class="relative min-w-[12rem] flex-1">
        <span
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2"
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
      <Button variant="secondary" size="sm" onclick={toggleAllFiltered}>
        {allFilteredSelected ? t('transfer.clearSelection') : t('transfer.selectAll')}
      </Button>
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

    <div
      class="scroll-area mx-6 mt-3 min-h-[11rem] flex-1 rounded-xl border"
      style="border-color: var(--border); background: var(--bg-surface)"
    >
      {#if loading}
        <div
          class="flex flex-col items-center justify-center gap-2 p-10 text-sm"
          style="color: var(--text-muted)"
        >
          <span
            class="h-4 w-4 animate-spin rounded-full border-2 border-current border-t-transparent"
          ></span>
          {t('common.loading')}
        </div>
      {:else if filtered.length === 0}
        <div
          class="flex flex-col items-center justify-center gap-2 p-10 text-sm"
          style="color: var(--text-muted)"
        >
          <Icon name={search.trim() ? 'search' : 'inbox'} size={22} />
          <span>{search.trim() ? t('common.noResults') : t('transfer.noTasks')}</span>
        </div>
      {:else}
        {#each filtered as task (task.id)}
          <label
            class="flex cursor-pointer items-center gap-3 border-b px-3.5 py-2.5 text-sm transition-colors last:border-b-0"
            style="border-color: var(--border)"
          >
            <input
              type="checkbox"
              class="flex-shrink-0"
              style="accent-color: var(--accent)"
              checked={Boolean(selected[task.id])}
              onchange={() => toggle(task.id)}
            />
            <span class="min-w-0 flex-1 truncate font-medium" style="color: var(--text)">
              {task.title}
            </span>
            <span class="flex-shrink-0 text-xs tabular-nums" style="color: var(--text-muted)">
              #{task.id}
            </span>
          </label>
        {/each}
      {/if}
    </div>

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
