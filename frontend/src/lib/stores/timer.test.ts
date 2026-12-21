import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const previewTimerSession = vi.fn();
const saveTimerSession = vi.fn();
const addTaskTime = vi.fn();

vi.mock('../../lib/wailsjs/wailsjs/go/main/App', () => ({
  PreviewTimerSession: (...args: unknown[]) => previewTimerSession(...args),
  SaveTimerSession: (...args: unknown[]) => saveTimerSession(...args),
  AddTaskTime: (...args: unknown[]) => addTaskTime(...args),
}));

import {
  addManualTime,
  cancelPendingTimer,
  commitPendingTimer,
  elapsedSecondsFor,
  getPendingTimer,
  isTimerActive,
  isTimerPaused,
  isTimerRunning,
  pauseTimer,
  resetTimerState,
  resumeTimer,
  startTimer,
  stopTimerForConfirmation,
} from './timer.svelte.ts';
import { getToasts, removeToast } from './toasts.svelte.ts';

function clearToasts() {
  while (getToasts().length > 0) removeToast(getToasts()[0].id);
}

function previewFromSegments(
  _taskId: number,
  segments: Array<{ started_at_ms: number; ended_at_ms: number }>,
) {
  const totalMs = segments.reduce(
    (sum, segment) => sum + Math.max(0, segment.ended_at_ms - segment.started_at_ms),
    0,
  );
  return {
    total_ms: totalMs,
    total_seconds: Math.floor(totalMs / 1000),
    days: [],
  };
}

describe('timer store', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-01-01T10:00:00Z'));
    resetTimerState();
    clearToasts();
    previewTimerSession.mockReset().mockImplementation(previewFromSegments);
    saveTimerSession.mockReset().mockResolvedValue([]);
    addTaskTime.mockReset().mockResolvedValue({});
  });

  afterEach(() => {
    resetTimerState();
    clearToasts();
    vi.useRealTimers();
  });

  it('tracks the global active timer and elapsed seconds', async () => {
    await startTimer(1, 'Tarea 1');
    expect(isTimerActive(1)).toBe(true);
    expect(isTimerRunning(1)).toBe(true);
    expect(isTimerRunning(2)).toBe(false);

    await vi.advanceTimersByTimeAsync(65_000);
    expect(elapsedSecondsFor(1)).toBe(65);
    expect(elapsedSecondsFor(2)).toBe(0);
  });

  it('pauses and resumes without counting paused time or saving', async () => {
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(30_000);
    pauseTimer(1);

    expect(isTimerActive(1)).toBe(true);
    expect(isTimerRunning(1)).toBe(false);
    expect(isTimerPaused(1)).toBe(true);
    expect(elapsedSecondsFor(1)).toBe(30);

    await vi.advanceTimersByTimeAsync(60_000);
    expect(elapsedSecondsFor(1)).toBe(30);

    resumeTimer(1);
    expect(isTimerRunning(1)).toBe(true);
    expect(isTimerPaused(1)).toBe(false);

    await vi.advanceTimersByTimeAsync(15_000);
    expect(elapsedSecondsFor(1)).toBe(45);
    expect(previewTimerSession).not.toHaveBeenCalled();
    expect(saveTimerSession).not.toHaveBeenCalled();
  });

  it('stops for confirmation, previews with the backend, and persists only when committed', async () => {
    previewTimerSession.mockResolvedValueOnce({
      total_ms: 90_000,
      total_seconds: 90,
      days: [{ work_date: '2026-01-01', active_ms: 90_000, seconds: 90 }],
    });
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(90_000);

    const pending = await stopTimerForConfirmation();
    expect(pending?.preview.totalSeconds).toBe(90);
    expect(pending?.preview.days).toEqual([
      { workDate: '2026-01-01', activeMs: 90_000, seconds: 90 },
    ]);
    expect(isTimerActive(1)).toBe(false);
    expect(previewTimerSession).toHaveBeenCalledWith(1, [
      expect.objectContaining({
        started_at_ms: Date.parse('2026-01-01T10:00:00Z'),
        ended_at_ms: Date.parse('2026-01-01T10:01:30Z'),
      }),
    ]);

    await commitPendingTimer(pending!);
    expect(saveTimerSession).toHaveBeenCalledWith(1, [
      expect.objectContaining({
        started_at_ms: Date.parse('2026-01-01T10:00:00Z'),
        ended_at_ms: Date.parse('2026-01-01T10:01:30Z'),
      }),
    ]);
  });

  it('auto-saves the previous task active segments when starting another timer', async () => {
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(30_000);
    pauseTimer(1);
    await vi.advanceTimersByTimeAsync(10_000);
    await startTimer(2, 'Tarea 2');

    expect(previewTimerSession).not.toHaveBeenCalled();
    expect(saveTimerSession).toHaveBeenCalledWith(1, [
      expect.objectContaining({
        started_at_ms: Date.parse('2026-01-01T10:00:00Z'),
        ended_at_ms: Date.parse('2026-01-01T10:00:30Z'),
      }),
    ]);
    expect(isTimerRunning(1)).toBe(false);
    expect(isTimerActive(1)).toBe(false);
    expect(isTimerRunning(2)).toBe(true);
    expect(elapsedSecondsFor(2)).toBe(0);
  });

  it('keeps the previous timer active and does not start the new one when saving fails', async () => {
    saveTimerSession.mockRejectedValueOnce(new Error('boom'));
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(30_000);

    await startTimer(2, 'Tarea 2');

    expect(saveTimerSession).toHaveBeenCalledWith(1, [
      expect.objectContaining({
        started_at_ms: Date.parse('2026-01-01T10:00:00Z'),
        ended_at_ms: Date.parse('2026-01-01T10:00:30Z'),
      }),
    ]);
    expect(isTimerActive(1)).toBe(true);
    expect(isTimerRunning(1)).toBe(true);
    expect(isTimerActive(2)).toBe(false);
    expect(elapsedSecondsFor(1)).toBe(30);
    expect(getToasts().some((toast) => toast.type === 'error')).toBe(true);
  });

  it('keeps the timer active when the stop preview fails', async () => {
    previewTimerSession.mockRejectedValueOnce(new Error('boom'));
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(30_000);

    const pending = await stopTimerForConfirmation();

    expect(pending).toBeNull();
    expect(isTimerActive(1)).toBe(true);
    expect(isTimerRunning(1)).toBe(true);
    expect(elapsedSecondsFor(1)).toBe(30);
    expect(getToasts().some((toast) => toast.type === 'error')).toBe(true);
  });

  it('exposes the pending timer and cancels it without saving', async () => {
    previewTimerSession.mockResolvedValueOnce({ total_ms: 60_000, total_seconds: 60, days: [] });
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(60_000);

    const pending = await stopTimerForConfirmation();
    expect(pending).not.toBeNull();
    expect(getPendingTimer()).toEqual(pending);

    cancelPendingTimer();
    expect(getPendingTimer()).toBeNull();
    expect(saveTimerSession).not.toHaveBeenCalled();
  });

  it('clears the pending timer after a successful commit and keeps it on failure', async () => {
    previewTimerSession.mockResolvedValueOnce({ total_ms: 60_000, total_seconds: 60, days: [] });
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(60_000);
    const pending = await stopTimerForConfirmation();

    saveTimerSession.mockRejectedValueOnce(new Error('boom'));
    expect(await commitPendingTimer(pending!)).toBe(false);
    expect(getPendingTimer()).toEqual(pending);

    saveTimerSession.mockResolvedValueOnce([{ id: 1 }]);
    expect(await commitPendingTimer(pending!)).toBe(true);
    expect(getPendingTimer()).toBeNull();
  });

  it('discards sessions shorter than one second without asking for confirmation', async () => {
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(500);

    const pending = await stopTimerForConfirmation();
    expect(pending).toBeNull();
    expect(isTimerActive(1)).toBe(false);
    expect(previewTimerSession).toHaveBeenCalled();
    expect(saveTimerSession).not.toHaveBeenCalled();
  });

  it('adds manual time with exact seconds and work date', async () => {
    const ok = await addManualTime(1, 2700, '2026-01-01');
    expect(ok).toBe(true);
    expect(addTaskTime).toHaveBeenCalledWith(1, 2700, '2026-01-01', 'manual');
  });
});
