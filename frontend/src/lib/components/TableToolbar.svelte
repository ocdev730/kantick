<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import type { IconName } from '../ui/icons';
  import { dismissable } from '../ui/dismissable';
  import { t } from '../i18n/index.svelte.ts';
  import type { MessageKey } from '../i18n/messages.ts';
  import type { ActiveTable } from 'text-rich-editor-ts/controller';

  type Align = 'left' | 'center' | 'right';
  type MenuName = 'row' | 'col' | 'merge' | 'width' | 'more';
  type MenuOp = {
    icon: IconName;
    labelKey: MessageKey;
    action: () => void;
    disabled?: boolean;
    danger?: boolean;
  };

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

  const rowInsertOps: MenuOp[] = $derived([
    { icon: 'row-above', labelKey: 'editor.tableAddRowBefore', action: onAddRowBefore },
    { icon: 'row-below', labelKey: 'editor.tableAddRowAfter', action: onAddRowAfter },
  ]);
  const rowDeleteOp: MenuOp = $derived({
    icon: 'row-delete',
    labelKey: 'editor.tableDeleteRow',
    action: onDeleteRow,
    danger: true,
  });
  const colInsertOps: MenuOp[] = $derived([
    { icon: 'col-left', labelKey: 'editor.tableAddColumnLeft', action: onAddColumnLeft },
    { icon: 'col-right', labelKey: 'editor.tableAddColumnRight', action: onAddColumnRight },
  ]);
  const colDeleteOp: MenuOp = $derived({
    icon: 'col-delete',
    labelKey: 'editor.tableDeleteColumn',
    action: onDeleteColumn,
    danger: true,
  });
  const mergeOps: MenuOp[] = $derived([
    {
      icon: 'merge-right',
      labelKey: 'editor.tableMergeRight',
      action: onMergeRight,
      disabled: !activeTable.canMergeRight,
    },
    {
      icon: 'merge-down',
      labelKey: 'editor.tableMergeDown',
      action: onMergeDown,
      disabled: !activeTable.canMergeDown,
    },
  ]);
  const splitOp: MenuOp = $derived({
    icon: 'split-cell',
    labelKey: 'editor.tableSplitCell',
    action: onSplitCell,
    disabled: !activeTable.canSplit,
  });

  let openMenu = $state<MenuName | null>(null);
  const menuTriggerBase = 'flex h-7 items-center gap-1 rounded px-1.5 text-[11px] font-medium';

  function toggleMenu(menu: MenuName) {
    openMenu = openMenu === menu ? null : menu;
  }

  function dismissMenu(menu: MenuName) {
    if (openMenu === menu) openMenu = null;
  }

  function run(action: () => void) {
    openMenu = null;
    action();
  }

  function preventToolbarBlur(event: MouseEvent) {
    event.preventDefault();
  }

  function triggerStyle(menu: MenuName) {
    return openMenu === menu
      ? 'background: var(--bg-hover); color: var(--text);'
      : 'color: var(--text-secondary);';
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

<div
  class="relative"
  use:dismissable={{ enabled: openMenu === 'row', onDismiss: () => dismissMenu('row') }}
>
  <button
    type="button"
    class={menuTriggerBase}
    style={triggerStyle('row')}
    aria-label={t('editor.tableRowMenu')}
    title={t('editor.tableRowMenu')}
    aria-haspopup="menu"
    aria-expanded={openMenu === 'row'}
    onmousedown={preventToolbarBlur}
    onclick={() => toggleMenu('row')}
  >
    <span>{t('editor.tableRowMenu')}</span>
    <Icon name="chevron-down" size={12} />
  </button>
  {#if openMenu === 'row'}
    <div
      class="menu-surface absolute top-full left-0 z-30 mt-1 min-w-[11rem]"
      role="menu"
      aria-label={t('editor.tableRowMenu')}
    >
      {#each rowInsertOps as op (op.labelKey)}
        <button
          type="button"
          class="menu-item"
          aria-label={t(op.labelKey)}
          title={t(op.labelKey)}
          onmousedown={preventToolbarBlur}
          onclick={() => run(op.action)}
        >
          <Icon name={op.icon} size={14} />
          <span>{t(op.labelKey)}</span>
        </button>
      {/each}
      <div class="my-1 h-px" style="background: var(--border)" aria-hidden="true"></div>
      <button
        type="button"
        class="menu-item danger"
        aria-label={t(rowDeleteOp.labelKey)}
        title={t(rowDeleteOp.labelKey)}
        onmousedown={preventToolbarBlur}
        onclick={() => run(rowDeleteOp.action)}
      >
        <Icon name={rowDeleteOp.icon} size={14} />
        <span>{t(rowDeleteOp.labelKey)}</span>
      </button>
    </div>
  {/if}
</div>

<div
  class="relative"
  use:dismissable={{ enabled: openMenu === 'col', onDismiss: () => dismissMenu('col') }}
>
  <button
    type="button"
    class={menuTriggerBase}
    style={triggerStyle('col')}
    aria-label={t('editor.tableColumnMenu')}
    title={t('editor.tableColumnMenu')}
    aria-haspopup="menu"
    aria-expanded={openMenu === 'col'}
    onmousedown={preventToolbarBlur}
    onclick={() => toggleMenu('col')}
  >
    <span>{t('editor.tableColumnMenu')}</span>
    <Icon name="chevron-down" size={12} />
  </button>
  {#if openMenu === 'col'}
    <div
      class="menu-surface absolute top-full left-0 z-30 mt-1 min-w-[12rem]"
      role="menu"
      aria-label={t('editor.tableColumnMenu')}
    >
      {#each colInsertOps as op (op.labelKey)}
        <button
          type="button"
          class="menu-item"
          aria-label={t(op.labelKey)}
          title={t(op.labelKey)}
          onmousedown={preventToolbarBlur}
          onclick={() => run(op.action)}
        >
          <Icon name={op.icon} size={14} />
          <span>{t(op.labelKey)}</span>
        </button>
      {/each}
      <div class="my-1 h-px" style="background: var(--border)" aria-hidden="true"></div>
      <button
        type="button"
        class="menu-item danger"
        aria-label={t(colDeleteOp.labelKey)}
        title={t(colDeleteOp.labelKey)}
        onmousedown={preventToolbarBlur}
        onclick={() => run(colDeleteOp.action)}
      >
        <Icon name={colDeleteOp.icon} size={14} />
        <span>{t(colDeleteOp.labelKey)}</span>
      </button>
    </div>
  {/if}
</div>

<div
  class="relative"
  use:dismissable={{ enabled: openMenu === 'merge', onDismiss: () => dismissMenu('merge') }}
>
  <button
    type="button"
    class={menuTriggerBase}
    style={triggerStyle('merge')}
    aria-label={t('editor.tableMergeMenu')}
    title={t('editor.tableMergeMenu')}
    aria-haspopup="menu"
    aria-expanded={openMenu === 'merge'}
    onmousedown={preventToolbarBlur}
    onclick={() => toggleMenu('merge')}
  >
    <span>{t('editor.tableMergeMenu')}</span>
    <Icon name="chevron-down" size={12} />
  </button>
  {#if openMenu === 'merge'}
    <div
      class="menu-surface absolute top-full left-0 z-30 mt-1 min-w-[12rem]"
      role="menu"
      aria-label={t('editor.tableMergeMenu')}
    >
      {#each mergeOps as op (op.labelKey)}
        <button
          type="button"
          class="menu-item disabled:pointer-events-none disabled:opacity-40"
          aria-label={t(op.labelKey)}
          title={t(op.labelKey)}
          disabled={op.disabled}
          onmousedown={preventToolbarBlur}
          onclick={() => run(op.action)}
        >
          <Icon name={op.icon} size={14} />
          <span>{t(op.labelKey)}</span>
        </button>
      {/each}
      <div class="my-1 h-px" style="background: var(--border)" aria-hidden="true"></div>
      <button
        type="button"
        class="menu-item disabled:pointer-events-none disabled:opacity-40"
        aria-label={t(splitOp.labelKey)}
        title={t(splitOp.labelKey)}
        disabled={splitOp.disabled}
        onmousedown={preventToolbarBlur}
        onclick={() => run(splitOp.action)}
      >
        <Icon name={splitOp.icon} size={14} />
        <span>{t(splitOp.labelKey)}</span>
      </button>
    </div>
  {/if}
</div>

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

<div
  class="relative"
  use:dismissable={{ enabled: openMenu === 'width', onDismiss: () => dismissMenu('width') }}
>
  <button
    type="button"
    class="flex h-7 min-w-[3.25rem] items-center justify-between gap-1 rounded px-1.5 text-[11px] font-medium tabular-nums"
    style={triggerStyle('width')}
    aria-label={t('editor.tableWidthMenu')}
    title={t('editor.tableWidthMenu')}
    aria-haspopup="menu"
    aria-expanded={openMenu === 'width'}
    onmousedown={preventToolbarBlur}
    onclick={() => toggleMenu('width')}
  >
    <span>{tableWidth}%</span>
    <Icon name="chevron-down" size={12} />
  </button>
  {#if openMenu === 'width'}
    <div
      class="menu-surface absolute top-full right-0 z-30 mt-1 min-w-[7rem]"
      role="menu"
      aria-label={t('editor.tableWidthMenu')}
    >
      {#each tableWidths as width (width)}
        <button
          type="button"
          class="menu-item justify-between"
          aria-label={t('editor.tableWidth', { width })}
          aria-pressed={tableWidth === width}
          title={t('editor.tableWidth', { width })}
          onmousedown={preventToolbarBlur}
          onclick={() => run(() => onTableWidth(width))}
        >
          <span>{width}%</span>
          {#if tableWidth === width}
            <Icon name="check" size={14} />
          {:else}
            <span class="h-3.5 w-3.5" aria-hidden="true"></span>
          {/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

<div
  class="relative"
  use:dismissable={{ enabled: openMenu === 'more', onDismiss: () => dismissMenu('more') }}
>
  <button
    type="button"
    class="icon-btn icon-btn-sm {openMenu === 'more' ? 'active' : ''}"
    style={triggerStyle('more')}
    aria-label={t('editor.tableMoreMenu')}
    title={t('editor.tableMoreMenu')}
    aria-haspopup="menu"
    aria-expanded={openMenu === 'more'}
    onmousedown={preventToolbarBlur}
    onclick={() => toggleMenu('more')}
  >
    <Icon name="more" size={16} />
  </button>
  {#if openMenu === 'more'}
    <div
      class="menu-surface absolute top-full right-0 z-30 mt-1 min-w-[13rem]"
      role="menu"
      aria-label={t('editor.tableMoreMenu')}
    >
      {#each tableAlignments as alignment (alignment.value)}
        <button
          type="button"
          class="menu-item justify-between"
          aria-label={t(alignment.labelKey)}
          title={t(alignment.labelKey)}
          aria-pressed={tableAlign === alignment.value}
          onmousedown={preventToolbarBlur}
          onclick={() => run(() => onTableAlign(alignment.value))}
        >
          <span class="flex items-center gap-2">
            <Icon name={alignment.icon} size={14} />
            <span>{t(alignment.labelKey)}</span>
          </span>
          {#if tableAlign === alignment.value}
            <Icon name="check" size={14} />
          {:else}
            <span class="h-3.5 w-3.5" aria-hidden="true"></span>
          {/if}
        </button>
      {/each}
      <div class="my-1 h-px" style="background: var(--border)" aria-hidden="true"></div>
      <button
        type="button"
        class="menu-item danger"
        aria-label={t('editor.tableDelete')}
        title={t('editor.tableDelete')}
        onmousedown={preventToolbarBlur}
        onclick={() => run(onDelete)}
      >
        <Icon name="trash" size={14} />
        <span>{t('editor.tableDelete')}</span>
      </button>
    </div>
  {/if}
</div>
