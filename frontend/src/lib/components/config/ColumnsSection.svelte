<script lang="ts">
  import { onMount, tick } from 'svelte';
  import * as App from '../../../../bindings/task-todo/app';
  import * as models from '../../../../bindings/task-todo/internal/models';
  import { toastError, toastSuccess } from '../../stores/toasts.svelte.ts';
  import ConfirmDialog from '../ConfirmDialog.svelte';
  import Modal from '../../ui/Modal.svelte';
  import Button from '../../ui/Button.svelte';
  import Icon from '../../ui/Icon.svelte';
  import IconButton from '../../ui/IconButton.svelte';
  import { errorMessage } from '../../utils/errors';
  import { t } from '../../i18n/index.svelte.ts';

  let columns = $state<models.Column[]>([]);
  let editingColumn = $state<models.Column | null>(null);
  let showingColumnForm = $state(false);
  let columnFormName = $state('');
  let columnFormColor = $state('#3B82F6');
  let columnFormSort = $state('');
  let columnDeleteTarget = $state<models.Column | null>(null);
  let columnDeleteCount = $state<number | null>(null);
  let columnNameInput = $state<HTMLInputElement | undefined>();

  const SORT_OPTIONS = [
    { value: '', key: 'common.sortManualFull' as const },
    { value: 'recent', key: 'common.sortRecent' as const },
    { value: 'oldest', key: 'common.sortOldest' as const },
    { value: 'most_hours', key: 'common.sortMostHours' as const },
    { value: 'least_hours', key: 'common.sortLeastHours' as const },
  ];

  function sortLabel(value: string | undefined): string {
    return t(SORT_OPTIONS.find((o) => o.value === (value ?? ''))?.key ?? 'common.sortManualFull');
  }

  onMount(() => {
    void loadColumns();
  });

  async function loadColumns() {
    try {
      columns = await App.GetColumns();
    } catch (e) {
      console.error('Error loading columns:', e);
    }
  }

  function openNewColumn() {
    editingColumn = null;
    columnFormName = '';
    columnFormColor = '#3B82F6';
    columnFormSort = '';
    showingColumnForm = true;
    tick().then(() => {
      if (showingColumnForm) columnNameInput?.focus();
    });
  }

  function openEditColumn(col: models.Column) {
    editingColumn = col;
    columnFormName = col.name;
    columnFormColor = col.color || '#3B82F6';
    columnFormSort = col.sort_default || '';
    showingColumnForm = true;
    tick().then(() => {
      if (showingColumnForm) columnNameInput?.focus();
    });
  }

  async function saveColumn() {
    if (!columnFormName.trim()) return;
    try {
      if (editingColumn) {
        await App.UpdateColumn(
          editingColumn.id,
          columnFormName.trim(),
          columnFormColor,
          columnFormSort,
        );
      } else {
        await App.CreateColumn(columnFormName.trim(), columnFormColor, columnFormSort);
      }
      showingColumnForm = false;
      await loadColumns();
      toastSuccess(editingColumn ? t('toast.columnUpdated') : t('toast.columnCreated'));
    } catch (e) {
      console.error('Error saving column:', e);
      toastError(t('toast.saveColumnError', { message: errorMessage(e) }));
    }
  }

  async function confirmDeleteColumn(col: models.Column) {
    try {
      const filter = new models.TaskFilter();
      filter.date_from = '';
      filter.date_to = '';
      filter.search = '';
      filter.category_ids = [];
      filter.columns = [col.id];
      filter.sort_by = '';
      filter.page = 1;
      filter.page_size = 1;
      const result = await App.GetBoardTasks(filter);
      columnDeleteCount = result?.total ?? null;
    } catch (e) {
      console.error('Error counting column tasks:', e);
      columnDeleteCount = null;
    }
    columnDeleteTarget = col;
  }

  const deleteColumnMessage = $derived.by(() => {
    if (!columnDeleteTarget) return '';
    if (columnDeleteCount === null) {
      return t('confirm.deleteColumn', { name: columnDeleteTarget.name });
    }
    if (columnDeleteCount === 0) {
      return t('confirm.deleteColumnEmpty', { name: columnDeleteTarget.name });
    }
    if (columnDeleteCount === 1) {
      return t('confirm.deleteColumnOneTask', { name: columnDeleteTarget.name });
    }
    return t('confirm.deleteColumnManyTasks', {
      name: columnDeleteTarget.name,
      count: columnDeleteCount,
    });
  });

  async function deleteColumn() {
    if (!columnDeleteTarget) return;
    try {
      await App.DeleteColumn(columnDeleteTarget.id);
      columnDeleteTarget = null;
      columnDeleteCount = null;
      await loadColumns();
      toastSuccess(t('toast.columnDeleted'));
    } catch (e) {
      console.error('Error deleting column:', e);
      toastError(t('toast.deleteColumnError', { message: errorMessage(e) }));
      columnDeleteTarget = null;
      columnDeleteCount = null;
    }
  }

  async function moveColumnUp(index: number) {
    if (index <= 0) return;
    const ids = columns.map((c) => c.id);
    [ids[index - 1], ids[index]] = [ids[index], ids[index - 1]];
    try {
      await App.ReorderColumns(ids);
      await loadColumns();
    } catch (e) {
      console.error('Error reordering columns:', e);
    }
  }

  async function moveColumnDown(index: number) {
    if (index >= columns.length - 1) return;
    const ids = columns.map((c) => c.id);
    [ids[index], ids[index + 1]] = [ids[index + 1], ids[index]];
    try {
      await App.ReorderColumns(ids);
      await loadColumns();
    } catch (e) {
      console.error('Error reordering columns:', e);
    }
  }
</script>

<div>
  <div class="flex items-center justify-between mb-2">
    <h2 class="text-lg font-semibold" style="color: var(--text)">
      {t('config.columnsTitle')}
    </h2>
    <button class="btn btn-primary btn-sm" onclick={openNewColumn}>
      <Icon name="plus" size={14} />
      {t('config.newColumn')}
    </button>
  </div>
  <p class="mb-4 text-sm" style="color: var(--text-muted)">
    {t('config.columnsHint')}
  </p>

  {#if columns.length === 0}
    <p class="text-sm" style="color: var(--text-muted)">{t('config.noColumns')}</p>
  {:else}
    <div class="space-y-2">
      {#each columns as col, i (col.id)}
        <div class="card flex items-center gap-3 p-3">
          <!-- Color indicator -->
          <span
            class="inline-block w-4 h-4 rounded-full flex-shrink-0"
            style="background-color: {col.color || '#ccc'}"
          ></span>

          <!-- Column info -->
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium" style="color: var(--text)">{col.name}</p>
            <p class="text-xs" style="color: var(--text-muted)">
              {t('config.columnOrderLabel', { label: sortLabel(col.sort_default) })}
            </p>
          </div>

          <!-- Up/down reorder -->
          <div class="flex flex-col gap-0.5">
            <IconButton
              icon="chevron-up"
              label={t('config.moveUp')}
              small
              disabled={i === 0}
              onclick={() => moveColumnUp(i)}
            />
            <IconButton
              icon="chevron-down"
              label={t('config.moveDown')}
              small
              disabled={i === columns.length - 1}
              onclick={() => moveColumnDown(i)}
            />
          </div>

          <!-- Edit / Delete -->
          <IconButton
            icon="pencil"
            label={t('config.editColumn')}
            small
            onclick={() => openEditColumn(col)}
          />
          <IconButton
            icon="trash"
            label={t('config.deleteColumn')}
            small
            onclick={() => confirmDeleteColumn(col)}
          />
        </div>
      {/each}
    </div>
  {/if}

  <!-- Column form modal -->
  <Modal
    open={showingColumnForm}
    onClose={() => (showingColumnForm = false)}
    size="md"
    ariaLabelledBy="col-form-title"
    autofocusSelector="#col-name"
  >
    <div
      class="flex items-center justify-between border-b px-5 py-4"
      style="border-color: var(--border)"
    >
      <h3 id="col-form-title" class="text-base font-semibold">
        {editingColumn ? t('config.editColumn') : t('config.newColumn')}
      </h3>
      <IconButton icon="x" label={t('common.close')} onclick={() => (showingColumnForm = false)} />
    </div>

    <div class="scroll-area space-y-4 p-5">
      <div>
        <label for="col-name" class="mb-1 block text-sm font-medium">{t('common.name')}</label>
        <input
          id="col-name"
          type="text"
          bind:this={columnNameInput}
          bind:value={columnFormName}
          placeholder={t('config.columnName')}
          class="input"
        />
      </div>
      <div>
        <label for="col-color" class="mb-1 block text-sm font-medium">
          {t('common.color')}
        </label>
        <div class="flex items-center gap-2">
          <input
            type="color"
            bind:value={columnFormColor}
            aria-label={t('config.pickColor')}
            class="h-9 w-10 cursor-pointer rounded border p-0.5"
            style="border-color: var(--border-strong)"
          />
          <input
            id="col-color"
            type="text"
            bind:value={columnFormColor}
            class="input flex-1 font-mono"
          />
        </div>
      </div>
      <div>
        <label for="col-sort" class="mb-1 block text-sm font-medium">
          {t('config.defaultSort')}
        </label>
        <select id="col-sort" bind:value={columnFormSort} class="select">
          {#each SORT_OPTIONS as opt (opt.value)}
            <option value={opt.value}>{t(opt.key)}</option>
          {/each}
        </select>
      </div>
    </div>

    <div
      class="flex justify-end gap-2 border-t px-5 py-4"
      style="border-color: var(--border); background: var(--bg-subtle)"
    >
      <Button variant="secondary" onclick={() => (showingColumnForm = false)}>
        {t('common.cancel')}
      </Button>
      <Button variant="primary" onclick={saveColumn} disabled={!columnFormName.trim()}>
        {editingColumn ? t('common.save') : t('config.newColumn')}
      </Button>
    </div>
  </Modal>

  <!-- Column delete confirmation -->
  <ConfirmDialog
    open={columnDeleteTarget !== null}
    title={t('confirm.deleteColumnTitle')}
    message={deleteColumnMessage}
    confirmText={t('confirm.yes')}
    danger={true}
    onConfirm={deleteColumn}
    onCancel={() => {
      columnDeleteTarget = null;
      columnDeleteCount = null;
    }}
  />
</div>
