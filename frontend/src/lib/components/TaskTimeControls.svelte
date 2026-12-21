<script lang="ts">
  import Icon from '../ui/Icon.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Button from '../ui/Button.svelte';
  import ConfirmDialog from './ConfirmDialog.svelte';
  import DurationInput from './DurationInput.svelte';
  import DatePicker from '../ui/DatePicker.svelte';
  import { dismissable } from '../ui/dismissable';
  import { portal } from '../ui/portal';
  import { anchored } from '../ui/anchored';
  import { formatClock, formatDuration } from '../utils/duration';
  import { todayISO } from '../utils/dates';
  import { t } from '../i18n/index.svelte.ts';
  import {
    addManualTime,
    commitPendingTimer,
    elapsedSecondsFor,
    isTimerActive,
    isTimerPaused,
    isTimerRunning,
    pauseTimer,
    resumeTimer,
    startTimer,
    stopTimerForConfirmation,
    type PendingTimer,
  } from '../stores/timer.svelte.ts';

  let {
    taskId,
    title,
    baseSeconds,
    durationFormat = '1h 30min',
    showQuickAdd = true,
    alwaysClock = false,
    onChanged,
  }: {
    taskId: number;
    title: string;
    baseSeconds: number;
    durationFormat?: string;
    showQuickAdd?: boolean;
    alwaysClock?: boolean;
    onChanged?: () => void;
  } = $props();

  let quickAddOpen = $state(false);
  let customSeconds = $state(0);
  let customDate = $state(todayISO());
  let pendingTimer = $state<PendingTimer | null>(null);
  let busy = $state(false);
  let addButton = $state<HTMLButtonElement | null>(null);
  let menuEl = $state<HTMLDivElement | null>(null);

  const timerActive = $derived(isTimerActive(taskId));
  const running = $derived(isTimerRunning(taskId));
  const paused = $derived(isTimerPaused(taskId));
  const elapsed = $derived(elapsedSecondsFor(taskId));
  // Active sessions always start at 00:00:00; the task total is only shown
  // once the timer is stopped.
  const display = $derived.by(() => {
    if (timerActive) return formatClock(elapsed);
    if (alwaysClock) return formatClock(baseSeconds);
    return formatDuration(baseSeconds, durationFormat);
  });

  const QUICK_OPTIONS = [
    { seconds: 900, key: 'timer.quick15' as const },
    { seconds: 1800, key: 'timer.quick30' as const },
    { seconds: 3600, key: 'timer.quick1h' as const },
  ];

  async function addQuick(seconds: number): Promise<void> {
    quickAddOpen = false;
    if (await addManualTime(taskId, seconds, todayISO())) onChanged?.();
  }

  async function addCustom(): Promise<void> {
    if (customSeconds <= 0) return;
    if (await addManualTime(taskId, customSeconds, customDate || todayISO())) {
      customSeconds = 0;
      customDate = todayISO();
      quickAddOpen = false;
      onChanged?.();
    }
  }

  async function togglePlayPause(): Promise<void> {
    if (busy) return;
    if (running) {
      pauseTimer(taskId);
      return;
    }
    if (paused) {
      resumeTimer(taskId);
      return;
    }
    busy = true;
    try {
      await startTimer(taskId, title);
      onChanged?.();
    } finally {
      busy = false;
    }
  }

  async function stopTimer(): Promise<void> {
    if (busy) return;
    busy = true;
    try {
      pendingTimer = await stopTimerForConfirmation();
    } finally {
      busy = false;
    }
  }

  async function confirmPending(): Promise<void> {
    const pending = pendingTimer;
    if (!pending || busy) return;
    busy = true;
    try {
      if (await commitPendingTimer(pending)) {
        pendingTimer = null;
        onChanged?.();
      }
    } finally {
      busy = false;
    }
  }

  function cancelPending(): void {
    pendingTimer = null;
  }
</script>

<div
  class="relative flex items-center gap-1"
  use:dismissable={{
    enabled: showQuickAdd && quickAddOpen,
    onDismiss: () => (quickAddOpen = false),
    extra: () => [menuEl, document.querySelector('[data-datepicker-popover]')],
  }}
>
  <span
    class="timer-clock text-xs font-medium tabular-nums"
    style="color: {running
      ? 'var(--accent)'
      : timerActive
        ? 'var(--text)'
        : 'var(--text-secondary)'}"
    aria-live="off"
  >
    {display}
  </span>
  <IconButton
    icon={running ? 'pause' : 'play'}
    label={running ? t('timer.pause') : paused ? t('timer.resume') : t('timer.start')}
    title={running ? t('timer.pause') : paused ? t('timer.resume') : t('timer.start')}
    active={running}
    disabled={busy}
    small
    onclick={() => void togglePlayPause()}
  />
  {#if timerActive}
    <IconButton
      icon="stop"
      label={t('timer.stop')}
      title={t('timer.stop')}
      disabled={busy}
      small
      onclick={() => void stopTimer()}
    />
  {/if}
  {#if showQuickAdd}
    <button
      bind:this={addButton}
      type="button"
      class="icon-btn icon-btn-sm"
      aria-label={t('timer.addTime')}
      title={t('timer.addTime')}
      aria-expanded={quickAddOpen}
      onclick={() => (quickAddOpen = !quickAddOpen)}
    >
      <Icon name="plus" size={14} />
    </button>

    {#if quickAddOpen}
      <div
        bind:this={menuEl}
        class="menu-surface fixed z-30 w-64 max-w-[calc(100vw-1rem)] space-y-2 p-2"
        role="menu"
        use:portal
        use:anchored={{ anchor: addButton, align: 'right', offset: 4 }}
      >
        {#each QUICK_OPTIONS as opt (opt.seconds)}
          <button
            class="menu-item w-full"
            role="menuitem"
            onclick={() => void addQuick(opt.seconds)}
          >
            +{t(opt.key)}
          </button>
        {/each}
        <div class="space-y-1.5 border-t pt-2" style="border-color: var(--border)">
          <label class="block text-[11px] font-medium" style="color: var(--text-muted)">
            {t('task.timeDuration')}
            <DurationInput
              id="time-custom-{taskId}"
              ariaLabel={t('task.timeDuration')}
              value={customSeconds}
              onChange={(seconds) => (customSeconds = seconds)}
            />
          </label>
          <p class="text-[11px] leading-snug" style="color: var(--text-muted)">
            {t('task.timeFormatHint')}
          </p>
          <div>
            <label
              for="time-custom-date-{taskId}"
              class="mb-1 block text-[11px] font-medium"
              style="color: var(--text-muted)"
            >
              {t('timer.customDate')}
            </label>
            <DatePicker
              id="time-custom-date-{taskId}"
              bind:value={customDate}
              ariaLabel={t('timer.customDate')}
              align="right"
            />
          </div>
          <Button
            variant="primary"
            size="sm"
            disabled={customSeconds <= 0}
            onclick={() => void addCustom()}
          >
            {t('timer.addButton')}
          </Button>
        </div>
      </div>
    {/if}
  {/if}

  <ConfirmDialog
    open={pendingTimer !== null}
    title={t('timer.confirmTitle')}
    message={t('timer.confirmMessage', {
      time: formatClock(pendingTimer?.preview.totalSeconds ?? 0),
    })}
    confirmText={t('timer.confirmTitle')}
    cancelText={t('common.cancel')}
    onConfirm={() => void confirmPending()}
    onCancel={cancelPending}
  />
</div>
