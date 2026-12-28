import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const getTaskChanges = vi.fn();
const getTaskTimeEntries = vi.fn();
const getTask = vi.fn();
const addTaskTime = vi.fn();
const updateTaskTime = vi.fn();
const deleteTaskTime = vi.fn();
const previewTimerSession = vi.fn();
const saveTimerSession = vi.fn();

vi.mock('../../../bindings/task-todo/app', () => ({
  GetTask: (...args: unknown[]) => getTask(...args),
  GetTaskChanges: (...args: unknown[]) => getTaskChanges(...args),
  GetTaskTimeEntries: (...args: unknown[]) => getTaskTimeEntries(...args),
  AddTaskTime: (...args: unknown[]) => addTaskTime(...args),
  UpdateTaskTime: (...args: unknown[]) => updateTaskTime(...args),
  DeleteTaskTime: (...args: unknown[]) => deleteTaskTime(...args),
  PreviewTimerSession: (...args: unknown[]) => previewTimerSession(...args),
  SaveTimerSession: (...args: unknown[]) => saveTimerSession(...args),
  GetColumns: vi.fn().mockResolvedValue([]),
  GetCategories: vi.fn().mockResolvedValue([]),
  SaveAttachment: vi.fn().mockResolvedValue('/attachments/' + 'a'.repeat(64) + '.webp'),
}));

import TaskModal from './TaskModal.svelte';
import TimerPendingDialog from './TimerPendingDialog.svelte';
import * as models from '../../../bindings/task-todo/internal/models';
import { requestRefresh } from '../stores/refresh.svelte.ts';
import { isTimerActive, isTimerRunning, resetTimerState } from '../stores/timer.svelte.ts';
import { todayISO } from '../utils/dates';

const task = new models.BoardTask({
  id: 1,
  title: 'Tarea',
  description: '<p>hola</p>',
  column_id: 1,
  category_id: 1,
  start_date: '2026-12-16',
  end_date: '2026-12-16',
  total_seconds: 7200,
  in_backlog: false,
  archived: false,
});

const timeEntry = new models.TimeEntry({
  id: 10,
  task_id: 1,
  seconds: 7200,
  work_date: '2026-12-16',
  recorded_at: '2026-12-16T10:00:00Z',
  source: 'manual',
});

describe('TaskModal', () => {
  beforeEach(() => {
    resetTimerState();
    getTask.mockReset();
    getTaskChanges.mockReset();
    getTaskTimeEntries.mockReset().mockResolvedValue([timeEntry]);
    addTaskTime.mockReset().mockResolvedValue(new models.TimeEntry({ id: 11 }));
    updateTaskTime.mockReset().mockResolvedValue(undefined);
    deleteTaskTime.mockReset().mockResolvedValue(undefined);
    previewTimerSession.mockReset().mockImplementation(async (_taskId, segments) => {
      const totalMs = segments.reduce(
        (sum: number, segment: { started_at_ms: number; ended_at_ms: number }) =>
          sum + Math.max(0, segment.ended_at_ms - segment.started_at_ms),
        0,
      );
      return { total_ms: totalMs, total_seconds: Math.floor(totalMs / 1000), days: [] };
    });
    saveTimerSession.mockReset().mockResolvedValue([]);
  });

  afterEach(() => {
    resetTimerState();
    vi.useRealTimers();
  });

  it('refreshes task data and the open history tab on external refresh', async () => {
    getTaskChanges.mockResolvedValue([]);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(screen.getByText('Historial'));
    await waitFor(() => expect(getTaskChanges).toHaveBeenCalledWith(1, 50, 0));

    // External CLI change while the modal stays open.
    getTask.mockResolvedValue(
      new models.Task({
        id: 1,
        title: 'Tarea actualizada',
        description: '<p>hola</p>',
        column_id: 1,
        category_id: 1,
        assignee: 'CODEX-1',
        start_date: '2026-12-16',
        end_date: '2026-12-16',
        total_seconds: 7200,
      }),
    );
    getTaskChanges.mockResolvedValue([
      {
        id: 9,
        task_id: 1,
        change_type: 'release',
        field: 'assignee',
        old_value: 'CODEX-1',
        new_value: '',
        actor: 'CODEX-1',
        changed_at: '2026-12-16T18:00:00Z',
      },
    ]);

    requestRefresh();

    await waitFor(() => {
      expect(screen.getByText('Liberada')).toBeTruthy();
      expect(screen.getByText('CODEX-1')).toBeTruthy();
    });

    // Switch to the task tab: fields and assignee were refreshed too.
    await fireEvent.click(screen.getByText('Tarea'));
    await waitFor(() => {
      expect((screen.getByLabelText('Título') as HTMLTextAreaElement).value).toBe(
        'Tarea actualizada',
      );
      expect(screen.getByText('CODEX-1')).toBeTruthy();
    });
  });

  it('shows the history entries and hides raw description HTML', async () => {
    getTaskChanges.mockResolvedValue([
      {
        id: 2,
        task_id: 1,
        change_type: 'update',
        field: 'description',
        old_value: '<p>hola</p>',
        new_value: '<p>hola <strong>mundo</strong></p>',
        changed_at: '2026-12-16T17:20:30Z',
      },
      {
        id: 1,
        task_id: 1,
        change_type: 'update',
        field: 'title',
        old_value: 'Viejo',
        new_value: 'Tarea',
        changed_at: '2026-12-16T17:19:00Z',
      },
      {
        id: 3,
        task_id: 1,
        change_type: 'unarchive',
        field: '',
        old_value: '',
        new_value: '',
        changed_at: '2026-12-16T17:18:00Z',
      },
    ]);

    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(screen.getByText('Historial'));

    await waitFor(() => {
      expect(screen.getByText('descripción: contenido modificado')).toBeTruthy();
    });
    expect(screen.getByText(/Título: Viejo → Tarea/)).toBeTruthy();
    expect(screen.getByText('Restauración')).toBeTruthy();
    expect(screen.getByText('Tarea restaurada')).toBeTruthy();
    expect(screen.queryByText(/<strong>/)).toBeNull();
    expect(getTaskChanges).toHaveBeenCalledWith(1, 50, 0);
  });

  it('closes with Escape even when focus is outside the dialog', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: { open: true, task: null, columns: [], categories: [], onClose },
    });

    // Focus leaves the modal (e.g. the trigger button keeps focus).
    (document.activeElement as HTMLElement | null)?.blur();
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(onClose).toHaveBeenCalled();
  });

  it('opens existing tasks in full-screen read-only mode and enables editing on demand', async () => {
    const onClose = vi.fn();
    const onSave = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
        onClose,
        onSave,
      },
    });

    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect(screen.getByText('Detalles')).toBeTruthy();
    expect((screen.getByLabelText('Título') as HTMLInputElement).readOnly).toBe(true);
    // A readonly field must not steal autofocus (or show a caret).
    await waitFor(() =>
      expect(document.activeElement).toBe(document.querySelector('[role="dialog"]')),
    );
    expect((screen.getByLabelText('Columna') as HTMLSelectElement).disabled).toBe(true);
    expect(screen.getByLabelText('Tiempo registrado').textContent).toContain('2h');
    expect(screen.queryByRole('button', { name: 'Negrita' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Guardar' })).toBeNull();

    // Ctrl+S must not save while reading.
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true });
    expect(onSave).not.toHaveBeenCalled();

    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    expect(screen.queryByText('Solo lectura')).toBeNull();
    expect(screen.getByRole('button', { name: 'Negrita' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeTruthy();
    expect((screen.getByLabelText('Título') as HTMLInputElement).readOnly).toBe(false);
    expect((screen.getByLabelText('Columna') as HTMLSelectElement).disabled).toBe(false);

    // Cancelling an edit returns to read-only full screen without closing.
    await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect(onClose).not.toHaveBeenCalled();

    // Escape closes a read-only document directly.
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('keeps one clear navigation for read-only and editing document views', async () => {
    getTaskChanges.mockResolvedValue([]);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
      },
    });

    expect(screen.getByRole('heading', { name: 'Tarea' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Tarea' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Historial' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Tiempo' })).toBeTruthy();
    expect(screen.queryByLabelText('Ver historial')).toBeNull();

    await fireEvent.click(screen.getByRole('button', { name: 'Historial' }));
    await waitFor(() => expect(getTaskChanges).toHaveBeenCalled());
    expect(screen.getByRole('heading', { name: 'Tarea' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Tarea' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Tarea' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    expect(screen.getByRole('heading', { name: 'Tarea' })).toBeTruthy();
    expect(screen.getByText('Sin cambios')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Tarea' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Historial' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Tiempo' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Tiempo' }));
    expect(screen.queryByRole('button', { name: 'Guardar' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Salir de pantalla completa' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Tarea' }));
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeTruthy();
  });

  it('no cierra al hacer click en el fondo del modal en Nueva tarea', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: { open: true, task: null, columns: [], categories: [], onClose },
    });
    const overlay = document.querySelector('[role="presentation"]')!;
    await fireEvent.click(overlay);
    expect(onClose).not.toHaveBeenCalled();
  });

  it('no cierra al hacer click en el fondo del modal al editar una tarea', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onClose,
      },
    });
    const overlay = document.querySelector('[role="presentation"]')!;
    await fireEvent.click(overlay);
    expect(onClose).not.toHaveBeenCalled();

    // En pantalla completa (documento) tampoco cierra al hacer click fuera.
    await fireEvent.click(screen.getByRole('button', { name: 'Pantalla completa' }));
    const documentOverlay = document.querySelector('[role="presentation"]')!;
    await fireEvent.click(documentOverlay);
    expect(onClose).not.toHaveBeenCalled();
  });

  it('returns to read-only document after saving an edit', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
        onSave,
        onClose,
      },
    });

    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect(screen.getByLabelText('Cerrar')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    expect(screen.getByLabelText('Cerrar')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeTruthy();

    const titleInput = screen.getByLabelText('Título') as HTMLInputElement;
    await fireEvent.input(titleInput, { target: { value: 'Tarea editada' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));

    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Guardar' })).toBeNull();
    expect((screen.getByLabelText('Título') as HTMLInputElement).readOnly).toBe(true);
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Tiempo' }));
    expect(screen.getByRole('button', { name: 'Cerrar' })).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Cerrar' }));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('keeps compact mode when editing and saving from a compact read-only view', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
        onSave,
      },
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Salir de pantalla completa' }));
    expect(screen.queryByRole('button', { name: 'Salir de pantalla completa' })).toBeNull();
    expect((screen.getByLabelText('Título') as HTMLInputElement).tagName).toBe('INPUT');

    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    expect((screen.getByLabelText('Título') as HTMLInputElement).tagName).toBe('INPUT');
    expect(screen.getByRole('button', { name: 'Pantalla completa' })).toBeTruthy();

    const titleInput = screen.getByLabelText('Título') as HTMLInputElement;
    await fireEvent.input(titleInput, { target: { value: 'Tarea editada' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));

    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect((screen.getByLabelText('Título') as HTMLInputElement).tagName).toBe('INPUT');
    expect(screen.getByRole('button', { name: 'Editar' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Salir de pantalla completa' })).toBeNull();
  });

  it('keeps compact mode when cancelling an edit from a compact read-only view', async () => {
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
      },
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Salir de pantalla completa' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));

    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect((screen.getByLabelText('Título') as HTMLInputElement).tagName).toBe('INPUT');
    expect(screen.getByRole('button', { name: 'Editar' })).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Salir de pantalla completa' })).toBeNull();
  });

  it('asks before discarding changes when closing with the header X', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onClose,
      },
    });

    const titleInput = screen.getByLabelText('Título') as HTMLInputElement;
    await fireEvent.input(titleInput, { target: { value: 'Tarea cambiada' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Cerrar' }));

    expect(await screen.findByText('Hay cambios sin guardar. ¿Descartarlos?')).toBeTruthy();
    expect(onClose).not.toHaveBeenCalled();

    await fireEvent.click(screen.getByRole('button', { name: 'Descartar' }));
    await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  });

  it('stays in full-screen read-only after saving when the parent replaces the task', async () => {
    const updatedTask = new models.BoardTask({ ...task, title: 'Tarea editada' });
    const onSave = vi.fn();
    const view = render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onSave,
      },
    });
    // The real parent replaces the task object with fresh data after UpdateTask.
    onSave.mockImplementation(async () => {
      await view.rerender({ task: updatedTask });
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Pantalla completa' }));
    expect((screen.getByLabelText('Título') as HTMLTextAreaElement).tagName).toBe('TEXTAREA');

    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));

    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect((screen.getByLabelText('Título') as HTMLTextAreaElement).tagName).toBe('TEXTAREA');
    expect(screen.getByRole('button', { name: 'Salir de pantalla completa' })).toBeTruthy();
  });

  it('handles Escape while editing with and without changes', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
        onClose,
      },
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect(onClose).not.toHaveBeenCalled();

    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    const titleInput = screen.getByLabelText('Título') as HTMLInputElement;
    await fireEvent.input(titleInput, { target: { value: 'Tarea cambiada' } });
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(await screen.findByText('Hay cambios sin guardar. ¿Descartarlos?')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Seguir editando' }));
    await waitFor(() =>
      expect(screen.queryByText('Hay cambios sin guardar. ¿Descartarlos?')).toBeNull(),
    );
    expect((screen.getByLabelText('Título') as HTMLInputElement).value).toBe('Tarea cambiada');

    await fireEvent.keyDown(window, { key: 'Escape' });
    await fireEvent.click(await screen.findByRole('button', { name: 'Descartar' }));
    expect(screen.getByText('Solo lectura')).toBeTruthy();
    expect((screen.getByLabelText('Título') as HTMLInputElement).value).toBe('Tarea');
    expect(onClose).not.toHaveBeenCalled();
  });

  it('asks before discarding changes when closing a compact edit with Escape', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onClose,
      },
    });

    const titleInput = screen.getByLabelText('Título') as HTMLInputElement;
    await fireEvent.input(titleInput, { target: { value: 'Tarea cambiada' } });
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(await screen.findByText('Hay cambios sin guardar. ¿Descartarlos?')).toBeTruthy();
    expect(onClose).not.toHaveBeenCalled();

    await fireEvent.click(screen.getByRole('button', { name: 'Descartar' }));
    await waitFor(() => expect(onClose).toHaveBeenCalledTimes(1));
  });

  it('does not offer full-screen mode for a new task', () => {
    render(TaskModal, {
      props: { open: true, task: null, columns: [], categories: [], onClose: vi.fn() },
    });
    expect(screen.queryByRole('button', { name: 'Pantalla completa' })).toBeNull();
  });

  it('closes the compact modal after saving', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onSave,
        onClose,
      },
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(onSave).toHaveBeenCalledTimes(1));
    expect(onClose).toHaveBeenCalledTimes(1);
  });

  it('shows the new task title without edit tabs', async () => {
    render(TaskModal, {
      props: { open: true, task: null, columns: [], categories: [], onClose: vi.fn() },
    });

    expect(screen.getByText('Nueva tarea')).toBeTruthy();
    expect(screen.queryByRole('button', { name: 'Editar' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Historial' })).toBeNull();
    expect(screen.queryByRole('button', { name: 'Tiempo' })).toBeNull();
    expect(screen.getByRole('button', { name: 'Guardar' })).toBeTruthy();
  });

  it('blocks saving when the end date is before the start date', async () => {
    const onSave = vi.fn();
    const invalidDatesTask = new models.BoardTask({
      ...task,
      start_date: '2026-12-20',
      end_date: '2026-12-10',
    });
    render(TaskModal, {
      props: {
        open: true,
        task: invalidDatesTask,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onSave,
      },
    });

    expect(screen.getByLabelText('Fecha inicio').textContent).toContain('20/12/2026');
    expect(screen.getByLabelText('Fecha fin').textContent).toContain('10/12/2026');
    expect(screen.getByRole('alert').textContent).toContain('anterior');
    const saveButton = screen.getByRole('button', { name: 'Guardar' }) as HTMLButtonElement;
    expect(saveButton.disabled).toBe(true);
    await fireEvent.keyDown(window, { key: 's', ctrlKey: true });
    expect(onSave).not.toHaveBeenCalled();
  });

  it('keeps archived tasks archived after editing', async () => {
    const onSave = vi.fn().mockResolvedValue(undefined);
    const archivedTask = new models.BoardTask({ ...task, archived: true });
    render(TaskModal, {
      props: {
        open: true,
        task: archivedTask,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onSave,
      },
    });

    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(onSave).toHaveBeenCalled());
    expect(onSave.mock.calls[0][0].archived).toBe(true);
    // Wails v3 model constructors initialize missing numeric fields to 0;
    // UpdateTask ignores total_seconds (time entries own the task total).
    expect(onSave.mock.calls[0][0].total_seconds).toBe(0);
  });

  it('reloads history every time the history tab is opened', async () => {
    getTaskChanges
      .mockResolvedValueOnce([
        {
          id: 1,
          task_id: 1,
          change_type: 'update',
          field: 'title',
          old_value: 'Viejo',
          new_value: 'Tarea',
          changed_at: '2026-12-16T17:20:30Z',
        },
      ])
      .mockResolvedValueOnce([
        {
          id: 2,
          task_id: 1,
          change_type: 'update',
          field: 'title',
          old_value: 'Tarea',
          new_value: 'Renombrada',
          changed_at: '2026-12-16T17:21:30Z',
        },
      ]);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: 'Historial' }));
    expect(await screen.findByText('Título: Viejo → Tarea')).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Tiempo' }));
    await fireEvent.click(screen.getByRole('button', { name: 'Historial' }));
    expect(await screen.findByText('Título: Tarea → Renombrada')).toBeTruthy();
    expect(getTaskChanges).toHaveBeenCalledTimes(2);
  });

  it('renders time update and delete audit entries in the history tab', async () => {
    getTaskChanges.mockResolvedValue([
      {
        id: 2,
        task_id: 1,
        change_type: 'time_delete',
        field: 'time_entry',
        old_value: '{"seconds":2700,"work_date":"2026-12-16","source":"manual"}',
        new_value: '',
        changed_at: '2026-12-16T17:21:30Z',
      },
      {
        id: 1,
        task_id: 1,
        change_type: 'time_update',
        field: 'time_entry',
        old_value: '{"seconds":1800,"work_date":"2026-12-16","source":"timer"}',
        new_value: '{"seconds":2700,"work_date":"2026-12-17","source":"timer"}',
        changed_at: '2026-12-16T17:20:30Z',
      },
    ]);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: 'Historial' }));
    expect(await screen.findByText('Eliminación de tiempo')).toBeTruthy();
    expect(screen.getByText('Tiempo eliminado: 00:45:00 · 2026-12-16 · Manual')).toBeTruthy();
    expect(screen.getByText('Edición de tiempo')).toBeTruthy();
    expect(
      screen.getByText(
        'Tiempo: 00:30:00 · 2026-12-16 · Cronómetro → 00:45:00 · 2026-12-17 · Cronómetro',
      ),
    ).toBeTruthy();
  });

  it('formats duration audit changes in the history tab', async () => {
    getTaskChanges.mockResolvedValue([
      {
        id: 3,
        task_id: 1,
        change_type: 'update',
        field: 'total_seconds',
        old_value: '3600',
        new_value: '5400',
        changed_at: '2026-12-16T17:20:30Z',
      },
    ]);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: 'Historial' }));
    expect(await screen.findByText('Tiempo registrado: 01:00:00 → 01:30:00')).toBeTruthy();
  });

  it('mueve la barra del editor a ancho completo fuera de la hoja en pantalla completa', async () => {
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onClose: vi.fn(),
      },
    });
    await waitFor(() => expect(document.querySelector('.rich-toolbar')).not.toBeNull());
    expect(document.querySelector('.rich-toolbar')?.closest('.rich-editor')).not.toBeNull();
    expect(document.querySelector('[role="dialog"]')?.className).toContain('max-h-[92vh]');

    await fireEvent.click(screen.getByRole('button', { name: 'Pantalla completa' }));
    await waitFor(() =>
      expect(document.querySelector('[data-doc-toolbar] .rich-toolbar')).not.toBeNull(),
    );
    const toolbar = document.querySelector('.rich-toolbar')!;
    expect(toolbar.closest('.card')).toBeNull();
    expect(document.querySelector('[data-doc-toolbar]')?.parentElement?.classList).toContain(
      'scroll-area',
    );
    expect(toolbar.classList.contains('w-full')).toBe(true);
    expect(toolbar.classList.contains('justify-center')).toBe(true);
    const toolbarWrapper = document.querySelector('[data-doc-toolbar] > div');
    expect(toolbarWrapper?.className).toContain('mx-auto');
    expect(toolbarWrapper?.className).toContain('max-w-[52rem]');
    expect(document.querySelector('[role="dialog"]')?.className).not.toContain('max-h-[92vh]');
    const documentHost = document.querySelector('.editor-host-document') as HTMLElement;
    expect(documentHost.className).not.toContain('max-h-[min(14rem,16vh)]');
    expect(documentHost.className).not.toContain('overflow-y-auto');

    await fireEvent.click(screen.getByRole('button', { name: 'Salir de pantalla completa' }));
    await waitFor(() => expect(document.querySelector('[data-doc-toolbar]')).toBeNull());
    await waitFor(() =>
      expect(document.querySelector('.rich-toolbar')?.closest('.rich-editor')).not.toBeNull(),
    );
    expect(document.querySelector('.rich-toolbar')?.classList.contains('justify-center')).toBe(
      false,
    );
    const compactHost = document.querySelector('.editor-host') as HTMLElement;
    expect(compactHost.className).toContain('max-h-[min(14rem,16vh)]');
    expect(compactHost.className).toContain('overflow-y-auto');
  });

  it('toggles full-screen with the button and Escape exits instead of toggling layout', async () => {
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        onClose,
      },
    });

    expect(screen.queryByText('Detalles')).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: 'Pantalla completa' }));
    expect(screen.getByText('Detalles')).toBeTruthy();
    // Metadata stays visible in document mode.
    expect(screen.getByLabelText('Columna')).toBeTruthy();
    expect(screen.getByLabelText('Categoría')).toBeTruthy();
    expect(screen.getByLabelText('Fecha inicio')).toBeTruthy();
    expect(screen.getByLabelText('Tiempo registrado')).toBeTruthy();

    // Escape never minimizes the document: it exits the compact-origin edit.
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(onClose).toHaveBeenCalledTimes(1);
    expect(screen.getByText('Detalles')).toBeTruthy();

    // The layout toggle remains exclusive to the full-screen button.
    await fireEvent.click(screen.getByRole('button', { name: 'Salir de pantalla completa' }));
    expect(screen.queryByText('Detalles')).toBeNull();
  });

  it('confirms the elapsed time and records a timer session', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
      },
    });

    render(TimerPendingDialog);

    await waitFor(() => expect(screen.getByText('02:00:00')).toBeTruthy());
    await fireEvent.click(screen.getByLabelText('Iniciar conteo'));
    expect(await screen.findByText('00:00:00')).toBeTruthy();
    await vi.advanceTimersByTimeAsync(90_000);
    expect(await screen.findByText('00:01:30')).toBeTruthy();
    await fireEvent.click(screen.getByLabelText('Detener conteo'));

    expect(await screen.findByText('¿Sumar 00:01:30 a la duración?')).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Agregar tiempo' }));

    await waitFor(() => {
      expect(saveTimerSession).toHaveBeenCalledTimes(1);
      const [taskId, segments] = saveTimerSession.mock.calls[0];
      expect(taskId).toBe(1);
      expect(segments).toHaveLength(1);
      expect(Math.floor((segments[0].ended_at_ms - segments[0].started_at_ms) / 1000)).toBe(90);
    });
  });

  it('pauses, resumes, and discards the session when cancelled', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
      },
    });

    render(TimerPendingDialog);

    await waitFor(() => expect(screen.getByText('02:00:00')).toBeTruthy());
    await fireEvent.click(screen.getByLabelText('Iniciar conteo'));
    expect(await screen.findByText('00:00:00')).toBeTruthy();
    await vi.advanceTimersByTimeAsync(30_000);
    await fireEvent.click(screen.getByLabelText('Pausar conteo'));
    await waitFor(() => expect(screen.getByText('00:00:30')).toBeTruthy());
    expect(screen.getByLabelText('Reanudar conteo')).toBeTruthy();

    await vi.advanceTimersByTimeAsync(60_000);
    expect(screen.getByText('00:00:30')).toBeTruthy();

    await fireEvent.click(screen.getByLabelText('Reanudar conteo'));
    await vi.advanceTimersByTimeAsync(15_000);
    expect(await screen.findByText('00:00:45')).toBeTruthy();

    await fireEvent.click(screen.getByLabelText('Detener conteo'));
    expect(await screen.findByText('¿Sumar 00:00:45 a la duración?')).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Cancelar' }));
    await waitFor(() => expect(screen.queryByText('¿Sumar 00:00:45 a la duración?')).toBeNull());
    expect(saveTimerSession).not.toHaveBeenCalled();
    expect(await screen.findByText('02:00:00')).toBeTruthy();
    expect(screen.getByLabelText('Iniciar conteo')).toBeTruthy();
  });

  it('leaves the global timer unchanged when the modal closes', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const onClose = vi.fn();
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
        initialFullscreen: true,
        initialReadOnly: true,
        onClose,
      },
    });

    await fireEvent.click(screen.getByLabelText('Iniciar conteo'));
    await vi.advanceTimersByTimeAsync(30_000);
    await fireEvent.keyDown(window, { key: 'Escape' });

    expect(onClose).toHaveBeenCalledTimes(1);
    expect(previewTimerSession).not.toHaveBeenCalled();
    expect(saveTimerSession).not.toHaveBeenCalled();
    expect(isTimerActive(1)).toBe(true);
    expect(isTimerRunning(1)).toBe(true);
    expect(screen.queryByText(/¿Sumar/)).toBeNull();
  });

  it('shows time entries in the Tiempo tab and allows adding time', async () => {
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: 'Tiempo' }));
    expect(await screen.findByText('02:00:00')).toBeTruthy();
    expect(screen.getByText(/Manual/)).toBeTruthy();

    expect(screen.getByText(/Formatos válidos/)).toBeTruthy();
    const durationInput = screen.getByLabelText('Tiempo');
    await fireEvent.input(durationInput, { target: { value: '45m' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Agregar' }));

    await waitFor(() => expect(addTaskTime).toHaveBeenCalledWith(1, 2700, todayISO(), 'manual'));
  });

  it('edits and deletes a time entry from the Tiempo tab', async () => {
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: 'Tiempo' }));
    await screen.findByText('02:00:00');
    await fireEvent.click(screen.getByLabelText('Editar'));
    expect(screen.getByText(/Formatos válidos/)).toBeTruthy();
    const durationInput = screen.getByLabelText('Tiempo');
    await fireEvent.input(durationInput, { target: { value: '1h 30m' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(updateTaskTime).toHaveBeenCalledWith(10, 5400, '2026-12-16'));

    await fireEvent.click(screen.getByLabelText('Eliminar'));
    const dialog = (await screen.findByText('Eliminar tiempo')).closest(
      '[role="dialog"]',
    ) as HTMLElement;
    await fireEvent.click(within(dialog).getByRole('button', { name: 'Eliminar' }));
    await waitFor(() => expect(deleteTaskTime).toHaveBeenCalledWith(10));
  });

  it('edits a time entry with seconds from the Tiempo tab', async () => {
    getTaskTimeEntries.mockResolvedValue([
      new models.TimeEntry({
        id: 10,
        task_id: 1,
        seconds: 90,
        work_date: '2026-12-16',
        recorded_at: '2026-12-16T10:00:00Z',
        source: 'manual',
      }),
    ]);
    render(TaskModal, {
      props: {
        open: true,
        task,
        columns: [{ id: 1, name: 'Pendiente', color: '#000' }],
        categories: [{ id: 1, name: 'Sin categoría', color: '#000', icon: '📋' }],
      },
    });

    await fireEvent.click(await screen.findByRole('button', { name: 'Tiempo' }));
    expect(await screen.findByText('00:01:30')).toBeTruthy();
    await fireEvent.click(screen.getByLabelText('Editar'));
    const durationInput = screen.getByLabelText('Tiempo') as HTMLInputElement;
    expect(durationInput.value).toBe('1m 30s');
    await fireEvent.input(durationInput, { target: { value: '1m 45s' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(updateTaskTime).toHaveBeenCalledWith(10, 105, '2026-12-16'));
  });
});
