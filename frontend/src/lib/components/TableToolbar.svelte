<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import type { IconName } from '../ui/icons';
  import { t } from '../i18n/index.svelte.ts';
  import type { MessageKey } from '../i18n/messages.ts';
  import type { ActiveTable } from 'text-rich-editor-ts/controller';

  type Align = 'left' | 'center' | 'right';

  let {
    activeTable,
    canDrag = true,
    canMoveUp = false,
    canMoveDown = false,
    onAddRowBefore = () => {},
    onAddRowAfter = () => {},
    onDeleteRow = () => {},
    onAddColumnLeft = () => {},
    onAddColumnRight = () => {},
    onDeleteColumn = () => {},
    onMergeRight = () => {},
    onMergeDown = () => {},
    onSplitCell = () => {},
    onToggleHeaderRow = () => {},
    onCellAlign = (_align: Align) => {},
    onTableWidth = (_width: number) => {},
    onTableAlign = (_align: Align) => {},
    onMoveUp = () => {},
    onMoveDown = () => {},
    onDragStart = (_event: DragEvent) => {},
    onDelete = () => {},
  }: {
    activeTable: ActiveTable;
    canDrag?: boolean;
    canMoveUp?: boolean;
    canMoveDown?: boolean;
    onAddRowBefore?: () => void;
    onAddRowAfter?: () => void;
    onDeleteRow?: () => void;
    onAddColumnLeft?: () => void;
    onAddColumnRight?: () => void;
    onDeleteColumn?: () => void;
    onMergeRight?: () => void;
    onMergeDown?: () => void;
    onSplitCell?: () => void;
    onToggleHeaderRow?: () => void;
    onCellAlign?: (align: Align) => void;
    onTableWidth?: (width: number) => void;
    onTableAlign?: (align: Align) => void;
    onMoveUp?: () => void;
    onMoveDown?: () => void;
    onDragStart?: (event: DragEvent) => void;
    onDelete?: () => void;
  } = $props();

  const tableWidths = [25, 50, 75, 100];
  const cellAlignments: { value: Align; icon: IconName; labelKey: MessageKey }[] = [
    { value: 'left', icon: 'align-left', labelKey: 'editor.tableCellAlignLeft' },
    { value: 'center', icon: 'align-center', labelKey: 'editor.tableCellAlignCenter' },
    { value: 'right', icon: 'align-right', labelKey: 'editor.tableCellAlignRight' },
  ];
  const tableAlignments: { value: Align; icon: IconName; labelKey: MessageKey }[] = [
    { value: 'left', icon: 'align-left', labelKey: 'editor.tableAlignLeft' },
    { value: 'center', icon: 'align-center', labelKey: 'editor.tableAlignCenter' },
    { value: 'right', icon: 'align-right', labelKey: 'editor.tableAlignRight' },
  ];

  const tableWidth = $derived(Number(activeTable.table.attrs.width ?? 100));
  const tableAlign = $derived(String(activeTable.table.attrs.align ?? 'left'));
  const cellAlign = $derived(activeTable.cell.attrs.align as Align | null);
  const headerActive = $derived(activeTable.cell.attrs.header === true);
  const rowOps: { icon: IconName; labelKey: MessageKey; action: () => void }[] = $derived([
    { icon: 'row-above', labelKey: 'editor.tableAddRowBefore', action: onAddRowBefore },
    { icon: 'row-below', labelKey: 'editor.tableAddRowAfter', action: onAddRowAfter },
    { icon: 'row-delete', labelKey: 'editor.tableDeleteRow', action: onDeleteRow },
  ]);
  const colOps: { icon: IconName; labelKey: MessageKey; action: () => void }[] = $derived([
    { icon: 'col-left', labelKey: 'editor.tableAddColumnLeft', action: onAddColumnLeft },
    { icon: 'col-right', labelKey: 'editor.tableAddColumnRight', action: onAddColumnRight },
    { icon: 'col-delete', labelKey: 'editor.tableDeleteColumn', action: onDeleteColumn },
  ]);

  function preventToolbarBlur(event: MouseEvent) {
    event.preventDefault();
  }
</script>

{#if canDrag}
  <span
    class="icon-btn icon-btn-sm cursor-grab"
    role="button"
    tabindex="0"
    draggable="true"
    aria-label={t('editor.dragTable')}
    title={t('editor.dragTable')}
    ondragstart={onDragStart}
  >
    <Icon name="grip" size={20} strokeWidth={4} />
  </span>
  <span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>
{/if}

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.tableMoveUp')}
  title={t('editor.tableMoveUp')}
  disabled={!canMoveUp}
  onmousedown={preventToolbarBlur}
  onclick={onMoveUp}
>
  <Icon name="chevron-up" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.tableMoveDown')}
  title={t('editor.tableMoveDown')}
  disabled={!canMoveDown}
  onmousedown={preventToolbarBlur}
  onclick={onMoveDown}
>
  <Icon name="chevron-down" size={16} />
</button>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

{#each rowOps as op (op.labelKey)}
  <button
    type="button"
    class="icon-btn icon-btn-sm"
    aria-label={t(op.labelKey)}
    title={t(op.labelKey)}
    onmousedown={preventToolbarBlur}
    onclick={op.action}
  >
    <Icon name={op.icon} size={16} />
  </button>
{/each}

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

{#each colOps as op (op.labelKey)}
  <button
    type="button"
    class="icon-btn icon-btn-sm"
    aria-label={t(op.labelKey)}
    title={t(op.labelKey)}
    onmousedown={preventToolbarBlur}
    onclick={op.action}
  >
    <Icon name={op.icon} size={16} />
  </button>
{/each}

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.tableMergeRight')}
  title={t('editor.tableMergeRight')}
  disabled={!activeTable.canMergeRight}
  onmousedown={preventToolbarBlur}
  onclick={onMergeRight}
>
  <Icon name="merge-right" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.tableMergeDown')}
  title={t('editor.tableMergeDown')}
  disabled={!activeTable.canMergeDown}
  onmousedown={preventToolbarBlur}
  onclick={onMergeDown}
>
  <Icon name="merge-down" size={16} />
</button>
<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.tableSplitCell')}
  title={t('editor.tableSplitCell')}
  disabled={!activeTable.canSplit}
  onmousedown={preventToolbarBlur}
  onclick={onSplitCell}
>
  <Icon name="split-cell" size={16} />
</button>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<button
  type="button"
  class="icon-btn icon-btn-sm {headerActive ? 'active' : ''}"
  aria-label={t('editor.tableHeaderRow')}
  title={t('editor.tableHeaderRow')}
  aria-pressed={headerActive}
  onmousedown={preventToolbarBlur}
  onclick={onToggleHeaderRow}
>
  <Icon name="header-row" size={16} />
</button>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

{#each cellAlignments as alignment (alignment.value)}
  <button
    type="button"
    class="icon-btn icon-btn-sm {cellAlign === alignment.value ? 'active' : ''}"
    aria-label={t(alignment.labelKey)}
    title={t(alignment.labelKey)}
    aria-pressed={cellAlign === alignment.value}
    onmousedown={preventToolbarBlur}
    onclick={() => onCellAlign(alignment.value)}
  >
    <Icon name={alignment.icon} size={16} />
  </button>
{/each}

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

{#each tableWidths as width (width)}
  <button
    type="button"
    class="flex h-7 min-w-8 items-center justify-center rounded px-1.5 text-[11px] font-medium tabular-nums"
    style={tableWidth === width
      ? 'background: var(--accent); color: var(--accent-contrast); font-weight: 600'
      : 'color: var(--text-secondary)'}
    aria-label={t('editor.tableWidth', { width })}
    aria-pressed={tableWidth === width}
    title={t('editor.tableWidth', { width })}
    onmousedown={preventToolbarBlur}
    onclick={() => onTableWidth(width)}
  >
    {width}%
  </button>
{/each}

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

{#each tableAlignments as alignment (alignment.value)}
  <button
    type="button"
    class="icon-btn icon-btn-sm {tableAlign === alignment.value ? 'active' : ''}"
    aria-label={t(alignment.labelKey)}
    title={t(alignment.labelKey)}
    aria-pressed={tableAlign === alignment.value}
    onmousedown={preventToolbarBlur}
    onclick={() => onTableAlign(alignment.value)}
  >
    <Icon name={alignment.icon} size={16} />
  </button>
{/each}

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<button
  type="button"
  class="icon-btn icon-btn-sm"
  aria-label={t('editor.tableDelete')}
  title={t('editor.tableDelete')}
  onmousedown={preventToolbarBlur}
  onclick={onDelete}
>
  <Icon name="trash" size={16} />
</button>
