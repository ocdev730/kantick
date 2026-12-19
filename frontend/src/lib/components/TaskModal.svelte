<script lang="ts">
  import { untrack } from 'svelte';
  import { formatDateTime, formatWorkDateTime, todayISO } from '../utils/dates';
  import { formatClock, formatDuration } from '../utils/duration';
  import { countWords, htmlPlainText } from '../utils/richText';
  import { models } from '../../lib/wailsjs/wailsjs/go/models';
  import {
    addTaskTime,
    deleteTaskTime,
    fetchTaskChanges,
    fetchTaskTimeEntries,
    updateTaskTime,
  } from '../services/tasks';
  import { toastError, toastSuccess } from '../stores/toasts.svelte.ts';
  import { errorMessage } from '../utils/errors';
  import RichEditor from './RichEditor.svelte';
  import TaskMetaFields from './TaskMetaFields.svelte';
  import TaskTimeControls from './TaskTimeControls.svelte';
  import ConfirmDialog from './ConfirmDialog.svelte';
  import DurationInput from './DurationInput.svelte';
  import Modal from '../ui/Modal.svelte';
  import DatePicker from '../ui/DatePicker.svelte';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Icon from '../ui/Icon.svelte';
  import Badge from '../ui/Badge.svelte';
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
  } = $props();

  let activeTab = $state<'edit' | 'history' | 'time'>('edit');
  let documentMode = $state(false);
  let readOnly = $state(false);
  let saving = $state(false);
  let history: models.TaskChange[] = $state([]);
  let loadingHistory = $state(false);
  let timeEntries: models.TimeEntry[] = $state([]);
  let loadingTime = $state(false);
  let newTimeSeconds = $state(0);
  let newTimeDate = $state(todayISO());
  let editingTimeId = $state<number | null>(null);
  let editTimeSeconds = $state(0);
  let editTimeDate = $state('');
  let deletingTimeEntry = $state<models.TimeEntry | null>(null);

  // Form data
  let formTitle = $state('');
  let formDescription = $state('');
  let formColumnId = $state<number | undefined>(undefined);
  let formCategoryId = $state(1);
  let formStartDate = $state('');
  let formEndDate = $state('');
  let formTotalSeconds = $state(0);
  let initialSnapshot = $state('');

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

  function loadTaskFields() {
    if (task) {
      formTitle = task.title;
      formDescription = task.description || '';
      formColumnId = task.column_id;
      formCategoryId = task.category_id;
      formStartDate = task.start_date?.slice(0, 10) || '';
      formEndDate = task.end_date?.slice(0, 10) || '';
      formTotalSeconds = task.total_seconds;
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
    if (open) {
      void task;
      void initialReadOnly;
      void initialFullscreen;
      untrack(() => {
        loadTaskFields();
        activeTab = 'edit';
        readOnly = Boolean(task && initialReadOnly);
        documentMode = Boolean(task && (initialFullscreen || initialReadOnly));
        history = [];
        loadingHistory = false;
        timeEntries = [];
        loadingTime = false;
        newTimeSeconds = 0;
        newTimeDate = todayISO();
        editingTimeId = null;
        deletingTimeEntry = null;
        initialSnapshot = formSnapshot();
      });
      if (task) void loadTimeEntries();
    }
  });

  const workedDays = $derived(new Set(timeEntries.map((entry) => entry.work_date)).size);
  const dailyAvg = $derived(() => {
    if (formTotalSeconds === 0) return 0;
    if (workedDays === 0) return task?.daily_avg ?? 0;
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

  function handleTabChange(tab: 'edit' | 'history' | 'time') {
    activeTab = tab;
    if (tab === 'history' && task && history.length === 0) {
      void loadHistory();
    }
    if (tab === 'time' && task) {
      void loadTimeEntries();
    }
  }

  async function loadHistory() {
    if (!task) return;
    loadingHistory = true;
    try {
      history = await fetchTaskChanges(task.id, 50, 0);
    } catch (e) {
      console.error('Error loading history:', e);
      history = [];
    } finally {
      loadingHistory = false;
    }
  }

  async function handleSave() {
    if (readOnly || !formTitle.trim() || dateError) return;

    const data = buildTaskData();

    saving = true;
    try {
      await onSave?.(data);
      initialSnapshot = formSnapshot();
    } finally {
      saving = false;
    }
  }

  function handleBackdropClick() {
    requestClose();
  }

  /** Human label for an audit-log field name. */
  function fieldLabel(field: string): string {
    switch (field) {
      case 'title':
        return t('task.title');
      case 'column_id':
        return t('task.column');
      case 'category_id':
        return t('task.category');
      case 'start_date':
        return t('task.startDate');
      case 'end_date':
        return t('task.endDate');
      case 'total_seconds':
      case 'total_minutes':
        return t('task.duration');
      case 'position':
        return t('task.position');
      default:
        return field;
    }
  }

  /** Formats an audit-log value, showing exact time including seconds. */
  function formatHistoryValue(field: string | undefined, value: string | undefined): string {
    if (!value) return t('task.emptyValue');
    if (field === 'total_seconds' || field === 'total_minutes') {
      const numeric = Number(value);
      if (Number.isFinite(numeric)) {
        return formatClock(field === 'total_seconds' ? numeric : numeric * 60);
      }
    }
    return value;
  }

  /** Human label for an audit-log change type. */
  function changeTypeLabel(type: string): string {
    switch (type) {
      case 'create':
        return t('task.change.create');
      case 'update':
        return t('task.change.update');
      case 'move':
        return t('task.change.move');
      case 'reorder':
        return t('task.change.reorder');
      case 'archive':
        return t('task.change.archive');
      case 'unarchive':
      case 'restore':
        return t('task.change.restore');
      case 'duplicate':
        return t('task.change.duplicate');
      default:
        return type;
    }
  }

  async function loadTimeEntries(): Promise<void> {
    if (!task) return;
    loadingTime = true;
    try {
      timeEntries = await fetchTaskTimeEntries(task.id);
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

  async function addTimeEntry(): Promise<void> {
    if (!task || newTimeSeconds <= 0) return;
    try {
      await addTaskTime(task.id, newTimeSeconds, newTimeDate || todayISO(), 'manual');
      newTimeSeconds = 0;
      newTimeDate = todayISO();
      await loadTimeEntries();
      onTimeChanged?.();
      toastSuccess(t('toast.timeAdded'));
    } catch (e) {
      toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
    }
  }

  function startEditTime(entry: models.TimeEntry): void {
    editingTimeId = entry.id;
    editTimeSeconds = entry.seconds;
    editTimeDate = entry.work_date;
  }

  async function saveEditTime(): Promise<void> {
    if (editingTimeId === null || editTimeSeconds <= 0) return;
    try {
      await updateTaskTime(editingTimeId, editTimeSeconds, editTimeDate || todayISO());
      editingTimeId = null;
      await loadTimeEntries();
      onTimeChanged?.();
      toastSuccess(t('toast.timeUpdated'));
    } catch (e) {
      toastError(t('toast.timeUpdateError', { message: errorMessage(e) }));
    }
  }

  async function deleteTimeEntry(): Promise<void> {
    const entry = deletingTimeEntry;
    deletingTimeEntry = null;
    if (!entry) return;
    try {
      await deleteTaskTime(entry.id);
      await loadTimeEntries();
      onTimeChanged?.();
      toastSuccess(t('toast.timeDeleted'));
    } catch (e) {
      toastError(t('toast.timeDeleteError', { message: errorMessage(e) }));
    }
  }

  function requestClose(): void {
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
    data.archived = task?.archived ?? false;
    data.position = task?.position ?? 0;
    return data;
  }

  function startEditing() {
    readOnly = false;
    activeTab = 'edit';
    documentMode = true;
    initialSnapshot = formSnapshot();
  }

  function cancelEdit() {
    if (task && initialReadOnly) {
      loadTaskFields();
      // Time changes are persisted independently of the task form; keep the
      // displayed total in sync with the entries loaded during this edit.
      formTotalSeconds = timeEntries.reduce((sum, entry) => sum + entry.seconds, 0);
      initialSnapshot = formSnapshot();
      readOnly = true;
      documentMode = true;
      activeTab = 'edit';
      return;
    }
    requestClose();
  }

  function handleModalEscape() {
    // Read-only documents are already full-screen: Escape closes them.
    if (readOnly) {
      handleBackdropClick();
      return;
    }
    // Editing: first Escape leaves full screen; the next one closes.
    if (documentMode) {
      documentMode = false;
      return;
    }
    handleBackdropClick();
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

<Modal
  {open}
  onClose={handleBackdropClick}
  onEscape={handleModalEscape}
  variant={documentMode ? 'document' : 'dialog'}
  size="lg"
  closeOnBackdrop={!documentMode}
  ariaLabelledBy="task-modal-title"
  autofocusSelector="#task-title"
>
  <!-- Header -->
  <div
    class="flex flex-shrink-0 items-center justify-between gap-3 border-b px-4 py-3"
    style="border-color: var(--border)"
  >
    <div class="flex min-w-0 items-center gap-2">
      <h2 id="task-modal-title" class="truncate text-base font-semibold" style="color: var(--text)">
        {task ? (readOnly ? task.title : t('task.edit')) : t('task.new')}
      </h2>
      {#if readOnly}
        <Badge variant="neutral">{t('task.readOnly')}</Badge>
      {:else if documentMode}
        <Badge variant={dirty ? 'warning' : 'success'}>
          {dirty ? t('task.unsaved') : t('task.noChanges')}
        </Badge>
      {/if}
    </div>
    <div class="flex items-center gap-1">
      {#if task && documentMode}
        <TaskTimeControls
          taskId={task.id}
          title={task.title}
          baseSeconds={formTotalSeconds}
          {durationFormat}
          showQuickAdd={false}
          alwaysClock
          onChanged={() => void handleTimeChanged()}
        />
      {/if}
      {#if task && documentMode}
        <IconButton
          icon="calendar"
          label={t('task.tabTime')}
          active={activeTab === 'time'}
          onclick={() => handleTabChange(activeTab === 'time' ? 'edit' : 'time')}
        />
        <IconButton
          icon={activeTab === 'history' ? 'pencil' : 'clock'}
          label={activeTab === 'history' ? t('task.backToTask') : t('task.showHistory')}
          active={activeTab === 'history'}
          onclick={() => handleTabChange(activeTab === 'history' ? 'edit' : 'history')}
        />
      {/if}
      {#if readOnly}
        <Button variant="primary" size="sm" icon="pencil" onclick={startEditing}>
          {t('common.edit')}
        </Button>
      {:else if activeTab === 'edit'}
        <IconButton
          icon={documentMode ? 'minimize' : 'maximize'}
          label={documentMode ? t('task.exitFullscreen') : t('task.fullscreen')}
          active={documentMode}
          onclick={() => (documentMode = !documentMode)}
        />
      {/if}
      <IconButton icon="x" label={t('common.close')} onclick={requestClose} />
    </div>
  </div>

  <!-- Tabs (only in modal mode for existing tasks) -->
  {#if !documentMode && !readOnly && task}
    <div class="flex flex-shrink-0 gap-4 border-b px-4" style="border-color: var(--border)">
      <button
        class="border-b-2 px-1 py-2.5 text-sm font-medium transition-colors {activeTab === 'edit'
          ? 'border-[var(--accent)] text-[var(--accent)]'
          : 'border-transparent hover:text-[var(--text)]'}"
        style={activeTab === 'edit' ? '' : 'color: var(--text-muted)'}
        onclick={() => handleTabChange('edit')}
      >
        {t('task.tabEdit')}
      </button>
      {#if task}
        <button
          class="border-b-2 px-1 py-2.5 text-sm font-medium transition-colors {activeTab ===
          'history'
            ? 'border-[var(--accent)] text-[var(--accent)]'
            : 'border-transparent hover:text-[var(--text)]'}"
          style={activeTab === 'history' ? '' : 'color: var(--text-muted)'}
          onclick={() => handleTabChange('history')}
        >
          {t('task.tabHistory')}
        </button>
        <button
          class="border-b-2 px-1 py-2.5 text-sm font-medium transition-colors {activeTab === 'time'
            ? 'border-[var(--accent)] text-[var(--accent)]'
            : 'border-transparent hover:text-[var(--text)]'}"
          style={activeTab === 'time' ? '' : 'color: var(--text-muted)'}
          onclick={() => handleTabChange('time')}
        >
          {t('task.tabTime')}
        </button>
      {/if}
    </div>
  {/if}

  <!-- Body -->
  <div
    class={documentMode
      ? 'flex min-h-0 flex-1'
      : 'flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4'}
  >
    {#if activeTab === 'edit'}
      <div
        class={documentMode ? 'scroll-area min-w-0 flex-1' : 'min-w-0'}
        style={documentMode ? 'background: var(--bg-subtle)' : ''}
      >
        <div
          class={documentMode
            ? 'card mx-auto my-6 min-h-[calc(100%-3rem)] max-w-[52rem] px-8 py-8 md:px-12 md:py-10'
            : ''}
        >
          <!-- Title -->
          <div class={documentMode ? 'mb-4' : ''}>
            <label
              for="task-title"
              class={documentMode ? 'sr-only' : 'mb-1 block text-xs font-medium'}
              style={documentMode ? '' : 'color: var(--text-secondary)'}
            >
              {t('task.title')}
            </label>
            <input
              id="task-title"
              type="text"
              bind:value={formTitle}
              readonly={readOnly}
              placeholder={t('task.titlePlaceholder')}
              class={documentMode
                ? 'w-full border-0 border-b bg-transparent px-0 pb-2 text-3xl font-bold tracking-tight focus:border-[var(--accent)] focus:outline-none focus:ring-0'
                : 'input'}
              style={documentMode ? 'color: var(--text); border-color: var(--border)' : ''}
            />
          </div>

          <!-- Description (rich text) -->
          <div>
            {#if !documentMode}
              <label
                for="task-description"
                class="mb-1 block text-xs font-medium"
                style="color: var(--text-secondary)"
              >
                {t('task.description')}
              </label>
            {/if}
            <RichEditor
              bind:value={formDescription}
              id="task-description"
              ariaLabel={t('task.description')}
              placeholder={t('editor.placeholder')}
              variant={documentMode ? 'document' : 'compact'}
              readonly={readOnly}
            />
          </div>
        </div>
      </div>

      <!-- Metadata: sidebar in document mode, fields block in modal mode -->
      <aside
        class={documentMode ? 'scroll-area w-72 flex-shrink-0 border-l p-4' : ''}
        style={documentMode ? 'border-color: var(--border); background: var(--bg-subtle)' : ''}
      >
        {#if documentMode}
          <h3
            class="mb-3 flex items-center gap-1.5 text-xs font-semibold tracking-wide uppercase"
            style="color: var(--text-muted)"
          >
            <Icon name="info" size={14} />
            {t('task.details')}
          </h3>
        {/if}
        {#if showWarning}
          <div
            class="mb-4 flex items-start gap-2 rounded-lg border p-3 text-sm"
            style="border-color: color-mix(in srgb, var(--warning) 35%, transparent); background: var(--warning-soft); color: var(--warning)"
          >
            <Icon name="alert" size={16} class="mt-0.5" />
            <span>{t('task.overLimit', { avg: dailyAvg().toFixed(1), hours: hoursPerDay })}</span>
          </div>
        {/if}
        <TaskMetaFields
          bind:columnId={formColumnId}
          bind:categoryId={formCategoryId}
          bind:startDate={formStartDate}
          bind:endDate={formEndDate}
          totalSeconds={formTotalSeconds}
          {columns}
          {categories}
          {durationFormat}
          layout={documentMode ? 'sidebar' : 'grid'}
          disabled={readOnly}
          dateError={readOnly ? '' : dateError}
        />
      </aside>
    {:else if activeTab === 'history'}
      <div class="w-full {documentMode ? 'scroll-area p-4' : ''}">
        {#if loadingHistory}
          <div class="flex items-center justify-center py-10">
            <div
              class="h-6 w-6 animate-spin rounded-full border-2 border-[var(--accent)] border-t-transparent"
            ></div>
            <span class="ml-2 text-sm" style="color: var(--text-muted)">
              {t('task.historyLoading')}
            </span>
          </div>
        {:else if history.length === 0}
          <p class="py-10 text-center text-sm" style="color: var(--text-muted)">
            {t('task.historyEmpty')}
          </p>
        {:else}
          <div class="mx-auto max-w-3xl space-y-2">
            {#each history as entry (entry.id)}
              <div class="card p-3 text-sm">
                <div class="flex items-center gap-2">
                  <span class="text-xs font-medium" style="color: var(--text-muted)">
                    {formatDateTime(entry.changed_at ?? '')}
                  </span>
                  <Badge variant="neutral">{changeTypeLabel(entry.change_type)}</Badge>
                </div>
                {#if entry.field}
                  {#if entry.field === 'description'}
                    <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                      {t('task.historyDescription')}
                    </p>
                  {:else}
                    <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                      {fieldLabel(entry.field)}: {formatHistoryValue(entry.field, entry.old_value)} →
                      {formatHistoryValue(entry.field, entry.new_value)}
                    </p>
                  {/if}
                {:else if entry.change_type === 'archive'}
                  <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                    {t('task.historyArchived')}
                  </p>
                {:else if entry.change_type === 'unarchive' || entry.change_type === 'restore'}
                  <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                    {t('task.historyRestored')}
                  </p>
                {:else if entry.change_type === 'duplicate'}
                  <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                    {t('task.historyDuplicated')}
                  </p>
                {:else if entry.change_type === 'create'}
                  <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                    {t('task.historyCreated')}{entry.new_value ? `: ${entry.new_value}` : ''}
                  </p>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {:else if activeTab === 'time'}
      <div class="w-full {documentMode ? 'scroll-area p-4' : ''}">
        <div class="mx-auto max-w-3xl space-y-4">
          {#if editingTimeId === null}
            <div class="card space-y-3 p-3">
              <h3 class="text-sm font-semibold" style="color: var(--text)">
                {t('task.timeAdd')}
              </h3>
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label class="block text-xs font-medium" style="color: var(--text-secondary)">
                    {t('task.timeDuration')}
                    <DurationInput
                      id="time-new-duration"
                      ariaLabel={t('task.timeDuration')}
                      value={newTimeSeconds}
                      onChange={(seconds) => (newTimeSeconds = seconds)}
                    />
                  </label>
                  <p class="mt-1 text-xs" style="color: var(--text-muted)">
                    {t('task.timeFormatHint')}
                  </p>
                </div>
                <div>
                  <label
                    for="time-new-date"
                    class="mb-1 block text-xs font-medium"
                    style="color: var(--text-secondary)"
                  >
                    {t('task.timeDate')}
                  </label>
                  <DatePicker
                    id="time-new-date"
                    bind:value={newTimeDate}
                    ariaLabel={t('task.timeDate')}
                  />
                </div>
              </div>
              <div class="flex justify-end">
                <Button
                  variant="primary"
                  size="sm"
                  icon="plus"
                  disabled={newTimeSeconds <= 0}
                  onclick={() => void addTimeEntry()}
                >
                  {t('timer.addButton')}
                </Button>
              </div>
            </div>
          {/if}

          {#if loadingTime}
            <div class="flex items-center justify-center py-10">
              <div
                class="h-6 w-6 animate-spin rounded-full border-2 border-[var(--accent)] border-t-transparent"
              ></div>
              <span class="ml-2 text-sm" style="color: var(--text-muted)">
                {t('common.loading')}
              </span>
            </div>
          {:else if timeEntries.length === 0}
            <p class="py-10 text-center text-sm" style="color: var(--text-muted)">
              {t('task.timeEntriesEmpty')}
            </p>
          {:else}
            <div class="space-y-2">
              {#each timeEntries as entry (entry.id)}
                <div class="card p-3 text-sm">
                  {#if editingTimeId === entry.id}
                    <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                      <div>
                        <label
                          class="block text-xs font-medium"
                          style="color: var(--text-secondary)"
                        >
                          {t('task.timeDuration')}
                          <DurationInput
                            id="edit-time-duration-{entry.id}"
                            ariaLabel={t('task.timeDuration')}
                            value={editTimeSeconds}
                            onChange={(seconds) => (editTimeSeconds = seconds)}
                          />
                        </label>
                        <p class="mt-1 text-xs" style="color: var(--text-muted)">
                          {t('task.timeFormatHint')}
                        </p>
                      </div>
                      <div>
                        <label
                          for="edit-time-date-{entry.id}"
                          class="mb-1 block text-xs font-medium"
                          style="color: var(--text-secondary)"
                        >
                          {t('task.timeDate')}
                        </label>
                        <DatePicker
                          id="edit-time-date-{entry.id}"
                          bind:value={editTimeDate}
                          ariaLabel={t('task.timeDate')}
                        />
                      </div>
                    </div>
                    <div class="mt-2 flex justify-end gap-2">
                      <Button variant="secondary" size="sm" onclick={() => (editingTimeId = null)}>
                        {t('task.timeCancel')}
                      </Button>
                      <Button
                        variant="primary"
                        size="sm"
                        disabled={editTimeSeconds <= 0}
                        onclick={() => void saveEditTime()}
                      >
                        {t('task.timeSave')}
                      </Button>
                    </div>
                  {:else}
                    <div class="flex items-center justify-between gap-3">
                      <div class="min-w-0">
                        <p class="font-medium tabular-nums" style="color: var(--text)">
                          {formatDuration(entry.seconds, durationFormat)}
                        </p>
                        <p class="mt-0.5 text-xs" style="color: var(--text-muted)">
                          {formatWorkDateTime(entry.work_date, entry.recorded_at)} ·
                          {entry.source === 'timer'
                            ? t('task.timeSourceTimer')
                            : t('task.timeSourceManual')}
                        </p>
                      </div>
                      <div class="flex items-center gap-1">
                        <IconButton
                          icon="pencil"
                          label={t('task.timeEdit')}
                          small
                          onclick={() => startEditTime(entry)}
                        />
                        <IconButton
                          icon="trash"
                          label={t('task.timeDelete')}
                          small
                          onclick={() => (deletingTimeEntry = entry)}
                        />
                      </div>
                    </div>
                  {/if}
                </div>
              {/each}
            </div>
          {/if}
        </div>
      </div>
    {/if}
  </div>

  <ConfirmDialog
    open={deletingTimeEntry !== null}
    title={t('task.timeDeleteTitle')}
    message={deletingTimeEntry
      ? t('task.timeDeleteMessage', {
          time: formatDuration(deletingTimeEntry.seconds, durationFormat),
          date: formatWorkDateTime(deletingTimeEntry.work_date, deletingTimeEntry.recorded_at),
        })
      : ''}
    confirmText={t('confirm.yes')}
    danger={true}
    onConfirm={() => void deleteTimeEntry()}
    onCancel={() => (deletingTimeEntry = null)}
  />

  <!-- Footer -->
  {#if activeTab === 'edit'}
    <div
      class="flex flex-shrink-0 items-center justify-between gap-3 border-t px-4 py-3"
      style="border-color: var(--border); background: var(--bg-subtle)"
    >
      <div class="flex items-center gap-3 text-xs" style="color: var(--text-muted)">
        {#if documentMode}
          <span>
            {t('task.wordCount', { count: wordCount })} ·
            {t('task.charCount', { count: charCount })}
          </span>
          {#if readOnly}
            <span class="hidden sm:inline">{t('task.escReadOnly')}</span>
          {:else}
            <span class="hidden sm:inline">{t('task.escSave')}</span>
          {/if}
        {/if}
      </div>
      <div class="flex items-center gap-2">
        {#if readOnly}
          <Button variant="secondary" onclick={requestClose}>{t('common.close')}</Button>
        {:else}
          <Button variant="secondary" onclick={cancelEdit}>{t('common.cancel')}</Button>
          <Button
            variant="primary"
            icon="save"
            loading={saving}
            disabled={!formTitle.trim() || Boolean(dateError)}
            onclick={handleSave}
          >
            {saving ? t('common.saving') : t('common.save')}
          </Button>
        {/if}
      </div>
    </div>
  {/if}
</Modal>
