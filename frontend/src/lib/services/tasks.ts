/**
 * Task service: centralizes the contract with the Wails bindings so the views
 * do not depend on the exact shape of each response.
 */
import * as App from '../../../bindings/task-todo/app';
import * as models from '../../../bindings/task-todo/internal/models';

export interface TaskListPage {
  tasks: models.BoardTask[];
  total: number;
}

export interface TimerSegmentRange {
  startedAt: number;
  endedAt: number;
}

export interface TimerDayPreview {
  workDate: string;
  activeMs: number;
  seconds: number;
}

export interface TimerSessionPreview {
  totalMs: number;
  totalSeconds: number;
  days: TimerDayPreview[];
}

/**
 * @param filter - Filter/pagination.
 * @returns Board tasks and total.
 */
export async function fetchBoardTasks(filter: models.TaskFilter): Promise<TaskListPage> {
  const result = await App.GetBoardTasks(filter);
  return { tasks: result?.tasks ?? [], total: result?.total ?? 0 };
}

/**
 * @param filter - Filter/pagination.
 * @returns Backlog tasks and total.
 */
export async function fetchBacklogTasks(filter: models.TaskFilter): Promise<TaskListPage> {
  const result = await App.GetBacklogTasks(filter);
  return { tasks: result?.tasks ?? [], total: result?.total ?? 0 };
}

/**
 * @param filter - Filter/pagination.
 * @returns Archived tasks and total.
 */
export async function fetchArchivedTasks(filter: models.TaskFilter): Promise<TaskListPage> {
  const result = await App.GetArchivedTasks(filter);
  return { tasks: result?.tasks ?? [], total: result?.total ?? 0 };
}

/**
 * Fetches one task by id (fresh data from SQLite).
 * @param taskId - Task id.
 * @returns The task or null when it no longer exists.
 */
export async function fetchTask(taskId: number): Promise<models.Task | null> {
  try {
    return (await App.GetTask(taskId)) ?? null;
  } catch {
    return null;
  }
}

/**
 * @param taskId - Task id.
 * @returns Time entries for the task (newest first).
 */
export async function fetchTaskTimeEntries(taskId: number): Promise<models.TimeEntry[]> {
  return (await App.GetTaskTimeEntries(taskId)) ?? [];
}

/**
 * Records a manual time entry for a task.
 * @param taskId - Task id.
 * @param seconds - Positive number of seconds.
 * @param workDate - Local YYYY-MM-DD work date (empty means today).
 * @returns Created entry.
 */
export async function addTaskTime(
  taskId: number,
  seconds: number,
  workDate = '',
  source = 'manual',
): Promise<models.TimeEntry> {
  return App.AddTaskTime(taskId, seconds, workDate, source);
}

function toTimerSegmentModels(segments: TimerSegmentRange[]): models.TimerSegment[] {
  return segments.map(
    (segment) =>
      new models.TimerSegment({
        started_at_ms: segment.startedAt,
        ended_at_ms: segment.endedAt,
      }),
  );
}

/**
 * Calculates a timer session split per local calendar day without saving it.
 * @param taskId - Task id.
 * @param segments - Active intervals in Unix milliseconds (pauses excluded).
 * @returns Total and per-day breakdown.
 */
export async function previewTimerSession(
  taskId: number,
  segments: TimerSegmentRange[],
): Promise<TimerSessionPreview> {
  const result = await App.PreviewTimerSession(taskId, toTimerSegmentModels(segments));
  return {
    totalMs: result?.total_ms ?? 0,
    totalSeconds: result?.total_seconds ?? 0,
    days: (result?.days ?? []).map((day) => ({
      workDate: day.work_date,
      activeMs: day.active_ms,
      seconds: day.seconds,
    })),
  };
}

/**
 * Saves the active intervals of a completed timer session, split per local day.
 * @param taskId - Task id.
 * @param segments - Active intervals in Unix milliseconds (pauses excluded).
 * @returns Created entries.
 */
export async function saveTimerSession(
  taskId: number,
  segments: TimerSegmentRange[],
): Promise<models.TimeEntry[]> {
  return (await App.SaveTimerSession(taskId, toTimerSegmentModels(segments))) ?? [];
}

/** Edits an existing time entry's seconds and work date. */
export async function updateTaskTime(id: number, seconds: number, workDate: string): Promise<void> {
  await App.UpdateTaskTime(id, seconds, workDate);
}

/** Deletes a time entry and updates the task total. */
export async function deleteTaskTime(id: number): Promise<void> {
  await App.DeleteTaskTime(id);
}

/**
 * @param taskId - Task id.
 * @param limit - Maximum number of entries.
 * @param offset - Offset.
 * @returns Task changes (empty when there are none).
 */
export async function fetchTaskChanges(
  taskId: number,
  limit = 50,
  offset = 0,
): Promise<models.TaskChange[]> {
  return (await App.GetTaskChanges(taskId, limit, offset)) ?? [];
}
