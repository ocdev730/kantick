<script lang="ts">
  import { onMount } from 'svelte';
  import * as App from '../../bindings/task-todo/app';
  import * as models from '../../bindings/task-todo/internal/models';
  import { getSettings, getSettingValue } from '../lib/stores/settings.svelte.ts';
  import {
    getFilters,
    getSortBy,
    setSortBy,
    ASSIGNEE_UNASSIGNED,
  } from '../lib/stores/filters.svelte.ts';
  import {
    getPageSize,
    getCurrentPage,
    setCurrentPage,
    totalPages,
    pageLabel,
    canGoPrev,
    canGoNext,
  } from '../lib/stores/pagination.svelte.ts';
  import { toastError, toastSuccess } from '../lib/stores/toasts.svelte.ts';
  import { getTimerRevision } from '../lib/stores/timer.svelte.ts';
  import { getRefreshRevision } from '../lib/stores/refresh.svelte.ts';
  import TaskCard from '../lib/components/TaskCard.svelte';
  import TaskModal from '../lib/components/TaskModal.svelte';
  import FilterBar from '../lib/components/FilterBar.svelte';
  import ConfirmDialog from '../lib/components/ConfirmDialog.svelte';
  import Icon from '../lib/ui/Icon.svelte';
  import Button from '../lib/ui/Button.svelte';
  import Badge from '../lib/ui/Badge.svelte';
  import EmptyState from '../lib/ui/EmptyState.svelte';
  import Skeleton from '../lib/ui/Skeleton.svelte';
  import { fetchArchivedTasks, fetchBacklogTasks } from '../lib/services/tasks';
  import { errorMessage } from '../lib/utils/errors';
  import { t } from '../lib/i18n/index.svelte.ts';
  import { fade } from 'svelte/transition';
  import { jsonEqual } from '../lib/utils/equal';

  // Backlog sorting shares the filter store with the board; key 0 is reserved
  // for the backlog (columns use their own ids).
  const BACKLOG_SORT_KEY = 0;
  const SORT_OPTIONS = [
    { value: '', key: 'common.sortManual' as const },
    { value: 'recent', key: 'common.sortRecent' as const },
    { value: 'oldest', key: 'common.sortOldest' as const },
    { value: 'most_hours', key: 'common.sortMostHours' as const },
    { value: 'least_hours', key: 'common.sortLeastHours' as const },
  ];

  let tasks = $state<models.BoardTask[]>([]);
  let total = $state(0);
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
  // Delay the spinner so fast refreshes do not flash the indicator.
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
  let columns = $state<models.Column[]>([]);
  let categories = $state<models.Category[]>([]);
  let assignees = $state<string[]>([]);

  // Modal state
  let selectedTask = $state<models.BoardTask | null>(null);
  let showTaskModal = $state(false);
  // Cards open the read-only document view; the pencil icon opens the edit modal.
  let editTaskModal = $state(false);
  let showNewTaskModal = $state(false);
  let deleteTarget = $state<models.BoardTask | null>(null);
  let showArchived = $state(false);
  let loadRevision = 0;

  // A timer session confirmed from the global dialog bumps the revision;
  // reload the list so totals stay in sync.
  let seenTimerRevision = getTimerRevision();
  $effect(() => {
    const revision = getTimerRevision();
    if (revision === seenTimerRevision) return;
    seenTimerRevision = revision;
    void loadTasks();
  });

  // External refresh (`kantick refresh`): reload data in place so the view
  // keeps the active/archived toggle, filters, page and scroll position.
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
      await loadTasks();
    } catch (e) {
      console.error('Error refreshing backlog data:', e);
    }
  }

  let filters = getFilters();
  let settings = getSettings();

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
      await loadTasks();
    } catch (e) {
      console.error('Error loading data:', e);
      loadError = errorMessage(e);
    } finally {
      loading = false;
    }
  }

  async function loadTasks() {
    const revision = ++loadRevision;
    refreshing = true;
    try {
      loadError = '';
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
      filter.page = getCurrentPage('backlog');
      filter.page_size = getPageSize();
      filter.sort_by = getSortBy(BACKLOG_SORT_KEY);

      const result = showArchived
        ? await fetchArchivedTasks(filter)
        : await fetchBacklogTasks(filter);
      // Ignore stale responses when filters/pages change quickly.
      if (revision !== loadRevision) return;
      // Skip no-op writes to avoid re-rendering an unchanged list.
      if (!jsonEqual(tasks, result.tasks)) tasks = result.tasks;
      if (total !== result.total) total = result.total;
      // Deleting the last task of a page leaves it empty: clamp to the last
      // real page and reload once. The revision guard drops stale responses
      // and the clamped page stops the recursion.
      const pages = totalPages(result.total);
      const page = getCurrentPage('backlog');
      if (result.total === 0) {
        if (page !== 1) setCurrentPage('backlog', 1);
      } else if (page > pages) {
        setCurrentPage('backlog', pages);
        void loadTasks();
      }
    } catch (e) {
      if (revision !== loadRevision) return;
      console.error('Error loading backlog tasks:', e);
      loadError = errorMessage(e);
      tasks = [];
      total = 0;
    } finally {
      if (revision === loadRevision) refreshing = false;
    }
  }

  async function handleToggleArchived() {
    showArchived = !showArchived;
    setCurrentPage('backlog', 1);
    await loadTasks();
  }

  async function handleRestore(task: models.BoardTask) {
    try {
      await App.UnarchiveTask(task.id);
      await loadTasks();
      toastSuccess(t('toast.taskRestored'));
    } catch (e) {
      console.error('Error restoring task:', e);
      toastError(t('toast.restoreTaskError', { message: errorMessage(e) }));
    }
  }

  async function handleFilterChange() {
    setCurrentPage('backlog', 1);
    // Keep the current list mounted while the new results arrive.
    await loadTasks();
  }

  async function handlePageChange(page: number) {
    setCurrentPage('backlog', page);
    await loadTasks();
  }

  async function handleSortChange(sort: string) {
    setSortBy(BACKLOG_SORT_KEY, sort);
    setCurrentPage('backlog', 1);
    await loadTasks();
  }

  function getDurationFormat(): string {
    return getSettingValue(settings, 'duration_format', '1h 30min');
  }

  function getHoursPerDay(): number {
    return parseFloat(getSettingValue(settings, 'hours_per_day', '8'));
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

  function openNewTask() {
    selectedTask = null;
    showNewTaskModal = true;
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
      await loadTasks();
    } catch (e) {
      toastError(t('toast.saveTaskError', { message: errorMessage(e) }));
      throw e;
    }
  }

  async function handleMoveToBoard(taskId: number, columnId: number) {
    try {
      await App.MoveTask(taskId, columnId, 0);
      await loadTasks();
    } catch (e) {
      console.error('Error moving task:', e);
      toastError(t('toast.moveTaskError', { message: errorMessage(e) }));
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
      await loadTasks();
      toastSuccess(t('toast.taskDeleted'));
    } catch (e) {
      console.error('Error deleting task:', e);
      toastError(t('toast.deleteTaskError', { message: errorMessage(e) }));
      deleteTarget = null;
    }
  }

  async function handleArchive(task: models.BoardTask) {
    try {
      await App.ArchiveTask(task.id);
      await loadTasks();
      toastSuccess(t('toast.taskArchived'));
    } catch (e) {
      console.error('Error archiving task:', e);
      toastError(t('toast.archiveTaskError', { message: errorMessage(e) }));
    }
  }

  async function handleDuplicate(task: models.BoardTask) {
    try {
      await App.DuplicateTask(task.id);
      await loadTasks();
      toastSuccess(t('toast.taskDuplicated'));
    } catch (e) {
      console.error('Error duplicating task:', e);
      toastError(t('toast.duplicateTaskError', { message: errorMessage(e) }));
    }
  }
</script>

<div class="scroll-area page h-full" aria-busy={refreshing}>
  <div class="page-header">
    <div>
      <h1 class="page-title">
        <Icon name={showArchived ? 'archive' : 'list'} size={22} />
        {showArchived ? t('backlog.archivedTitle') : t('backlog.title')}
        <Badge>{total}</Badge>
        {#if showRefreshing && !loading}
          <span
            class="ml-1 inline-flex"
            role="status"
            aria-label={t('common.loading')}
            transition:fade={{ duration: 120 }}
          >
            <span
              class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
              style="color: var(--text-muted)"
            ></span>
          </span>
        {/if}
      </h1>
      <p class="page-subtitle">
        {showArchived ? t('backlog.archivedSubtitle') : t('backlog.subtitle')}
      </p>
    </div>
    <div class="flex items-center gap-2">
      <select
        aria-label={t('common.sort')}
        class="select w-auto"
        value={getSortBy(BACKLOG_SORT_KEY)}
        onchange={(e) => void handleSortChange((e.target as HTMLSelectElement).value)}
      >
        {#each SORT_OPTIONS as option (option.value)}
          <option value={option.value}>{t(option.key)}</option>
        {/each}
      </select>
      <Button
        variant="secondary"
        icon={showArchived ? 'inbox' : 'archive'}
        onclick={handleToggleArchived}
      >
        {showArchived ? t('backlog.backToActive') : t('backlog.viewArchived')}
      </Button>
    </div>
  </div>

  <!-- Filters -->
  <div class="mb-5">
    <FilterBar {categories} {assignees} onFilterChange={handleFilterChange} />
  </div>

  <!-- Task list -->
  {#if loading}
    {#if showSkeleton}
      <div class="view-reveal grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {#each [1, 2, 3, 4, 5, 6] as i (i)}
          <div class="card space-y-3 p-4">
            <Skeleton width="65%" height="1rem" />
            <Skeleton width="40%" height="0.75rem" />
            <div class="flex gap-2 pt-1">
              <Skeleton width="4.5rem" height="1.35rem" />
              <Skeleton width="4.5rem" height="1.35rem" />
            </div>
          </div>
        {/each}
      </div>
    {/if}
  {:else if loadError}
    <EmptyState icon="alert" title={t('backlog.loadError')} description={loadError}>
      {#snippet action()}
        <Button variant="primary" icon="refresh" onclick={loadAll}>{t('common.retry')}</Button>
      {/snippet}
    </EmptyState>
  {:else if tasks.length === 0}
    {#if filters.search || filters.category_ids.length > 0 || filters.date_from || filters.assignee}
      <EmptyState
        icon="search"
        title={t('backlog.emptyFiltered')}
        description={t('backlog.emptyFilteredHint')}
      />
    {:else if showArchived}
      <EmptyState
        icon="archive"
        title={t('backlog.emptyArchived')}
        description={t('backlog.emptyArchivedHint')}
      />
    {:else}
      <EmptyState icon="inbox" title={t('backlog.empty')} description={t('backlog.emptyHint')}>
        {#snippet action()}
          <Button variant="primary" icon="plus" onclick={openNewTask}>{t('app.newTask')}</Button>
        {/snippet}
      </EmptyState>
    {/if}
  {:else}
    <div class="view-reveal grid grid-cols-1 items-start gap-4 sm:grid-cols-2 lg:grid-cols-3">
      {#each tasks as task (task.id)}
        <TaskCard
          {task}
          durationFormat={getDurationFormat()}
          hoursPerDay={getHoursPerDay()}
          onClick={() => openTask(task)}
          onEdit={() => openTaskEdit(task)}
          {columns}
          onMoveToBoard={(columnId) => handleMoveToBoard(task.id, columnId)}
          onArchive={showArchived ? undefined : () => handleArchive(task)}
          onRestore={showArchived ? () => handleRestore(task) : undefined}
          onDuplicate={() => handleDuplicate(task)}
          onDelete={() => confirmDelete(task)}
          onTimeChanged={() => void loadTasks()}
        />
      {/each}
    </div>

    <!-- Pagination -->
    {#if total > getPageSize()}
      <div
        class="mt-6 flex items-center justify-between border-t pt-4"
        style="border-color: var(--border)"
      >
        <p class="text-sm" style="color: var(--text-muted)">{pageLabel('backlog', total)}</p>
        <div class="flex items-center gap-2">
          <span class="text-xs" style="color: var(--text-muted)">
            {t('common.page', {
              page: getCurrentPage('backlog'),
              total: totalPages(total),
            })}
          </span>
          <div class="flex gap-1">
            <Button
              variant="secondary"
              size="sm"
              disabled={!canGoPrev('backlog')}
              onclick={() => handlePageChange(getCurrentPage('backlog') - 1)}
            >
              {t('common.prev')}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={!canGoNext('backlog', total)}
              onclick={() => handlePageChange(getCurrentPage('backlog') + 1)}
            >
              {t('common.next')}
            </Button>
          </div>
        </div>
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
  onTimeChanged={() => void loadTasks()}
  onTaskRefreshed={(fresh) => {
    if (selectedTask && selectedTask.id === fresh.id) {
      selectedTask = new models.BoardTask({ ...selectedTask, ...fresh });
    }
  }}
/>

<!-- New task modal -->
<TaskModal
  open={showNewTaskModal}
  task={null}
  {columns}
  {categories}
  durationFormat={getDurationFormat()}
  hoursPerDay={getHoursPerDay()}
  onSave={handleSaveTask}
  onClose={() => (showNewTaskModal = false)}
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
