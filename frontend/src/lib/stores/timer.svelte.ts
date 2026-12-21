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
): Promise<void> {
  if (segments.length === 0) return;
  try {
    const entries = await saveTimerSession(taskId, segments);
    if (entries.length > 0) {
      bumpRevision();
      toastSuccess(t('timer.switchedSaved', { title: taskTitle }));
    }
  } catch (e) {
    toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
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
    state.active = null;
    state.now = endedAt;
    stopTicker();
    await persistActiveSegments(previous.taskId, previous.taskTitle, segments);
  }
  state.active = { taskId, taskTitle, segments: [], segmentStartedAt: Date.now() };
  state.now = Date.now();
  startTicker();
}

/**
 * Stops the active timer and asks the backend to calculate the pending
 * session. The active state is cleared immediately; confirming persists it,
 * cancelling discards it.
 */
export async function stopTimerForConfirmation(): Promise<PendingTimer | null> {
  const active = state.active;
  if (!active) return null;
  const endedAt = Date.now();
  const segments = closeActiveSegments(active, endedAt);
  state.active = null;
  state.now = endedAt;
  stopTicker();
  if (segments.length === 0) return null;
  try {
    const preview = await previewTimerSession(active.taskId, segments);
    if (preview.totalSeconds <= 0) return null;
    return {
      taskId: active.taskId,
      taskTitle: active.taskTitle,
      segments,
      preview,
    };
  } catch (e) {
    toastError(t('toast.timeSaveError', { message: errorMessage(e) }));
    return null;
  }
}

/** Persists a pending timer session after the user confirms it. */
export async function commitPendingTimer(pending: PendingTimer): Promise<boolean> {
  if (pending.preview.totalSeconds <= 0) return true;
  try {
    await saveTimerSession(pending.taskId, pending.segments);
    bumpRevision();
    toastSuccess(t('timer.timeAddedToast', { time: formatClock(pending.preview.totalSeconds) }));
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
