/// <reference types="node" />
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../../bindings/task-todo/app', () => ({
  GetColumns: vi.fn(),
  GetCategories: vi.fn(),
  GetAssignees: vi.fn(),
  GetBoardTasks: vi.fn(),
  GetTaskChanges: vi.fn(),
  GetSettings: vi.fn(),
  CreateTask: vi.fn(),
  UpdateTask: vi.fn(),
  DeleteTask: vi.fn(),
  ArchiveTask: vi.fn(),
  DuplicateTask: vi.fn(),
  MoveTask: vi.fn(),
  SaveAttachment: vi.fn(),
  AddTaskTime: vi.fn(),
  PreviewTimerSession: vi.fn(),
  SaveTimerSession: vi.fn(),
  GetTaskTimeEntries: vi.fn(),
  UpdateTaskTime: vi.fn(),
  DeleteTaskTime: vi.fn(),
}));

import * as App from '../../bindings/task-todo/app';
import * as models from '../../bindings/task-todo/internal/models';
import Tablero from './Tablero.svelte';
import { getFilters } from '../lib/stores/filters.svelte.ts';
import { setCurrentPage, setPageSize } from '../lib/stores/pagination.svelte.ts';
import { getSettings } from '../lib/stores/settings.svelte.ts';
import { getToasts, removeToast } from '../lib/stores/toasts.svelte.ts';
import { resetTimerState } from '../lib/stores/timer.svelte.ts';
import { requestRefresh } from '../lib/stores/refresh.svelte.ts';
import { setLocale } from '../lib/i18n/index.svelte.ts';
import { todayISO } from '../lib/utils/dates';

const mocked = vi.mocked(App);

const defaultColumns = [
  { id: 1, name: 'Pendiente', position: 0, color: '#EF4444', sort_default: '', created_at: '' },
  { id: 2, name: 'Hecho', position: 1, color: '#10B981', sort_default: '', created_at: '' },
];

function makeTask(id: number, title: string, columnId: number): models.BoardTask {
  return new models.BoardTask({
    id,
    title,
    description: '<p>Desc</p>',
    column_id: columnId,
    category_id: 1,
    category_name: 'Sin categoría',
    category_color: '#6B7280',
    start_date: '2026-12-16',
    end_date: '2026-12-16',
    total_seconds: 3600,
    daily_avg: 1,
    position: 0,
    in_backlog: false,
    archived: false,
  });
}

let boardData: Record<number, { tasks: models.BoardTask[]; total: number }> = {};

describe('Tablero', () => {
  beforeEach(() => {
    setLocale('es');
    setPageSize(50);
    setCurrentPage('tablero', 1);

    const filters = getFilters();
    filters.date_from = '';
    filters.date_to = '';
    filters.date_preset = '';
    filters.search = '';
    filters.category_ids = [];
    filters.assignee = '';
    filters.hidden_columns = [];
    filters.sort_by = {};

    const settings = getSettings();
    for (const key of Object.keys(settings)) delete settings[key];

    while (getToasts().length > 0) removeToast(getToasts()[0].id);

    boardData = {};
    mocked.GetColumns.mockReset().mockResolvedValue(defaultColumns);
    mocked.GetCategories.mockReset().mockResolvedValue([
      { id: 1, name: 'Sin categoría', color: '#6B7280', icon: '📋', created_at: '' },
    ]);
    mocked.GetAssignees.mockReset().mockResolvedValue([]);
    mocked.GetBoardTasks.mockReset().mockImplementation((async (filter: models.TaskFilter) => {
      const columnId = filter.columns?.[0] ?? 0;
      const data = boardData[columnId] ?? { tasks: [], total: 0 };
      const page = filter.page ?? 1;
      const size = filter.page_size ?? 50;
      return new models.TaskListResult({
        tasks: data.tasks.slice((page - 1) * size, page * size),
        total: data.total,
      });
    }) as unknown as typeof App.GetBoardTasks);
    mocked.GetTaskChanges.mockReset().mockResolvedValue([]);
    mocked.GetSettings.mockReset().mockResolvedValue({});
    mocked.CreateTask.mockReset().mockResolvedValue(new models.Task());
    mocked.UpdateTask.mockReset().mockResolvedValue(undefined);
    mocked.DeleteTask.mockReset().mockResolvedValue(undefined);
    mocked.ArchiveTask.mockReset().mockResolvedValue(undefined);
    mocked.DuplicateTask.mockReset().mockResolvedValue(new models.Task());
    mocked.MoveTask.mockReset().mockResolvedValue(undefined);
    mocked.SaveAttachment.mockReset().mockResolvedValue('/attachments/' + 'a'.repeat(64) + '.webp');
    mocked.GetTaskTimeEntries.mockReset().mockResolvedValue([]);
    mocked.AddTaskTime.mockReset().mockResolvedValue(
      new models.TimeEntry({ id: 1, task_id: 1, seconds: 900 }),
    );
    mocked.PreviewTimerSession.mockReset().mockResolvedValue(
      new models.TimerSessionPreview({ total_ms: 0, total_seconds: 0, days: [] }),
    );
    mocked.SaveTimerSession.mockReset().mockResolvedValue([]);
    mocked.UpdateTaskTime.mockReset().mockResolvedValue(undefined);
    mocked.DeleteTaskTime.mockReset().mockResolvedValue(undefined);
    resetTimerState();
  });

  it('muestra las columnas, las tareas y el estado vacío de una columna', async () => {
    boardData = {
      1: { tasks: [makeTask(1, 'Tarea 1', 1), makeTask(2, 'Tarea 2', 1)], total: 2 },
      2: { tasks: [], total: 0 },
    };
    render(Tablero);

    expect(await screen.findByRole('heading', { name: 'Pendiente' })).toBeTruthy();
    expect(screen.getByRole('heading', { name: 'Hecho' })).toBeTruthy();
    expect(screen.getByText('Tarea 1')).toBeTruthy();
    expect(screen.getByText('Tarea 2')).toBeTruthy();
    expect(screen.getByText('Arrastrá tareas aquí')).toBeTruthy();
    expect(mocked.GetBoardTasks).toHaveBeenCalledTimes(2);
    expect(mocked.GetBoardTasks.mock.calls[0][0].columns).toEqual([1]);
    expect(mocked.GetBoardTasks.mock.calls[1][0].columns).toEqual([2]);
  });

  it('filtra por asignado y por sin asignar', async () => {
    mocked.GetAssignees.mockResolvedValue(['CODEX-1']);
    boardData = { 1: { tasks: [], total: 0 }, 2: { tasks: [], total: 0 } };
    render(Tablero);
    await screen.findByRole('heading', { name: 'Pendiente' });

    const select = screen.getByLabelText('Asignado a') as HTMLSelectElement;
    await fireEvent.change(select, { target: { value: 'CODEX-1' } });
    await waitFor(() => {
      const last = mocked.GetBoardTasks.mock.calls.at(-1)?.[0];
      expect(last?.assignee).toBe('CODEX-1');
      expect(last?.unassigned).toBe(false);
    });

    await fireEvent.change(select, { target: { value: '__unassigned__' } });
    await waitFor(() => {
      const last = mocked.GetBoardTasks.mock.calls.at(-1)?.[0];
      expect(last?.unassigned).toBe(true);
      expect(last?.assignee).toBe('');
    });
  });

  it('muestra el mensaje de tablero sin columnas', async () => {
    mocked.GetColumns.mockResolvedValue([]);
    render(Tablero);

    expect(await screen.findByText('No hay columnas. Creá una en Config → Columnas.')).toBeTruthy();
  });

  it('oculta y vuelve a mostrar columnas, incluido el estado de todas ocultas', async () => {
    boardData = { 1: { tasks: [], total: 0 }, 2: { tasks: [], total: 0 } };
    render(Tablero);
    await screen.findByRole('heading', { name: 'Pendiente' });

    const hideButtons = screen.getAllByLabelText('Ocultar columna');
    await fireEvent.click(hideButtons[0]);
    await fireEvent.click(hideButtons[1]);

    expect(
      await screen.findByText(
        'Todas las columnas están ocultas. Mostralas desde la barra inferior.',
      ),
    ).toBeTruthy();
    expect(screen.getByText('Columnas ocultas:')).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Hecho' }));
    await waitFor(() =>
      expect(
        screen.queryByText('Todas las columnas están ocultas. Mostralas desde la barra inferior.'),
      ).toBeNull(),
    );
  });

  it('cambia el orden de una columna desde su menú', async () => {
    boardData = { 1: { tasks: [], total: 0 } };
    render(Tablero);
    await screen.findByRole('heading', { name: 'Pendiente' });

    await fireEvent.click(screen.getByLabelText('Ordenar Pendiente'));
    await fireEvent.click(await screen.findByRole('menuitemradio', { name: 'Más recientes' }));

    await waitFor(() => {
      const columnFilter = mocked.GetBoardTasks.mock.calls
        .map((call) => call[0])
        .filter((filter) => filter.columns?.[0] === 1)
        .at(-1);
      expect(columnFilter?.sort_by).toBe('recent');
    });
  });

  it('pagina cada columna de forma independiente', async () => {
    setPageSize(2);
    boardData = {
      1: {
        tasks: [makeTask(1, 'Tarea 1', 1), makeTask(2, 'Tarea 2', 1), makeTask(3, 'Tarea 3', 1)],
        total: 3,
      },
    };
    render(Tablero);

    expect(await screen.findByText('1-2 de 3')).toBeTruthy();
    await fireEvent.click(screen.getByLabelText('Página siguiente Pendiente'));

    expect(await screen.findByText('3-3 de 3')).toBeTruthy();
    const columnFilter = mocked.GetBoardTasks.mock.calls
      .map((call) => call[0])
      .filter((filter) => filter.columns?.[0] === 1)
      .at(-1);
    expect(columnFilter?.page).toBe(2);
  });

  it('pide confirmación y elimina una tarea', async () => {
    boardData = { 1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 } };
    render(Tablero);
    await screen.findByText('Tarea 1');

    await fireEvent.click(screen.getByLabelText('Menú'));
    await fireEvent.click(await screen.findByRole('button', { name: 'Eliminar' }));

    expect(
      await screen.findByText('¿Eliminar “Tarea 1”? Esta acción no se puede deshacer.'),
    ).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Eliminar' }));
    await waitFor(() => expect(mocked.DeleteTask).toHaveBeenCalledWith(1));
  });

  it('archiva y duplica una tarea desde su menú', async () => {
    boardData = { 1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 } };
    render(Tablero);
    await screen.findByText('Tarea 1');

    await fireEvent.click(screen.getByLabelText('Menú'));
    expect(screen.getByText('Archivar').closest('div')?.parentElement).toBe(document.body);
    await fireEvent.click(await screen.findByRole('button', { name: 'Archivar' }));
    await waitFor(() => expect(mocked.ArchiveTask).toHaveBeenCalledWith(1));

    await fireEvent.click(screen.getByLabelText('Menú'));
    await fireEvent.click(await screen.findByRole('button', { name: 'Duplicar' }));
    await waitFor(() => expect(mocked.DuplicateTask).toHaveBeenCalledWith(1));
  });

  it('devuelve una tarea al backlog desde el menú de acciones', async () => {
    boardData = { 1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 } };
    render(Tablero);
    await screen.findByText('Tarea 1');

    await fireEvent.click(screen.getByLabelText('Menú'));
    await fireEvent.click(await screen.findByRole('button', { name: 'Mover a Sin asignar' }));
    await waitFor(() => expect(mocked.MoveTask).toHaveBeenCalledWith(1, null, 0));
  });

  it('abre el modal de tarea al pulsar una tarjeta', async () => {
    boardData = { 1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 } };
    render(Tablero);
    await screen.findByText('Tarea 1');

    await fireEvent.click(screen.getByLabelText('Abrir tarea Tarea 1'));
    expect(await screen.findByRole('dialog')).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Historial' }));
    await waitFor(() => expect(mocked.GetTaskChanges).toHaveBeenCalledWith(1, 50, 0));
  });

  it('mueve una tarea arrastrándola a otra columna', async () => {
    boardData = {
      1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 },
      2: { tasks: [], total: 0 },
    };
    render(Tablero);
    const openButton = await screen.findByLabelText('Abrir tarea Tarea 1');
    const draggable = openButton.closest('[draggable="true"]') as HTMLElement;
    expect(draggable).toBeTruthy();

    const dataTransfer = {
      types: [],
      effectAllowed: '',
      dropEffect: '',
      setData: vi.fn(),
      getData: vi.fn(),
    };
    await fireEvent.dragStart(draggable, { dataTransfer });
    const target = screen.getByRole('heading', { name: 'Hecho' });
    await fireEvent.dragOver(target, { dataTransfer });
    await fireEvent.drop(target, { dataTransfer });

    await waitFor(() => expect(mocked.MoveTask).toHaveBeenCalledWith(1, 2, 0));
  });

  it('usa la posición global de la tarea ancla al soltar en una columna paginada', async () => {
    setPageSize(2);
    const t1 = makeTask(1, 'Tarea 1', 1);
    t1.position = 0;
    const t2 = makeTask(2, 'Tarea 2', 1);
    t2.position = 1;
    const t3 = makeTask(3, 'Tarea 3', 1);
    t3.position = 5;
    const t4 = makeTask(4, 'Tarea 4', 1);
    t4.position = 7;
    boardData = { 1: { tasks: [t1, t2, t3, t4], total: 4 } };
    render(Tablero);
    await screen.findByText('1-2 de 4');
    await fireEvent.click(screen.getByLabelText('Página siguiente Pendiente'));
    expect(await screen.findByText('3-4 de 4')).toBeTruthy();

    const openButton = screen.getByLabelText('Abrir tarea Tarea 3');
    const draggable = openButton.closest('[draggable="true"]') as HTMLElement;
    const dataTransfer = {
      types: [],
      effectAllowed: '',
      dropEffect: '',
      setData: vi.fn(),
      getData: vi.fn(),
    };
    await fireEvent.dragStart(draggable, { dataTransfer });
    const target = screen.getByRole('heading', { name: 'Pendiente' });
    await fireEvent.dragOver(target, { dataTransfer });
    await fireEvent.drop(target, { dataTransfer });

    // The visible index would give (2-1)*2+1 = 3; anchoring on Tarea 4 (position
    // 7) and discounting the dragged task gives its real global position 7.
    await waitFor(() => expect(mocked.MoveTask).toHaveBeenCalledWith(3, 1, 7));
  });

  it('agrega tiempo rápido desde la tarjeta', async () => {
    boardData = { 1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 } };
    render(Tablero);
    await screen.findByText('Tarea 1');

    await fireEvent.click(screen.getByLabelText('Agregar tiempo'));
    const menu = await screen.findByRole('menu');
    expect(menu.parentElement).toBe(document.body);
    expect(screen.getByText(/Formatos válidos/)).toBeTruthy();
    await fireEvent.click(screen.getByRole('menuitem', { name: '+15 min' }));

    await waitFor(() =>
      expect(mocked.AddTaskTime).toHaveBeenCalledWith(1, 900, todayISO(), 'manual'),
    );
  });

  it('recarga los datos en el lugar al recibir un refresh externo y conserva filtros', async () => {
    boardData = { 1: { tasks: [makeTask(1, 'Tarea 1', 1)], total: 1 } };
    const filters = getFilters();
    filters.search = 'Tarea';
    render(Tablero);
    await screen.findByText('Tarea 1');
    const input = screen.getByPlaceholderText('Buscar tareas...') as HTMLInputElement;
    expect(input.value).toBe('Tarea');

    boardData = {
      1: { tasks: [makeTask(1, 'Tarea 1', 1), makeTask(2, 'Tarea nueva', 1)], total: 2 },
    };
    requestRefresh();
    expect(await screen.findByText('Tarea nueva')).toBeTruthy();
    // The view was not remounted: the filter input kept its value.
    expect((screen.getByPlaceholderText('Buscar tareas...') as HTMLInputElement).value).toBe(
      'Tarea',
    );
  });

  it('muestra el error de carga y permite reintentar', async () => {
    mocked.GetColumns.mockRejectedValueOnce(new Error('fallo de carga'));
    render(Tablero);

    expect(await screen.findByText('No se pudo cargar el tablero')).toBeTruthy();
    expect(screen.getByText('fallo de carga')).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Reintentar' }));
    expect(await screen.findByRole('heading', { name: 'Pendiente' })).toBeTruthy();
  });
});
