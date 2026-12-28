<script lang="ts">
  import { untrack } from 'svelte';
  import { todayISO } from '../utils/dates';
  import { countWords, htmlPlainText } from '../utils/richText';
  import * as models from '../../../bindings/task-todo/internal/models';
  import { fetchTask, fetchTaskChanges, fetchTaskTimeEntries } from '../services/tasks';
  import { toastError } from '../stores/toasts.svelte.ts';
  import { getTimerRevision } from '../stores/timer.svelte.ts';
  import { getRefreshRevision } from '../stores/refresh.svelte.ts';
  import { errorMessage } from '../utils/errors';
  import Modal from '../ui/Modal.svelte';
  import ConfirmDialog from './ConfirmDialog.svelte';
  import DocumentModal from './DocumentModal.svelte';
  import TaskModalHeader from './TaskModalHeader.svelte';
  import TaskEditPanel from './TaskEditPanel.svelte';
  import TaskHistoryPanel from './TaskHistoryPanel.svelte';
  import TaskTimePanel from './TaskTimePanel.svelte';
  import TaskModalFooter from './TaskModalFooter.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    open = false,
    task,
    columns = [],
    categories = [],
    durationFormat = '1h 30min',
    hoursPerDay = 8,
    initialFullscreen = false,
    initialReadOnly = false,
    onSave,
    onClose,
    onTimeChanged,
    onTaskRefreshed,
  }: {
    open?: boolean;
    task?: models.BoardTask | null;
    columns?: { id: number; name: string; color: string }[];
    categories?: { id: number; name: string; color: string; icon: string }[];
    durationFormat?: string;
    hoursPerDay?: number;
    initialFullscreen?: boolean;
    initialReadOnly?: boolean;
    onSave?: (data: models.Task) => Promise<void>;
    onClose?: () => void;
    onTimeChanged?: () => void;
    onTaskRefreshed?: (task: models.Task) => void;
  } = $props();

  let activeTab = $state<'edit' | 'history' | 'time'>('edit');
  let documentMode = $state(false);
  let readOnly = $state(false);
  let saving = $state(false);
  let history: models.TaskChange[] = $state([]);
  let loadingHistory = $state(false);
  let timeEntries: models.TimeEntry[] = $state([]);
  let loadingTime = $state(false);

  // Form data
  let formTitle = $state('');
  let formDescription = $state('');
  let formColumnId = $state<number | undefined>(undefined);
  let formCategoryId = $state(1);
  let formStartDate = $state('');
  let formEndDate = $state('');
  let formTotalSeconds = $state(0);
  // Fresh copy fetched from SQLite after an external refresh while the modal is
  // open; merged over the parent-provided task without closing the modal.
  let refreshedTask = $state<models.Task | null>(null);
  const currentTask = $derived<models.BoardTask | null>(
    task ? ({ ...task, ...(refreshedTask ?? {}) } as models.BoardTask) : null,
  );
  let initialSnapshot = $state('');
  let hasReadOnlyOrigin = $state(false);
  let showDiscardConfirm = $state(false);
  // One mounted instance is reused while switching tasks. Reinitialize only
  // when it opens or the task id changes: after a save the parent replaces the
  // task object with fresh data for the same id, and that must not reset the
  // read-only/document mode the user is in.
  let initializedForOpen = false;
  let initializedTaskId: number | null = null;

  function formSnapshot(): string {
    return JSON.stringify([
      formTitle,
      formDescription,
      formColumnId ?? null,
      formCategoryId,
      formStartDate,
      formEndDate,
    ]);
  }

  function applyTaskFields(src: models.Task) {
    formTitle = src.title;
    formDescription = src.description || '';
    formColumnId = src.column_id ?? undefined;
    formCategoryId = src.category_id;
    formStartDate = src.start_date?.slice(0, 10) || '';
    formEndDate = src.end_date?.slice(0, 10) || '';
    formTotalSeconds = src.total_seconds;
  }

  function loadTaskFields() {
    if (currentTask) {
      applyTaskFields(currentTask);
    } else {
      const today = todayISO();
      formTitle = '';
      formDescription = '';
      formColumnId = undefined;
      formCategoryId = 1;
      formStartDate = today;
      formEndDate = today;
      formTotalSeconds = 0;
    }
  }

  // Initialize form when the modal opens or the task changes. Existing tasks
  // opened by views start in full-screen read-only document mode; editing is
  // opt-in. The body runs inside untrack(): formSnapshot() reads every form
  // field, and tracking those reads would reset the form on every keystroke.
  $effect(() => {
    if (!open) {
      initializedForOpen = false;
      return;
    }
    void initialReadOnly;
    void initialFullscreen;
    const taskId = task?.id ?? null;
    if (initializedForOpen && taskId === initializedTaskId) return;
    initializedForOpen = true;
    initializedTaskId = taskId;
    untrack(() => {
      loadTaskFields();
      activeTab = 'edit';
      hasReadOnlyOrigin = Boolean(task && initialReadOnly);
      readOnly = hasReadOnlyOrigin;
      documentMode = Boolean(task && (initialFullscreen || initialReadOnly));
      history = [];
      loadingHistory = false;
      timeEntries = [];
      loadingTime = false;
      refreshedTask = null;
      initialSnapshot = formSnapshot();
    });
    if (task) void loadTimeEntries();
  });

  // External refresh (e.g. CLI writes): reload the open task and the active
  // tab's data in place. Unsaved edits are never clobbered: form fields are
  // only re-applied when the form is not dirty.
  let seenRefreshRevision = getRefreshRevision();
  $effect(() => {
    const revision = getRefreshRevision();
    if (revision === seenRefreshRevision) return;
    seenRefreshRevision = revision;
    if (!open || !task) return;
    void refreshOpenTask();
  });

  async function refreshOpenTask(): Promise<void> {
    if (!task) return;
    const id = task.id;
    const fresh = await fetchTask(id);
    if (!fresh) return;
    if (!open || (task?.id ?? null) !== id) return;
    refreshedTask = fresh;
    onTaskRefreshed?.(fresh);
    if (!dirty) {
      applyTaskFields(fresh);
      initialSnapshot = formSnapshot();
    }
    if (activeTab === 'history') void loadHistory();
    if (activeTab === 'time') void loadTimeEntries();
  }

  // A timer session confirmed from the global dialog bumps the revision;
  // reload the entries and notify the parent view.
  let seenTimerRevision = getTimerRevision();
  $effect(() => {
    const revision = getTimerRevision();
    if (revision === seenTimerRevision) return;
    seenTimerRevision = revision;
    if (!open) return;
    void handleTimeChanged();
  });

  const workedDays = $derived(new Set(timeEntries.map((entry) => entry.work_date)).size);
  const dailyAvg = $derived(() => {
    if (formTotalSeconds === 0) return 0;
    if (workedDays === 0) return currentTask?.daily_avg ?? 0;
    return formTotalSeconds / 3600 / workedDays;
  });

  const showWarning = $derived(dailyAvg() > hoursPerDay);
  const dateError = $derived.by(() => {
    if (!formStartDate || !formEndDate) return t('task.datesRequired');
    if (formEndDate < formStartDate) return t('task.dateOrder');
    return '';
  });
  const dirty = $derived(open && initialSnapshot !== '' && formSnapshot() !== initialSnapshot);
  const wordCount = $derived(countWords(formDescription));
  const charCount = $derived(htmlPlainText(formDescription).length);
  const canSave = $derived(Boolean(formTitle.trim()) && !dateError);

  function handleTabChange(tab: 'edit' | 'history' | 'time') {
    activeTab = tab;
    if (tab === 'history' && currentTask) {
      void loadHistory();
    }
    if (tab === 'time' && currentTask) {
      void loadTimeEntries();
    }
  }

  async function loadHistory() {
    if (!currentTask) return;
    loadingHistory = true;
    try {
      history = await fetchTaskChanges(currentTask.id, 50, 0);
    } catch (e) {
      console.error('Error loading history:', e);
      history = [];
    } finally {
      loadingHistory = false;
    }
  }

  async function loadTimeEntries(): Promise<void> {
    if (!currentTask) return;
    loadingTime = true;
    try {
      timeEntries = await fetchTaskTimeEntries(currentTask.id);
      formTotalSeconds = timeEntries.reduce((sum, entry) => sum + entry.seconds, 0);
    } catch (e) {
      console.error('Error loading time entries:', e);
      toastError(t('toast.timeLoadError', { message: errorMessage(e) }));
      timeEntries = [];
    } finally {
      loadingTime = false;
    }
  }

  async function handleTimeChanged(): Promise<void> {
    await loadTimeEntries();
    onTimeChanged?.();
  }

  async function handleSave() {
    if (readOnly || !formTitle.trim() || dateError) return;

    const data = buildTaskData();
    const returnToReadOnly = Boolean(task && (hasReadOnlyOrigin || documentMode));
    showDiscardConfirm = false;

    saving = true;
    try {
      await onSave?.(data);
      initialSnapshot = formSnapshot();
      if (returnToReadOnly) {
        hasReadOnlyOrigin = true;
        readOnly = true;
        activeTab = 'edit';
      } else {
        onClose?.();
      }
    } catch {
      // The parent surfaces the save error as a toast.
    } finally {
      saving = false;
    }
  }

  function requestClose(): void {
    // The X and the backdrop must not silently drop unsaved edits: Esc and
    // Cancelar already ask, so reuse the same discard confirmation.
    if (dirty) {
      showDiscardConfirm = true;
      return;
    }
    onClose?.();
  }

  function buildTaskData(): models.Task {
    const data = new models.Task();
    data.title = formTitle.trim();
    data.description = formDescription;
    data.column_id = formColumnId;
    data.category_id = formCategoryId;
    data.start_date = formStartDate;
    data.end_date = formEndDate;
    data.in_backlog = !formColumnId;
    data.archived = currentTask?.archived ?? false;
    data.position = currentTask?.position ?? 0;
    return data;
  }

  function startEditing() {
    readOnly = false;
    activeTab = 'edit';
    initialSnapshot = formSnapshot();
  }

  function resetToReadOnly() {
    loadTaskFields();
    // Time changes are persisted independently of the task form; keep the
    // displayed total in sync with the entries loaded during this edit.
    formTotalSeconds = timeEntries.reduce((sum, entry) => sum + entry.seconds, 0);
    initialSnapshot = formSnapshot();
    readOnly = true;
    activeTab = 'edit';
  }

  function discardChangesAndLeave() {
    showDiscardConfirm = false;
    if (task && hasReadOnlyOrigin) {
      resetToReadOnly();
      return;
    }
    // Close directly: requestClose would see the still-dirty form and ask again.
    onClose?.();
  }

  function cancelEdit() {
    if (dirty) {
      showDiscardConfirm = true;
      return;
    }
    discardChangesAndLeave();
  }

  function handleModalEscape() {
    if (readOnly) {
      requestClose();
      return;
    }
    cancelEdit();
  }

  function handleWindowKeydown(e: KeyboardEvent) {
    if (!open || readOnly) return;
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
      e.preventDefault();
      if (!saving && formTitle.trim() && !dateError) void handleSave();
    }
  }
</script>

<svelte:window onkeydown={handleWindowKeydown} />

{#snippet modalContent()}
  <TaskModalHeader
    task={currentTask}
    taskTitle={formTitle}
    {readOnly}
    {documentMode}
    {dirty}
    {activeTab}
    {durationFormat}
    {formTotalSeconds}
    onTimeChanged={() => void handleTimeChanged()}
    onTabChange={handleTabChange}
    onToggleFullscreen={() => (documentMode = !documentMode)}
    onRequestClose={requestClose}
  />

  <div
    class={documentMode
      ? 'flex min-h-0 flex-1'
      : 'flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4'}
  >
    {#if activeTab === 'edit'}
      <TaskEditPanel
        {documentMode}
        {readOnly}
        bind:title={formTitle}
        bind:description={formDescription}
        bind:columnId={formColumnId}
        bind:categoryId={formCategoryId}
        bind:startDate={formStartDate}
        bind:endDate={formEndDate}
        {columns}
        {categories}
        totalSeconds={formTotalSeconds}
        {durationFormat}
        assignee={currentTask?.assignee ?? ''}
        {showWarning}
        dailyAverage={dailyAvg()}
        {hoursPerDay}
        {dateError}
      />
    {:else if activeTab === 'history'}
      <TaskHistoryPanel {history} {loadingHistory} {documentMode} />
    {:else if activeTab === 'time'}
      <TaskTimePanel
        taskId={currentTask?.id ?? null}
        {timeEntries}
        {loadingTime}
        {documentMode}
        onChanged={handleTimeChanged}
      />
    {/if}
  </div>

  <TaskModalFooter
    {activeTab}
    {documentMode}
    {readOnly}
    {wordCount}
    {charCount}
    {saving}
    {canSave}
    onStartEditing={startEditing}
    onCancelEdit={cancelEdit}
    onSave={() => void handleSave()}
  />
{/snippet}

{#if documentMode}
  <DocumentModal
    {open}
    onClose={requestClose}
    onEscape={handleModalEscape}
    ariaLabelledBy="task-modal-title"
  >
    {@render modalContent()}
  </DocumentModal>
{:else}
  <Modal
    {open}
    onClose={requestClose}
    onEscape={handleModalEscape}
    size="lg"
    closeOnBackdrop={false}
    ariaLabelledBy="task-modal-title"
    autofocusSelector="#task-title"
  >
    {@render modalContent()}
  </Modal>
{/if}

<ConfirmDialog
  open={showDiscardConfirm}
  title={t('task.discardTitle')}
  message={t('task.discardMessage')}
  confirmText={t('task.discardConfirm')}
  cancelText={t('task.keepEditing')}
  danger={true}
  onConfirm={discardChangesAndLeave}
  onCancel={() => (showDiscardConfirm = false)}
/>
