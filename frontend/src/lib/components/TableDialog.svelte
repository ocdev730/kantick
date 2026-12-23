<script lang="ts">
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    open = false,
    onClose = () => {},
    onInsert = (_options: { rows: number; cols: number; headerRow: boolean }) => {},
  }: {
    open?: boolean;
    onClose?: () => void;
    onInsert?: (options: { rows: number; cols: number; headerRow: boolean }) => void;
  } = $props();

  const MIN_SIZE = 1;
  const MAX_SIZE = 20;

  let rows = $state(3);
  let cols = $state(3);
  let headerRow = $state(true);

  $effect(() => {
    if (!open) return;
    rows = 3;
    cols = 3;
    headerRow = true;
  });

  const previewRows = $derived(clamp(rows));
  const previewCols = $derived(clamp(cols));

  function clamp(value: number): number {
    const numeric = Math.trunc(Number(value));
    if (!Number.isFinite(numeric)) return MIN_SIZE;
    return Math.min(MAX_SIZE, Math.max(MIN_SIZE, numeric));
  }

  function insert() {
    onInsert({ rows: clamp(rows), cols: clamp(cols), headerRow });
  }
</script>

<Modal {open} {onClose} size="sm" ariaLabelledBy="table-dialog-title">
  <div class="flex items-center justify-between border-b p-4" style="border-color: var(--border)">
    <div class="flex items-center gap-2">
      <Icon name="table" size={18} />
      <h2 id="table-dialog-title" class="text-base font-semibold" style="color: var(--text)">
        {t('editor.tableTitle')}
      </h2>
    </div>
    <IconButton icon="x" label={t('common.close')} onclick={onClose} />
  </div>

  <div class="grid gap-4 p-4">
    <div class="grid grid-cols-2 gap-3">
      <div>
        <label for="table-dialog-rows" class="mb-1 block text-sm font-medium">
          {t('editor.tableRows')}
        </label>
        <input
          id="table-dialog-rows"
          type="number"
          min={MIN_SIZE}
          max={MAX_SIZE}
          bind:value={rows}
          class="input w-full"
        />
      </div>
      <div>
        <label for="table-dialog-cols" class="mb-1 block text-sm font-medium">
          {t('editor.tableColumns')}
        </label>
        <input
          id="table-dialog-cols"
          type="number"
          min={MIN_SIZE}
          max={MAX_SIZE}
          bind:value={cols}
          class="input w-full"
        />
      </div>
    </div>

    <label class="flex cursor-pointer items-center gap-2 text-sm">
      <input id="table-dialog-header" type="checkbox" bind:checked={headerRow} />
      <span>{t('editor.tableHeaderRow')}</span>
    </label>

    <div
      class="overflow-auto rounded-md border p-2"
      style="border-color: var(--border)"
      aria-label={t('editor.tablePreview')}
      role="img"
    >
      <div class="grid gap-1" style="grid-template-columns: repeat({previewCols}, minmax(0, 1fr))">
        {#each Array.from({ length: previewRows * previewCols }) as _, index (index)}
          <div
            class="h-3 rounded-sm border"
            style={index < previewCols && headerRow
              ? 'background: #d1d5db; border-color: #9ca3af'
              : 'border-color: #d1d5db'}
          ></div>
        {/each}
      </div>
    </div>
  </div>

  <div
    class="flex flex-wrap justify-end gap-2 border-t p-4"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    <Button variant="secondary" onclick={onClose}>{t('common.cancel')}</Button>
    <Button variant="primary" icon="table" onclick={insert}>
      {t('editor.tableInsertConfirm')}
    </Button>
  </div>
</Modal>
