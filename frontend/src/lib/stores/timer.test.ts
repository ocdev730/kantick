import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const addTimerSession = vi.fn();
const addTaskTime = vi.fn();

vi.mock('../../lib/wailsjs/wailsjs/go/main/App', () => ({
  AddTimerSession: (...args: unknown[]) => addTimerSession(...args),
  AddTaskTime: (...args: unknown[]) => addTaskTime(...args),
}));

import {
  addManualTime,
  commitPendingTimer,
  elapsedSecondsFor,
  isTimerRunning,
  resetTimerState,
  startTimer,
  stopTimerForConfirmation,
} from './timer.svelte.ts';
import { getToasts, removeToast } from './toasts.svelte.ts';

function clearToasts() {
  while (getToasts().length > 0) removeToast(getToasts()[0].id);
}

describe('timer store', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-01-01T10:00:00Z'));
    resetTimerState();
    clearToasts();
    addTimerSession.mockReset().mockResolvedValue([]);
    addTaskTime.mockReset().mockResolvedValue({});
  });

  afterEach(() => {
    resetTimerState();
    clearToasts();
    vi.useRealTimers();
  });

  it('tracks the global active timer and elapsed seconds', async () => {
    await startTimer(1, 'Tarea 1');
    expect(isTimerRunning(1)).toBe(true);
    expect(isTimerRunning(2)).toBe(false);

    await vi.advanceTimersByTimeAsync(65_000);
    expect(elapsedSecondsFor(1)).toBe(65);
    expect(elapsedSecondsFor(2)).toBe(0);
  });

  it('stops for confirmation and persists only when committed', async () => {
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(90_000);

    const pending = stopTimerForConfirmation();
    expect(pending?.elapsed).toBe(90);
    expect(isTimerRunning(1)).toBe(false);

    await commitPendingTimer(pending!);
    expect(addTimerSession).toHaveBeenCalledWith(
      1,
      '2026-01-01T10:00:00.000Z',
      '2026-01-01T10:01:30.000Z',
    );
  });

  it('auto-saves the previous task when starting another timer', async () => {
    await startTimer(1, 'Tarea 1');
    await vi.advanceTimersByTimeAsync(30_000);
    await startTimer(2, 'Tarea 2');

    expect(addTimerSession).toHaveBeenCalledWith(
      1,
      '2026-01-01T10:00:00.000Z',
      '2026-01-01T10:00:30.000Z',
    );
    expect(isTimerRunning(1)).toBe(false);
    expect(isTimerRunning(2)).toBe(true);
  });

  it('adds manual time with exact seconds and work date', async () => {
    const ok = await addManualTime(1, 2700, '2026-01-01');
    expect(ok).toBe(true);
    expect(addTaskTime).toHaveBeenCalledWith(1, 2700, '2026-01-01', 'manual');
  });
});
