import { t } from '../i18n/index.svelte.ts';
import { addTaskTime, addTimerSession } from '../services/tasks';
import { formatClock } from '../utils/duration';
import { errorMessage } from '../utils/errors';
import { toastError, toastSuccess } from './toasts.svelte.ts';

export interface PendingTimer {
  taskId: number;
  taskTitle: string;
  startedAt: number;
  endedAt: number;
  elapsed: number;
}

interface ActiveTimer {
  taskId: number;
  taskTitle: string;
  startedAt: number;
}

const state = $state<{ active: ActiveTimer | null; now: number; revision: number }>({
  active: null,
  now: Date.now(),
  revision: 0,
});

let ticker: ReturnType<typeof setInterval> | null = null;

function startTicker(): void {
  if (ticker) return;
  ticker = setInterval(() => {
    state.now = Date.now();
  }, 1000);
}

function stopTicker(): void {
  if (!ticker) return;
  clearInterval(ticker);
  ticker = null;
}

/** Snapshot of the currently running timer (or null). */
export function getActiveTimer(): ActiveTimer | null {
  return state.active;
}

/** Monotonic revision bumped whenever time is persisted (useful for reloads). */
export function getTimerRevision(): number {
  return state.revision;
}

/** True when the given task owns the global timer. */
export function isTimerRunning(taskId: number): boolean {
  return state.active?.taskId === taskId;
}

/** Seconds elapsed for the given task in the active timer, or 0. */
export function elapsedSecondsFor(taskId: number): number {
  if (!state.active || state.active.taskId !== taskId) return 0;
  return Math.max(0, Math.floor((state.now - state.active.startedAt) / 1000));
}

function bumpRevision(): void {
  state.revision += 1;
}

/**
 * Starts the global timer for a task. If another task is running, its elapsed
 * time is saved automatically first and a toast informs the user.
 */
export async function startTimer(taskId: number, taskTitle: string): Promise<void> {
  if (state.active?.taskId === taskId) return;
  if (state.active) {
    const previous = state.active;
    const endedAt = Date.now();
    const elapsed = Math.max(0, Math.floor((endedAt - previous.startedAt) / 1000));
    state.active = null;
    state.now = endedAt;
    stopTicker();
    if (elapsed > 0) {
      try {
        await addTimerSession(
          previous.taskId,
          new Date(previous.startedAt).toISOString(),
          new Date(endedAt).toISOString(),
        );
        bumpRevision();
        toastSuccess(t('timer.switchedSaved', { title: previous.taskTitle }));
      } catch (e) {
        toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
      }
    }
  }
  state.active = { taskId, taskTitle, startedAt: Date.now() };
  state.now = Date.now();
  startTicker();
}

/**
 * Stops the active timer and returns the pending session for confirmation.
 * The timer is cleared immediately; confirming persists it, cancelling discards it.
 */
export function stopTimerForConfirmation(): PendingTimer | null {
  const active = state.active;
  if (!active) return null;
  const endedAt = Date.now();
  const elapsed = Math.max(0, Math.floor((endedAt - active.startedAt) / 1000));
  state.active = null;
  state.now = endedAt;
  stopTicker();
  if (elapsed <= 0) return null;
  return {
    taskId: active.taskId,
    taskTitle: active.taskTitle,
    startedAt: active.startedAt,
    endedAt,
    elapsed,
  };
}

/** Persists a pending timer session after the user confirms it. */
export async function commitPendingTimer(pending: PendingTimer): Promise<boolean> {
  if (pending.elapsed <= 0) return true;
  try {
    await addTimerSession(
      pending.taskId,
      new Date(pending.startedAt).toISOString(),
      new Date(pending.endedAt).toISOString(),
    );
    bumpRevision();
    toastSuccess(t('timer.timeAddedToast', { time: formatClock(pending.elapsed) }));
    return true;
  } catch (e) {
    toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
    return false;
  }
}

/** Adds a manual time entry (quick add or custom form). */
export async function addManualTime(
  taskId: number,
  seconds: number,
  workDate = '',
): Promise<boolean> {
  if (seconds <= 0) return false;
  try {
    await addTaskTime(taskId, seconds, workDate, 'manual');
    bumpRevision();
    toastSuccess(t('timer.timeAddedToast', { time: formatClock(seconds) }));
    return true;
  } catch (e) {
    toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
    return false;
  }
}

/** Test helper: stops any ticker and clears global timer state. */
export function resetTimerState(): void {
  stopTicker();
  state.active = null;
  state.now = Date.now();
  state.revision = 0;
}
