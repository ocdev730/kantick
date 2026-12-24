import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';

vi.mock('../../../bindings/task-todo/app', () => ({
  ListExportableTasks: vi.fn(),
  ExportTasks: vi.fn(),
}));

import * as AppBindings from '../../../bindings/task-todo/app';
import * as models from '../../../bindings/task-todo/internal/models';
import ExportTasksDialog from './ExportTasksDialog.svelte';
import { setLocale } from '../i18n/index.svelte.ts';
import { getToasts, removeToast } from '../stores/toasts.svelte.ts';

const mocked = vi.mocked(AppBindings);

function makeTasks(count: number): models.TaskSummary[] {
  return Array.from(
    { length: count },
    (_, i) =>
      new models.TaskSummary({ id: i + 1, title: `Tarea ${String(i + 1).padStart(3, '0')}` }),
  );
}

describe('ExportTasksDialog', () => {
  beforeEach(() => {
    setLocale('es');
    while (getToasts().length > 0) removeToast(getToasts()[0].id);
    mocked.ListExportableTasks.mockReset().mockResolvedValue(makeTasks(100));
    mocked.ExportTasks.mockReset();
  });

  it('virtualiza la lista de 100 tareas y mueve filas entre columnas', async () => {
    render(ExportTasksDialog, { open: true });
    await screen.findByText('Tarea 001');

    // Only the visible window is mounted (far fewer than 100 rows).
    const rowsBefore = screen.getAllByRole('button', { name: /^Tarea \d+ #\d+$/ });
    expect(rowsBefore.length).toBeGreaterThan(0);
    expect(rowsBefore.length).toBeLessThan(30);

    // Moving a task removes it from the available list and shows it selected.
    await fireEvent.click(screen.getByRole('button', { name: 'Tarea 001 #1' }));
    expect(await screen.findByText('1 de 100 seleccionadas')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Exportar 1 tarea' })).toBeTruthy();
    const rowsAfter = screen.getAllByRole('button', { name: /^Tarea \d+ #\d+$/ });
    expect(rowsAfter.length).toBeLessThan(30);
  });

  it('muestra solo las 20 recientes y permite expandir a todas', async () => {
    render(ExportTasksDialog, { open: true });
    await screen.findByText('Tarea 001');

    // Collapsed default scope: 20 recent rows out of 100.
    expect(screen.getByRole('button', { name: 'Seleccionar las 20 recientes' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Mostrar todas (100)' })).toBeTruthy();
    expect(screen.getByText('Recientes')).toBeTruthy();
    expect(screen.queryByText('Tarea 021 #21')).toBeNull();

    await fireEvent.click(screen.getByRole('button', { name: 'Mostrar todas (100)' }));
    expect(await screen.findByText('Todas disponibles')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Seleccionar las 100 disponibles' })).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Ver solo recientes' })).toBeTruthy();

    await fireEvent.click(screen.getByRole('button', { name: 'Ver solo recientes' }));
    expect(
      await screen.findByRole('button', { name: 'Seleccionar las 20 recientes' }),
    ).toBeTruthy();
  });

  it('seleccionar las recientes agrega solo ese alcance', async () => {
    render(ExportTasksDialog, { open: true });
    await screen.findByText('Tarea 001');

    await fireEvent.click(screen.getByRole('button', { name: 'Seleccionar las 20 recientes' }));
    expect(await screen.findByText('20 de 100 seleccionadas')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Exportar 20 tareas' })).toBeTruthy();
    // Remaining 80 are still collapsed to their 20 most recent.
    expect(screen.getByRole('button', { name: 'Seleccionar las 20 recientes' })).toBeTruthy();
    expect(screen.getByText('de 80')).toBeTruthy();
  });

  it('busca sobre todas las activas y selecciona solo las coincidencias', async () => {
    render(ExportTasksDialog, { open: true });
    await screen.findByText('Tarea 001');

    const search = screen.getByPlaceholderText('Filtrar tareas...');
    await fireEvent.input(search, { target: { value: '100' } });
    // Debounced: the filter is not applied synchronously.
    expect(screen.queryByRole('button', { name: 'Seleccionar 1 coincidencia' })).toBeNull();
    await waitFor(() => expect(screen.queryByText('Tarea 099 #99')).toBeNull());
    expect(await screen.findByRole('button', { name: 'Tarea 100 #100' })).toBeTruthy();
    expect(screen.getByText('Resultados')).toBeTruthy();

    await fireEvent.click(
      await screen.findByRole('button', { name: 'Seleccionar 1 coincidencia' }),
    );
    expect(await screen.findByText('1 de 100 seleccionadas')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Exportar 1 tarea' })).toBeTruthy();
  });
});
