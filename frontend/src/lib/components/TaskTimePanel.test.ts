import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const deleteTaskTime = vi.fn();

vi.mock('../../../bindings/task-todo/app', () => ({
  DeleteTaskTime: (...args: unknown[]) => deleteTaskTime(...args),
}));

import TaskTimePanel from './TaskTimePanel.svelte';
import * as models from '../../../bindings/task-todo/internal/models';

const entry = new models.TimeEntry({
  id: 10,
  task_id: 1,
  seconds: 3600,
  work_date: '2026-12-16',
  recorded_at: '2026-12-16T10:00:00Z',
  source: 'manual',
});

describe('TaskTimePanel', () => {
  beforeEach(() => {
    deleteTaskTime.mockReset().mockResolvedValue(undefined);
  });

  it('asks for confirmation before deleting a time entry', async () => {
    const onChanged = vi.fn();
    render(TaskTimePanel, { props: { taskId: 1, timeEntries: [entry], onChanged } });

    await fireEvent.click(screen.getByRole('button', { name: 'Eliminar' }));
    expect(await screen.findByText('Eliminar tiempo')).toBeTruthy();
    expect(deleteTaskTime).not.toHaveBeenCalled();

    const dialog = screen.getByRole('dialog');
    await fireEvent.click(within(dialog).getByRole('button', { name: 'Eliminar' }));
    await waitFor(() => expect(deleteTaskTime).toHaveBeenCalledWith(10));
    expect(onChanged).toHaveBeenCalled();
  });

  it('keeps the entry when the confirmation is cancelled', async () => {
    render(TaskTimePanel, { props: { taskId: 1, timeEntries: [entry] } });

    await fireEvent.click(screen.getByRole('button', { name: 'Eliminar' }));
    const dialog = await screen.findByRole('dialog');
    await fireEvent.click(within(dialog).getByRole('button', { name: 'Cancelar' }));

    expect(deleteTaskTime).not.toHaveBeenCalled();
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
  });
});
