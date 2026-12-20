import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const getTaskChanges = vi.fn();
const getTaskTimeEntries = vi.fn();
const addTaskTime = vi.fn();
const updateTaskTime = vi.fn();
const deleteTaskTime = vi.fn();
const addTimerSession = vi.fn();

vi.mock('../../lib/wailsjs/wailsjs/go/main/App', () => ({
  GetTaskChanges: (...args: unknown[]) => getTaskChanges(...args),
  GetTaskTimeEntries: (...args: unknown[]) => getTaskTimeEntries(...args),
  AddTaskTime: (...args: unknown[]) => addTaskTime(...args),
  UpdateTaskTime: (...args: unknown[]) => updateTaskTime(...args),
  DeleteTaskTime: (...args: unknown[]) => deleteTaskTime(...args),
  AddTimerSession: (...args: unknown[]) => addTimerSession(...args),
  GetColumns: vi.fn().mockResolvedValue([]),
  GetCategories: vi.fn().mockResolvedValue([]),
  SaveAttachment: vi.fn().mockResolvedValue('/attachments/' + 'a'.repeat(64) + '.webp'),
}));

import TaskModal from './TaskModal.svelte';
import { models } from '../../lib/wailsjs/wailsjs/go/models';
import { resetTimerState } from '../stores/timer.svelte.ts';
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
    getTaskChanges.mockReset();
    getTaskTimeEntries.mockReset().mockResolvedValue([timeEntry]);
    addTaskTime.mockReset().mockResolvedValue(new models.TimeEntry({ id: 11 }));
    updateTaskTime.mockReset().mockResolvedValue(undefined);
    deleteTaskTime.mockReset().mockResolvedValue(undefined);
    addTimerSession.mockReset().mockResolvedValue([]);
  });

  afterEach(() => {
    resetTimerState();
    vi.useRealTimers();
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
    expect(onSave.mock.calls[0][0].total_seconds).toBeUndefined();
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
    expect(document.querySelector('[role="dialog"]')?.className).toContain('max-h-[90vh]');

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
    expect(document.querySelector('[role="dialog"]')?.className).not.toContain('max-h-[90vh]');
    const documentHost = document.querySelector('.editor-host-document') as HTMLElement;
    expect(documentHost.className).not.toContain('max-h-[min(14rem,16vh)]');
    expect(documentHost.className).not.toContain('overflow-y-auto');

    await fireEvent.keyDown(window, { key: 'Escape' });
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

  it('toggles full-screen document mode and Escape leaves it before closing', async () => {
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

    // First Escape exits full screen without closing the modal.
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(screen.queryByText('Detalles')).toBeNull();
    expect(onClose).not.toHaveBeenCalled();

    // Second Escape closes the modal.
    await fireEvent.keyDown(window, { key: 'Escape' });
    expect(onClose).toHaveBeenCalled();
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

    await waitFor(() => expect(screen.getByText('02:00:00')).toBeTruthy());
    await fireEvent.click(screen.getByLabelText('Iniciar conteo'));
    await vi.advanceTimersByTimeAsync(90_000);
    await fireEvent.click(screen.getByLabelText('Detener conteo'));

    expect(await screen.findByText('¿Sumar 00:01:30 a la duración?')).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Agregar tiempo' }));

    await waitFor(() =>
      expect(addTimerSession).toHaveBeenCalledWith(1, expect.any(String), expect.any(String)),
    );
  });

  it('keeps the global timer running when the modal closes', async () => {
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
    expect(addTimerSession).not.toHaveBeenCalled();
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
    expect(await screen.findByText('2h')).toBeTruthy();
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
    await screen.findByText('2h');
    await fireEvent.click(screen.getByLabelText('Editar'));
    expect(screen.getByText(/Formatos válidos/)).toBeTruthy();
    const durationInput = screen.getByLabelText('Tiempo');
    await fireEvent.input(durationInput, { target: { value: '1h 30m' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() => expect(updateTaskTime).toHaveBeenCalledWith(10, 5400, '2026-12-16'));

    await fireEvent.click(screen.getByLabelText('Eliminar'));
    const deleteButtons = screen.getAllByRole('button', { name: 'Eliminar' });
    await fireEvent.click(deleteButtons[deleteButtons.length - 1]);
    await waitFor(() => expect(deleteTaskTime).toHaveBeenCalledWith(10));
  });
});
