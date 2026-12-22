<script lang="ts">
  import * as models from '../../../../bindings/task-todo/internal/models';
  import TaskCard from '../TaskCard.svelte';
  import Icon from '../../ui/Icon.svelte';
  import IconButton from '../../ui/IconButton.svelte';
  import Badge from '../../ui/Badge.svelte';
  import { dismissable } from '../../ui/dismissable';
  import { t } from '../../i18n/index.svelte.ts';
  import type { MessageKey } from '../../i18n/messages.ts';

  let {
    col,
    tasks,
    total,
    page,
    pageSize,
    hidden,
    dragOver,
    draggedTaskId,
    dropTarget,
    sortMenuOpen,
    sortValue,
    durationFormat,
    hoursPerDay,
    onToggleSortMenu,
    onCloseSortMenu,
    onSortChange,
    onHide,
    onChangePage,
    onColumnDragOver,
    onColumnDragLeave,
    onColumnDrop,
    onDragStart,
    onDragEnd,
    onCardDragOver,
    onCardDrop,
    onOpenTask,
    onEditTask,
    onArchiveTask,
    onMoveToBacklogTask,
    onDuplicateTask,
    onDeleteTask,
    onTimeChanged,
  }: {
    col: models.Column;
    tasks: models.BoardTask[];
    total: number;
    page: number;
    pageSize: number;
    hidden: boolean;
    dragOver: boolean;
    draggedTaskId: number | null;
    dropTarget: { columnId: number; index: number } | null;
    sortMenuOpen: boolean;
    sortValue: string;
    durationFormat: string;
    hoursPerDay: number;
    onToggleSortMenu: () => void;
    onCloseSortMenu: () => void;
    onSortChange: (sort: string) => void;
    onHide: () => void;
    onChangePage: (page: number) => void;
    onColumnDragOver: (e: DragEvent) => void;
    onColumnDragLeave: (e: DragEvent) => void;
    onColumnDrop: (e: DragEvent) => void;
    onDragStart: (e: DragEvent, taskId: number) => void;
    onDragEnd: () => void;
    onCardDragOver: (e: DragEvent, index: number) => void;
    onCardDrop: (e: DragEvent, index: number) => void;
    onOpenTask: (task: models.BoardTask) => void;
    onEditTask: (task: models.BoardTask) => void;
    onArchiveTask: (task: models.BoardTask) => void;
    onMoveToBacklogTask: (task: models.BoardTask) => void;
    onDuplicateTask: (task: models.BoardTask) => void;
    onDeleteTask: (task: models.BoardTask) => void;
    onTimeChanged?: () => void;
  } = $props();

  const SORT_OPTIONS: { value: string; key: MessageKey }[] = [
    { value: '', key: 'common.sortManual' },
    { value: 'recent', key: 'common.sortRecent' },
    { value: 'oldest', key: 'common.sortOldest' },
    { value: 'most_hours', key: 'common.sortMostHours' },
    { value: 'least_hours', key: 'common.sortLeastHours' },
  ];

  const totalPages = $derived(Math.max(1, Math.ceil(total / pageSize)));
  const rangeLabel = $derived(
    t('board.range', {
      from: total === 0 ? 0 : (page - 1) * pageSize + 1,
      to: Math.min(page * pageSize, total),
      total,
    }),
  );
  const dropIndex = $derived(dropTarget?.columnId === col.id ? dropTarget.index : null);
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  class="flex h-full min-h-0 min-w-[16rem] max-w-[28rem] flex-1 flex-col rounded-xl border transition-colors {hidden
    ? 'hidden'
    : ''}"
  style={dragOver
    ? 'border-color: var(--accent); background: var(--accent-soft)'
    : 'border-color: var(--border); background: var(--bg-subtle)'}
  ondragover={onColumnDragOver}
  ondragleave={onColumnDragLeave}
  ondrop={onColumnDrop}
>
  <!-- Column header -->
  <div
    class="flex items-center justify-between gap-2 border-b p-2.5"
    style="border-color: var(--border)"
  >
    <div class="flex min-w-0 items-center gap-2">
      <span
        class="inline-block h-2.5 w-2.5 flex-shrink-0 rounded-full"
        style="background-color: {col.color || '#9ca3af'}"
      ></span>
      <h2 class="truncate text-sm font-semibold" style="color: var(--text)">
        {col.name}
      </h2>
      <Badge>{total}</Badge>
    </div>
    <div
      class="relative flex flex-shrink-0 items-center gap-0.5"
      use:dismissable={{
        enabled: sortMenuOpen,
        onDismiss: onCloseSortMenu,
      }}
    >
      <IconButton
        icon="sort"
        label={t('board.sortColumn', { column: col.name })}
        title={t('board.sortColumn', { column: col.name })}
        active={sortMenuOpen}
        small
        onclick={onToggleSortMenu}
      />
      <IconButton
        icon="eye-off"
        label={t('board.hideColumn')}
        title={t('board.hideColumn')}
        small
        onclick={onHide}
      />

      {#if sortMenuOpen}
        <div class="menu-surface absolute top-full right-0 z-20 mt-1 w-48" role="menu">
          {#each SORT_OPTIONS as opt (opt.value)}
            {@const active = sortValue === opt.value}
            <button
              class="menu-item"
              role="menuitemradio"
              aria-checked={active}
              style={active ? 'color: var(--accent)' : ''}
              onclick={() => onSortChange(opt.value)}
            >
              {#if active}
                <Icon name="check" size={14} />
              {:else}
                <span class="inline-block w-3.5 flex-shrink-0"></span>
              {/if}
              {t(opt.key)}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  </div>

  <!-- Task list (DnD zone) -->
  <div class="scroll-area min-h-0 flex-1 space-y-2 p-2">
    {#each tasks as task, index (task.id)}
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div
        draggable="true"
        ondragstart={(e) => onDragStart(e, task.id)}
        ondragend={onDragEnd}
        ondragover={(e) => onCardDragOver(e, index)}
        ondrop={(e) => onCardDrop(e, index)}
        class={draggedTaskId === task.id ? 'opacity-50' : ''}
        style={dropIndex === index ? 'box-shadow: 0 -2px 0 0 var(--accent)' : ''}
      >
        <TaskCard
          {task}
          {durationFormat}
          {hoursPerDay}
          onClick={() => onOpenTask(task)}
          onEdit={() => onEditTask(task)}
          onArchive={() => onArchiveTask(task)}
          onMoveToBacklog={() => onMoveToBacklogTask(task)}
          onDuplicate={() => onDuplicateTask(task)}
          onDelete={() => onDeleteTask(task)}
          {onTimeChanged}
        />
      </div>
    {:else}
      <div
        class="flex items-center justify-center rounded-lg border border-dashed px-3 py-8"
        style="border-color: var(--border-strong)"
      >
        <p class="text-center text-xs" style="color: var(--text-muted)">
          {t('board.emptyColumn')}
        </p>
      </div>
    {/each}
    {#if dropIndex === tasks.length && tasks.length > 0}
      <div class="h-0.5 rounded-full" style="background: var(--accent)"></div>
    {/if}
  </div>

  {#if total > pageSize}
    <div
      class="flex flex-shrink-0 items-center justify-between gap-2 border-t p-2"
      style="border-color: var(--border)"
    >
      <span class="text-[11px] tabular-nums" style="color: var(--text-muted)">
        {rangeLabel}
      </span>
      <div class="flex items-center gap-1">
        <IconButton
          icon="chevron-left"
          label={t('board.prevPage', { column: col.name })}
          small
          disabled={page <= 1}
          onclick={() => onChangePage(page - 1)}
        />
        <span class="text-[11px] tabular-nums" style="color: var(--text-muted)">
          {page}/{totalPages}
        </span>
        <IconButton
          icon="chevron-right"
          label={t('board.nextPage', { column: col.name })}
          small
          disabled={page >= totalPages}
          onclick={() => onChangePage(page + 1)}
        />
      </div>
    </div>
  {/if}
</div>
