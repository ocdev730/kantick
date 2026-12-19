/**
 * Task service: centralizes the contract with the Wails bindings so the views
 * do not depend on the exact shape of each response.
 */
import * as App from '../wailsjs/wailsjs/go/main/App';
import { models } from '../wailsjs/wailsjs/go/models';

export interface TaskListPage {
  tasks: models.BoardTask[];
  total: number;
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

/**
 * Records a completed timer session, split per local calendar day by the backend.
 * @param taskId - Task id.
 * @param startedAt - ISO timestamp when the timer started.
 * @param endedAt - ISO timestamp when the timer stopped.
 * @returns Created entries.
 */
export async function addTimerSession(
  taskId: number,
  startedAt: string,
  endedAt: string,
): Promise<models.TimeEntry[]> {
  return (await App.AddTimerSession(taskId, startedAt, endedAt)) ?? [];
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
