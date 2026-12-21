import { t } from '../i18n/index.svelte.ts';
import {
  addTaskTime,
  previewTimerSession,
  saveTimerSession,
  type TimerSegmentRange,
  type TimerSessionPreview,
} from '../services/tasks';
import { formatClock } from '../utils/duration';
import { errorMessage } from '../utils/errors';
import { toastError, toastSuccess } from './toasts.svelte.ts';

export interface PendingTimer {
  taskId: number;
  taskTitle: string;
  segments: TimerSegmentRange[];
  preview: TimerSessionPreview;
}

export interface ActiveTimer {
  taskId: number;
  taskTitle: string;
  segments: TimerSegmentRange[];
  segmentStartedAt: number | null;
}

const state = $state<{
  active: ActiveTimer | null;
  now: number;
  revision: number;
  pending: PendingTimer | null;
}>({
  active: null,
  now: Date.now(),
  revision: 0,
  pending: null,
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

function segmentsMs(segments: TimerSegmentRange[]): number {
  return segments.reduce(
    (sum, segment) => sum + Math.max(0, segment.endedAt - segment.startedAt),
    0,
  );
}

function activeElapsedMs(active: ActiveTimer, now: number): number {
  const openMs = active.segmentStartedAt !== null ? Math.max(0, now - active.segmentStartedAt) : 0;
  return segmentsMs(active.segments) + openMs;
}

function closeActiveSegments(active: ActiveTimer, endedAt: number): TimerSegmentRange[] {
  const segments = active.segments.map((segment) => ({ ...segment }));
  if (active.segmentStartedAt !== null && endedAt > active.segmentStartedAt) {
    segments.push({ startedAt: active.segmentStartedAt, endedAt });
  }
  return segments;
}

/** Snapshot of the currently active timer (or null). */
export function getActiveTimer(): ActiveTimer | null {
  return state.active;
}

/** Monotonic revision bumped whenever time is persisted (useful for reloads). */
export function getTimerRevision(): number {
  return state.revision;
}

/** Pending timer session waiting for the user's confirmation (or null). */
export function getPendingTimer(): PendingTimer | null {
  return state.pending;
}

/** Discards the pending timer session without saving it. */
export function cancelPendingTimer(): void {
  state.pending = null;
}

/** True when the given task owns the global timer (running or paused). */
export function isTimerActive(taskId: number): boolean {
  return state.active?.taskId === taskId;
}

/** True when the given task's timer is actively counting (not paused). */
export function isTimerRunning(taskId: number): boolean {
  return state.active?.taskId === taskId && state.active.segmentStartedAt !== null;
}

/** True when the given task's timer is active but paused. */
export function isTimerPaused(taskId: number): boolean {
  return state.active?.taskId === taskId && state.active.segmentStartedAt === null;
}

/** Seconds elapsed for the given task in the active timer, or 0. */
export function elapsedSecondsFor(taskId: number): number {
  if (!state.active || state.active.taskId !== taskId) return 0;
  return Math.max(0, Math.floor(activeElapsedMs(state.active, state.now) / 1000));
}

function bumpRevision(): void {
  state.revision += 1;
}

async function persistActiveSegments(
  taskId: number,
  taskTitle: string,
  segments: TimerSegmentRange[],
): Promise<boolean> {
  if (segments.length === 0) return true;
  try {
    const entries = await saveTimerSession(taskId, segments);
    if (entries.length > 0) {
      bumpRevision();
      toastSuccess(t('timer.switchedSaved', { title: taskTitle }));
    }
    return true;
  } catch (e) {
    toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
    return false;
  }
}

/** Pauses the active timer without saving or clearing the session. */
export function pauseTimer(taskId?: number): void {
  const active = state.active;
  if (!active || (taskId !== undefined && active.taskId !== taskId)) return;
  if (active.segmentStartedAt === null) return;
  const endedAt = Date.now();
  state.active = {
    ...active,
    segments: closeActiveSegments(active, endedAt),
    segmentStartedAt: null,
  };
  state.now = endedAt;
  stopTicker();
}

/** Resumes a paused timer without losing the accumulated active time. */
export function resumeTimer(taskId?: number): void {
  const active = state.active;
  if (!active || (taskId !== undefined && active.taskId !== taskId)) return;
  if (active.segmentStartedAt !== null) return;
  const now = Date.now();
  state.active = { ...active, segmentStartedAt: now };
  state.now = now;
  startTicker();
}

/**
 * Starts the global timer for a task, or resumes it when it is paused. If
 * another task is active, its active segments are saved automatically first
 * and a toast informs the user.
 */
export async function startTimer(taskId: number, taskTitle: string): Promise<void> {
  if (state.active?.taskId === taskId) {
    if (isTimerPaused(taskId)) resumeTimer(taskId);
    return;
  }
  if (state.active) {
    const previous = state.active;
    const endedAt = Date.now();
    const segments = closeActiveSegments(previous, endedAt);
    const wasRunning = previous.segmentStartedAt !== null;
    // Persist first: the previous session must survive a failed save, so the
    // new timer only starts once the old segments are safely stored.
    const saved = await persistActiveSegments(previous.taskId, previous.taskTitle, segments);
    if (!saved) {
      state.active = {
        ...previous,
        segments,
        // Keep counting from the close point when it was running; stay paused
        // otherwise.
        segmentStartedAt: wasRunning ? endedAt : null,
      };
      state.now = endedAt;
      if (wasRunning) startTicker();
      return;
    }
    state.active = null;
    state.now = endedAt;
    stopTicker();
  }
  state.active = { taskId, taskTitle, segments: [], segmentStartedAt: Date.now() };
  state.now = Date.now();
  startTicker();
}

/**
 * Stops the active timer and asks the backend to calculate the pending
 * session. The timer stays active until the preview succeeds: a failed preview
 * must not lose the running/paused session. Confirming persists it, cancelling
 * discards it.
 */
export async function stopTimerForConfirmation(): Promise<PendingTimer | null> {
  const active = state.active;
  if (!active) return null;
  const endedAt = Date.now();
  const segments = closeActiveSegments(active, endedAt);
  const clearActive = () => {
    state.active = null;
    state.now = endedAt;
    stopTicker();
  };
  if (segments.length === 0) {
    clearActive();
    return null;
  }
  try {
    const preview = await previewTimerSession(active.taskId, segments);
    if (preview.totalSeconds <= 0) {
      clearActive();
      return null;
    }
    clearActive();
    const pending: PendingTimer = {
      taskId: active.taskId,
      taskTitle: active.taskTitle,
      segments,
      preview,
    };
    state.pending = pending;
    return pending;
  } catch (e) {
    toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
    return null;
  }
}

/** Persists a pending timer session after the user confirms it. */
export async function commitPendingTimer(pending: PendingTimer): Promise<boolean> {
  if (pending.preview.totalSeconds <= 0) {
    state.pending = null;
    return true;
  }
  try {
    await saveTimerSession(pending.taskId, pending.segments);
    // There is a single pending session: clear it once persisted.
    state.pending = null;
    bumpRevision();
    toastSuccess(t('timer.timeAddedToast', { time: formatClock(pending.preview.totalSeconds) }));
    return true;
  } catch (e) {
    // Keep the pending session so the dialog can retry or cancel it.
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
  state.pending = null;
  state.now = Date.now();
  state.revision = 0;
}
