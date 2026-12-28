<script lang="ts">
  import { onMount } from 'svelte';
  import * as App from '../../bindings/task-todo/app';
  import * as models from '../../bindings/task-todo/internal/models';
  import {
    getFilters,
    setSortBy,
    getSortBy,
    toggleColumnHidden,
    isColumnHidden,
    ASSIGNEE_UNASSIGNED,
  } from '../lib/stores/filters.svelte.ts';
  import { getPageSize, setCurrentPage } from '../lib/stores/pagination.svelte.ts';
  import { getSettings, getSettingValue } from '../lib/stores/settings.svelte.ts';
  import { getTimerRevision } from '../lib/stores/timer.svelte.ts';
  import { getRefreshRevision } from '../lib/stores/refresh.svelte.ts';
  import { toastError, toastSuccess } from '../lib/stores/toasts.svelte.ts';
  import BoardColumn from '../lib/components/board/BoardColumn.svelte';
  import TaskModal from '../lib/components/TaskModal.svelte';
  import FilterBar from '../lib/components/FilterBar.svelte';
  import ConfirmDialog from '../lib/components/ConfirmDialog.svelte';
  import Icon from '../lib/ui/Icon.svelte';
  import Badge from '../lib/ui/Badge.svelte';
  import Skeleton from '../lib/ui/Skeleton.svelte';
  import { fetchBoardTasks } from '../lib/services/tasks';
  import { errorMessage } from '../lib/utils/errors';
  import { t } from '../lib/i18n/index.svelte.ts';
  import { fade } from 'svelte/transition';
  import { jsonEqual } from '../lib/utils/equal';

  // State
  let columns = $state<models.Column[]>([]);
  let categories = $state<models.Category[]>([]);
  let assignees = $state<string[]>([]);
  let tasksByColumn = $state<Record<number, models.BoardTask[]>>({});
  let totalsByColumn = $state<Record<number, number>>({});
  let columnPages = $state<Record<number, number>>({});
  let total = $derived(
    columns.reduce(
      (sum, col) => sum + (isColumnHidden(col.id) ? 0 : (totalsByColumn[col.id] ?? 0)),
      0,
    ),
  );
  let loading = $state(true);
  // Show the skeleton only when loading is slow; fast loads reveal content
  // directly with a simple fade instead of flashing a skeleton.
  let showSkeleton = $state(false);
  $effect(() => {
    if (!loading) {
      showSkeleton = false;
      return;
    }
    const timer = setTimeout(() => {
      showSkeleton = true;
    }, 160);
    return () => clearTimeout(timer);
  });
  let refreshing = $state(false);
  // Only show the refreshing spinner if the reload takes noticeable time, so
  // fast refreshes do not flash the indicator.
  let showRefreshing = $state(false);
  $effect(() => {
    if (!refreshing) {
      showRefreshing = false;
      return;
    }
    const timer = setTimeout(() => {
      showRefreshing = true;
    }, 180);
    return () => clearTimeout(timer);
  });
  let loadError = $state('');
  let filters = getFilters();
  let settings = getSettings();

  // Drag state
  let draggedTaskId = $state<number | null>(null);
  let dragOverColumnId = $state<number | null>(null);
  let dropTarget = $state<{ columnId: number; index: number } | null>(null);
  let loadRevision = 0;

  // A timer session confirmed from the global dialog bumps the revision;
  // reload the board so its totals/daily average stay in sync.
  let seenTimerRevision = getTimerRevision();
  $effect(() => {
    const revision = getTimerRevision();
    if (revision === seenTimerRevision) return;
    seenTimerRevision = revision;
    void loadBoardTasks();
  });

  // External refresh (`kantick refresh`): reload data in place so the board
  // keeps filters, scroll position and any open modal.
  let seenRefreshRevision = getRefreshRevision();
  $effect(() => {
    const revision = getRefreshRevision();
    if (revision === seenRefreshRevision) return;
    seenRefreshRevision = revision;
    void refreshInPlace();
  });

  async function refreshInPlace() {
    try {
      const [cols, cats, names] = await Promise.all([
        App.GetColumns(),
        App.GetCategories(),
        App.GetAssignees(),
      ]);
      if (!jsonEqual(columns, cols)) columns = cols;
      if (!jsonEqual(categories, cats)) categories = cats;
      if (!jsonEqual(assignees, names)) assignees = names ?? [];
      await loadBoardTasks();
    } catch (e) {
      console.error('Error refreshing board data:', e);
    }
  }

  // Modal state
  let selectedTask = $state<models.BoardTask | null>(null);
  let showTaskModal = $state(false);
  // Cards open the read-only document view; the pencil icon opens the edit modal.
  let editTaskModal = $state(false);
  let deleteTarget = $state<models.BoardTask | null>(null);
  let sortMenuColumnId = $state<number | null>(null);

  onMount(() => {
    loadAll();
  });

  async function loadAll() {
    loading = true;
    try {
      const [cols, cats, names] = await Promise.all([
        App.GetColumns(),
        App.GetCategories(),
        App.GetAssignees(),
      ]);
      if (!jsonEqual(columns, cols)) columns = cols;
      if (!jsonEqual(categories, cats)) categories = cats;
      if (!jsonEqual(assignees, names)) assignees = names ?? [];
      await loadBoardTasks();
    } catch (e) {
      console.error('Error loading board data:', e);
      loadError = errorMessage(e);
    } finally {
      loading = false;
    }
  }

  function columnFilter(columnId: number, page: number): models.TaskFilter {
    const filter = new models.TaskFilter();
    filter.date_from = filters.date_from;
    filter.date_to = filters.date_to;
    filter.search = filters.search;
    filter.category_ids = filters.category_ids;
    if (filters.assignee === ASSIGNEE_UNASSIGNED) {
      filter.unassigned = true;
    } else {
      filter.assignee = filters.assignee;
    }
    filter.columns = [columnId];
    filter.sort_by = getSortBy(columnId);
    filter.page = page;
    filter.page_size = getPageSize();
    return filter;
  }

  async function loadBoardTasks() {
    const revision = ++loadRevision;
    refreshing = true;
    try {
      loadError = '';
      const pageSize = getPageSize();
      // The board paginates each column independently so every task is
      // reachable and the counters match the real totals.
      const entries = await Promise.all(
        columns.map(async (col) => {
          let page = columnPages[col.id] ?? 1;
          let result = await fetchBoardTasks(columnFilter(col.id, page));
          const pages = Math.max(1, Math.ceil(result.total / pageSize));
          if (page > pages) {
            page = pages;
            result = await fetchBoardTasks(columnFilter(col.id, page));
          }
          return { columnId: col.id, page, result };
        }),
      );
      // Ignore stale responses when filters/pages change quickly.
      if (revision !== loadRevision) return;
      // Diff against the current state and only write changed slices so an
      // unchanged refresh produces no re-render (and no visible flicker).
      const activeIds = new Set(columns.map((col) => col.id));
      const nextTasks: Record<number, models.BoardTask[]> = { ...tasksByColumn };
      const nextTotals: Record<number, number> = { ...totalsByColumn };
      const nextPages: Record<number, number> = { ...columnPages };
      let changed = false;
      for (const key of Object.keys(nextTasks)) {
        const id = Number(key);
        if (!activeIds.has(id)) {
          delete nextTasks[id];
          delete nextTotals[id];
          delete nextPages[id];
          changed = true;
        }
      }
      for (const entry of entries) {
        if (!jsonEqual(tasksByColumn[entry.columnId] ?? [], entry.result.tasks)) {
          nextTasks[entry.columnId] = entry.result.tasks;
          changed = true;
        }
        if ((totalsByColumn[entry.columnId] ?? 0) !== entry.result.total) {
          nextTotals[entry.columnId] = entry.result.total;
          changed = true;
        }
        if ((columnPages[entry.columnId] ?? 1) !== entry.page) {
          nextPages[entry.columnId] = entry.page;
          changed = true;
        }
      }
      if (changed) {
        tasksByColumn = nextTasks;
        totalsByColumn = nextTotals;
        columnPages = nextPages;
      }
    } catch (e) {
      if (revision !== loadRevision) return;
      console.error('Error loading board tasks:', e);
      loadError = errorMessage(e);
      tasksByColumn = {};
      totalsByColumn = {};
    } finally {
      if (revision === loadRevision) refreshing = false;
    }
  }

  async function handleFilterChange() {
    setCurrentPage('tablero', 1);
    columnPages = {};
    // Keep the current cards visible while the new results arrive; the spinner
    // in the header replaces the old full-board skeleton flash.
    await loadBoardTasks();
  }

  function getDurationFormat(): string {
    return getSettingValue(settings, 'duration_format', '1h 30min');
  }

  function getHoursPerDay(): number {
    return parseFloat(getSettingValue(settings, 'hours_per_day', '8'));
  }

  // ---- DnD Handlers ----

  function findTaskLocation(
    taskId: number,
  ): { columnId: number; index: number; task: models.BoardTask } | null {
    for (const [columnKey, list] of Object.entries(tasksByColumn)) {
      const index = list.findIndex((task) => task.id === taskId);
      if (index >= 0) return { columnId: Number(columnKey), index, task: list[index] };
    }
    return null;
  }

  function handleDragStart(e: DragEvent, taskId: number) {
    if (!e.dataTransfer) return;
    draggedTaskId = taskId;
    dropTarget = null;
    e.dataTransfer.effectAllowed = 'move';
    e.dataTransfer.setData('text/plain', String(taskId));
  }

  function handleColumnDragOver(e: DragEvent, columnId: number) {
    e.preventDefault();
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
    dragOverColumnId = columnId;
    // Fired when hovering the column background (not a card): append at end.
    dropTarget = { columnId, index: getColumnTasks(columnId).length };
  }

  function handleCardDragOver(e: DragEvent, columnId: number, index: number) {
    e.preventDefault();
    e.stopPropagation();
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
    dragOverColumnId = columnId;
    const rect = (e.currentTarget as HTMLElement).getBoundingClientRect();
    const after = e.clientY > rect.top + rect.height / 2;
    dropTarget = { columnId, index: after ? index + 1 : index };
  }

  function handleColumnDragLeave(e: DragEvent, columnId: number) {
    // Ignore dragleave events caused by moving over a child card.
    const current = e.currentTarget as HTMLElement | null;
    const related = e.relatedTarget as Node | null;
    if (current && related && current.contains(related)) return;
    if (dragOverColumnId === columnId) {
      dragOverColumnId = null;
      if (dropTarget?.columnId === columnId) dropTarget = null;
    }
  }

  async function moveTaskTo(targetColumnId: number, pageIndex: number) {
    const taskId = draggedTaskId;
    if (taskId == null) return;
    const source = findTaskLocation(taskId);
    // Only the visible page is loaded, so visible indexes are not global
    // positions under filters/pagination. The active positions are contiguous
    // (0..n-1) and the backend inserts among the other siblings, so anchor on
    // the position of the visible neighbour instead of the page offset.
    const visibleOthers = getColumnTasks(targetColumnId).filter((task) => task.id !== taskId);
    let adjusted = Math.max(0, pageIndex);
    if (source && source.columnId === targetColumnId && source.index < pageIndex) {
      adjusted = Math.max(0, pageIndex - 1);
    }
    adjusted = Math.min(adjusted, visibleOthers.length);

    if (visibleOthers.length === 0 && source && source.columnId === targetColumnId) {
      // The dragged task is the only visible one here: nothing to reorder.
      draggedTaskId = null;
      dragOverColumnId = null;
      dropTarget = null;
      return;
    }

    let position: number;
    if (visibleOthers.length === 0) {
      position = 0;
    } else if (adjusted < visibleOthers.length) {
      const anchor = visibleOthers[adjusted];
      position =
        anchor.position -
        (source && source.columnId === targetColumnId && source.task.position < anchor.position
          ? 1
          : 0);
    } else {
      const last = visibleOthers[visibleOthers.length - 1];
      position =
        last.position +
        1 -
        (source && source.columnId === targetColumnId && source.task.position < last.position
          ? 1
          : 0);
    }

    draggedTaskId = null;
    dragOverColumnId = null;
    dropTarget = null;

    try {
      await App.MoveTask(taskId, targetColumnId, position);
      await loadBoardTasks();
    } catch (err) {
      console.error('Error moving task:', err);
      toastError(t('toast.moveTaskError', { message: errorMessage(err) }));
    }
  }

  function handleColumnDrop(e: DragEvent, targetColumnId: number) {
    e.preventDefault();
    e.stopPropagation();
    const target =
      dropTarget?.columnId === targetColumnId
        ? dropTarget
        : { columnId: targetColumnId, index: getColumnTasks(targetColumnId).length };
    void moveTaskTo(targetColumnId, target.index);
  }

  function handleCardDrop(e: DragEvent, columnId: number, index: number) {
    e.preventDefault();
    e.stopPropagation();
    const target = dropTarget?.columnId === columnId ? dropTarget : { columnId, index };
    void moveTaskTo(columnId, target.index);
  }

  function handleDragEnd() {
    draggedTaskId = null;
    dragOverColumnId = null;
    dropTarget = null;
  }

  // ---- Sort per column ----

  async function handleSortChange(columnId: number, sort: string) {
    setSortBy(columnId, sort);
    columnPages = { ...columnPages, [columnId]: 1 };
    try {
      await loadBoardTasks();
    } catch (e) {
      console.error('Error sorting tasks:', e);
      toastError(t('toast.sortError', { message: errorMessage(e) }));
    }
  }

  async function changeColumnPage(columnId: number, page: number) {
    columnPages = { ...columnPages, [columnId]: Math.max(1, page) };
    await loadBoardTasks();
  }

  // ---- Task CRUD ----

  function openTask(task: models.BoardTask) {
    editTaskModal = false;
    selectedTask = task;
    showTaskModal = true;
  }

  function openTaskEdit(task: models.BoardTask) {
    editTaskModal = true;
    selectedTask = task;
    showTaskModal = true;
  }

  async function handleSaveTask(data: models.Task) {
    try {
      if (selectedTask) {
        await App.UpdateTask(selectedTask.id, data);
        selectedTask = new models.BoardTask({
          ...selectedTask,
          title: data.title,
          description: data.description,
          column_id: data.column_id,
          category_id: data.category_id,
          start_date: data.start_date,
          end_date: data.end_date,
          in_backlog: data.in_backlog,
          archived: data.archived,
          position: data.position ?? selectedTask.position,
        });
        toastSuccess(t('toast.taskUpdated'));
      } else {
        await App.CreateTask(data);
        toastSuccess(t('toast.taskCreated'));
      }
      await loadBoardTasks();
    } catch (e) {
      toastError(t('toast.saveTaskError', { message: errorMessage(e) }));
      throw e;
    }
  }

  function confirmDelete(task: models.BoardTask) {
    deleteTarget = task;
  }

  async function handleDelete() {
    if (!deleteTarget) return;
    try {
      await App.DeleteTask(deleteTarget.id);
      deleteTarget = null;
      await loadBoardTasks();
      toastSuccess(t('toast.taskDeleted'));
    } catch (e) {
      console.error('Error deleting task:', e);
      toastError(t('toast.deleteTaskError', { message: errorMessage(e) }));
      deleteTarget = null;
    }
  }

  async function handleMoveToBacklog(task: models.BoardTask) {
    try {
      await App.MoveTask(task.id, null, 0);
      await loadBoardTasks();
      toastSuccess(t('toast.taskMoved'));
    } catch (e) {
      console.error('Error moving task to backlog:', e);
      toastError(t('toast.moveTaskError', { message: errorMessage(e) }));
    }
  }

  async function handleArchive(task: models.BoardTask) {
    try {
      await App.ArchiveTask(task.id);
      await loadBoardTasks();
      toastSuccess(t('toast.taskArchived'));
    } catch (e) {
      console.error('Error archiving task:', e);
      toastError(t('toast.archiveTaskError', { message: errorMessage(e) }));
    }
  }

  async function handleDuplicate(task: models.BoardTask) {
    try {
      await App.DuplicateTask(task.id);
      await loadBoardTasks();
      toastSuccess(t('toast.taskDuplicated'));
    } catch (e) {
      console.error('Error duplicating task:', e);
      toastError(t('toast.duplicateTaskError', { message: errorMessage(e) }));
    }
  }

  // ---- Helpers ----

  function getColumnTasks(columnId: number): models.BoardTask[] {
    return tasksByColumn[columnId] ?? [];
  }

  function columnPage(columnId: number): number {
    return columnPages[columnId] ?? 1;
  }

  function toggleColHidden(columnId: number) {
    toggleColumnHidden(columnId);
  }
</script>

<div class="page flex h-full min-h-0 flex-col overflow-hidden">
  <div class="page-header flex-shrink-0 items-center">
    <div>
      <h1 class="page-title">
        <Icon name="board" size={22} />
        {t('board.title')}
        <Badge>{total}</Badge>
      </h1>
      <p class="page-subtitle">{t('board.subtitle')}</p>
    </div>
    {#if showRefreshing && !loading}
      <span
        class="inline-flex items-center gap-1.5 text-xs"
        style="color: var(--text-muted)"
        role="status"
        transition:fade={{ duration: 120 }}
      >
        <span
          class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
        ></span>
        {t('common.loading')}
      </span>
    {/if}
  </div>

  <!-- Filters -->
  <div class="mb-4 flex-shrink-0">
    <FilterBar {categories} {assignees} onFilterChange={handleFilterChange} />
  </div>

  <!-- Board -->
  {#if loading}
    {#if showSkeleton}
      <div class="view-reveal flex min-h-0 flex-1 gap-4 overflow-hidden">
        {#each [1, 2, 3] as i (i)}
          <div class="card flex h-full min-w-[18rem] max-w-[28rem] flex-1 flex-col p-3">
            <div class="mb-3 flex items-center gap-2">
              <Skeleton width="0.75rem" height="0.75rem" />
              <Skeleton width="55%" height="0.9rem" />
            </div>
            <Skeleton width="100%" height="1.8rem" />
            <div class="mt-3 space-y-2">
              <Skeleton height="5rem" />
              <Skeleton height="5rem" />
            </div>
          </div>
        {/each}
      </div>
    {/if}
  {:else if loadError}
    <div class="card flex flex-1 flex-col items-center justify-center p-8 text-center">
      <div
        class="mb-3 flex h-12 w-12 items-center justify-center rounded-full"
        style="background: var(--danger-soft); color: var(--danger)"
      >
        <Icon name="alert" size={22} />
      </div>
      <p class="text-base font-medium">{t('board.loadError')}</p>
      <p class="mt-1 text-sm" style="color: var(--text-muted)">{loadError}</p>
      <button class="btn btn-primary mt-4" onclick={loadAll}>{t('common.retry')}</button>
    </div>
  {:else}
    <div class="view-reveal min-h-0 min-w-0 flex-1" aria-busy={refreshing}>
      <div
        class="scroll-area-x grid h-full min-h-0 gap-4 pb-2"
        style="grid-auto-flow: column; grid-auto-columns: minmax(16rem, 28rem); justify-content: safe center"
      >
        {#if columns.length === 0}
          <div class="flex h-full w-full items-center justify-center px-6">
            <p class="max-w-sm text-center text-sm" style="color: var(--text-muted)">
              {t('board.noColumns')}
            </p>
          </div>
        {:else if columns.every((col) => isColumnHidden(col.id))}
          <div class="flex h-full w-full items-center justify-center px-6">
            <p class="max-w-sm text-center text-sm" style="color: var(--text-muted)">
              {t('board.allHidden')}
            </p>
          </div>
        {:else}
          {#each columns as col (col.id)}
            <BoardColumn
              {col}
              tasks={getColumnTasks(col.id)}
              total={totalsByColumn[col.id] ?? 0}
              page={columnPage(col.id)}
              pageSize={getPageSize()}
              hidden={isColumnHidden(col.id)}
              dragOver={dragOverColumnId === col.id}
              {draggedTaskId}
              {dropTarget}
              sortMenuOpen={sortMenuColumnId === col.id}
              sortValue={getSortBy(col.id) || col.sort_default || ''}
              durationFormat={getDurationFormat()}
              hoursPerDay={getHoursPerDay()}
              onToggleSortMenu={() =>
                (sortMenuColumnId = sortMenuColumnId === col.id ? null : col.id)}
              onCloseSortMenu={() => (sortMenuColumnId = null)}
              onSortChange={(sort) => {
                sortMenuColumnId = null;
                void handleSortChange(col.id, sort);
              }}
              onHide={() => toggleColHidden(col.id)}
              onChangePage={(page) => void changeColumnPage(col.id, page)}
              onColumnDragOver={(e) => handleColumnDragOver(e, col.id)}
              onColumnDragLeave={(e) => handleColumnDragLeave(e, col.id)}
              onColumnDrop={(e) => handleColumnDrop(e, col.id)}
              onDragStart={(e, taskId) => handleDragStart(e, taskId)}
              onDragEnd={handleDragEnd}
              onCardDragOver={(e, index) => handleCardDragOver(e, col.id, index)}
              onCardDrop={(e, index) => handleCardDrop(e, col.id, index)}
              onOpenTask={openTask}
              onEditTask={openTaskEdit}
              onArchiveTask={(task) => void handleArchive(task)}
              onMoveToBacklogTask={(task) => void handleMoveToBacklog(task)}
              onDuplicateTask={(task) => void handleDuplicate(task)}
              onDeleteTask={confirmDelete}
              onTimeChanged={() => void loadBoardTasks()}
            />
          {/each}
        {/if}
      </div>
    </div>

    <!-- Hidden columns indicator -->
    {#if filters.hidden_columns.length > 0}
      <div
        class="mt-3 flex flex-shrink-0 flex-wrap items-center gap-2 rounded-lg border p-2"
        style="border-color: var(--border); background: var(--bg-subtle)"
      >
        <span class="text-xs" style="color: var(--text-muted)">{t('board.hiddenColumns')}</span>
        {#each columns as col (col.id)}
          {#if isColumnHidden(col.id)}
            <button class="badge" onclick={() => toggleColHidden(col.id)}>
              <span class="inline-block h-2 w-2 rounded-full" style="background-color: {col.color}"
              ></span>
              {col.name}
            </button>
          {/if}
        {/each}
      </div>
    {/if}
  {/if}
</div>

<!-- Task modal -->
<TaskModal
  open={showTaskModal}
  task={selectedTask}
  {columns}
  {categories}
  durationFormat={getDurationFormat()}
  hoursPerDay={getHoursPerDay()}
  initialFullscreen={!editTaskModal}
  initialReadOnly={!editTaskModal}
  onSave={handleSaveTask}
  onClose={() => (showTaskModal = false)}
  onTimeChanged={() => void loadBoardTasks()}
  onTaskRefreshed={(fresh) => {
    if (selectedTask && selectedTask.id === fresh.id) {
      selectedTask = new models.BoardTask({ ...selectedTask, ...fresh });
    }
  }}
/>

<!-- Delete confirmation -->
<ConfirmDialog
  open={deleteTarget !== null}
  title={t('confirm.deleteTaskTitle')}
  message={deleteTarget ? t('confirm.deleteTask', { title: deleteTarget.title }) : ''}
  confirmText={t('confirm.yes')}
  danger={true}
  onConfirm={handleDelete}
  onCancel={() => (deleteTarget = null)}
/>
