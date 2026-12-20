<script lang="ts">
  import { models } from '../../lib/wailsjs/wailsjs/go/models';
  import { addTaskTime, deleteTaskTime, updateTaskTime } from '../services/tasks';
  import { toastError, toastSuccess } from '../stores/toasts.svelte.ts';
  import { errorMessage } from '../utils/errors';
  import { todayISO, formatWorkDateTime } from '../utils/dates';
  import { formatDuration } from '../utils/duration';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import DatePicker from '../ui/DatePicker.svelte';
  import DurationInput from './DurationInput.svelte';
  import ConfirmDialog from './ConfirmDialog.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    taskId = null,
    timeEntries = [],
    loadingTime = false,
    durationFormat = '1h 30min',
    documentMode = false,
    onChanged = () => {},
  }: {
    taskId?: number | null;
    timeEntries?: models.TimeEntry[];
    loadingTime?: boolean;
    durationFormat?: string;
    documentMode?: boolean;
    onChanged?: () => void | Promise<void>;
  } = $props();

  let newTimeSeconds = $state(0);
  let newTimeDate = $state(todayISO());
  let editingTimeId = $state<number | null>(null);
  let editTimeSeconds = $state(0);
  let editTimeDate = $state('');
  let deletingTimeEntry = $state<models.TimeEntry | null>(null);

  async function addTimeEntry(): Promise<void> {
    if (taskId == null || newTimeSeconds <= 0) return;
    try {
      await addTaskTime(taskId, newTimeSeconds, newTimeDate || todayISO(), 'manual');
      newTimeSeconds = 0;
      newTimeDate = todayISO();
      await onChanged();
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
      await onChanged();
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
      await onChanged();
      toastSuccess(t('toast.timeDeleted'));
    } catch (e) {
      toastError(t('toast.timeDeleteError', { message: errorMessage(e) }));
    }
  }
</script>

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
                  <label class="block text-xs font-medium" style="color: var(--text-secondary)">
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
