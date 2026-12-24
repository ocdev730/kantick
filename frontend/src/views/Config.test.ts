import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';

const DB_PATH = 'AppData\\Roaming\\KanTick\\app.db';

vi.mock('../../bindings/task-todo/app', () => ({
  GetColumns: vi.fn(async () => []),
  GetCategories: vi.fn(async () => []),
  GetSettings: vi.fn(async () => ({})),
  UpdateSetting: vi.fn(async () => undefined),
  GetDatabasePath: vi.fn(async () => DB_PATH),
  GetAppVersion: vi.fn(async () => '9.9.9'),
  GetBoardTasks: vi.fn(async () => ({ tasks: [], total: 0 })),
  DeleteColumn: vi.fn(async () => undefined),
  GetLicenses: vi.fn(async () => ({
    app: 'MIT License\n\nCopyright (c) 2026 KanTick',
    third_party:
      '# Third-Party Notices\n\n## Go modules linked into the executable\n\n- **Wails v3** — MIT',
  })),
}));

import * as App from '../../bindings/task-todo/app';
import * as models from '../../bindings/task-todo/internal/models';
import Config from './Config.svelte';

describe('Config', () => {
  beforeEach(() => {
    vi.mocked(App.GetDatabasePath).mockClear();
    vi.mocked(App.GetColumns).mockClear();
    vi.mocked(App.GetBoardTasks).mockClear();
    vi.mocked(App.DeleteColumn).mockClear();
    vi.mocked(App.UpdateSetting).mockClear();
  });

  const column = (id: number, name: string) => ({
    id,
    name,
    position: id - 1,
    color: '#3B82F6',
    sort_default: '',
    created_at: '2026-01-01 00:00:00',
  });

  it('muestra la ruta relativa de la base de datos en Preferencias', async () => {
    render(Config);

    await screen.findByText('Columnas'); // default section rendered
    await fireEvent.click(screen.getByText('Preferencias'));
    await waitFor(() => expect(App.GetDatabasePath).toHaveBeenCalled());

    expect(await screen.findByText(DB_PATH)).toBeTruthy();
    expect(screen.getByText('Base de datos')).toBeTruthy();
    expect(screen.queryByText('Versión')).toBeNull();
    expect(screen.queryByText('v9.9.9')).toBeNull();
  });

  it('Preferencias es una sola card con todos los ajustes', async () => {
    render(Config);
    await screen.findByText('Columnas');
    await fireEvent.click(screen.getByText('Preferencias'));
    await screen.findByText(DB_PATH);

    // Tab button + card title: a duplicated card would repeat the title.
    expect(screen.getAllByText('Preferencias')).toHaveLength(2);
    expect(screen.getByLabelText('Idioma')).toBeTruthy();
    expect(screen.getByLabelText('Horas por día')).toBeTruthy();
    expect(screen.getByLabelText('Formato de duración')).toBeTruthy();
    expect(screen.getByLabelText('Formato de fecha')).toBeTruthy();
    expect(screen.getByText(DB_PATH)).toBeTruthy();
  });

  it('el modal de categoría ofrece un tablero de iconos', async () => {
    render(Config);
    await screen.findByText('Columnas');
    await fireEvent.click(screen.getByText('Categorías'));
    await fireEvent.click(await screen.findByRole('button', { name: /Nueva categoría/i }));

    expect(screen.getByRole('group', { name: 'Tablero de iconos' })).toBeTruthy();

    // Search filters the board by keywords.
    const search = screen.getByLabelText('Buscar iconos...');
    await fireEvent.input(search, { target: { value: 'rocket' } });
    // Debounced: previous results stay until the query settles.
    expect(screen.getByLabelText('Elegir icono 🐛')).toBeTruthy();
    await waitFor(() => expect(screen.queryByLabelText('Elegir icono 🐛')).toBeNull());
    expect(screen.getByLabelText('Elegir icono 🚀')).toBeTruthy();

    await fireEvent.click(screen.getByLabelText('Elegir icono 🚀'));
    const input = screen.getByLabelText('Emoji personalizado') as HTMLInputElement;
    expect(input.value).toBe('🚀');
  });

  it('avisa cuántas tareas se moverán al eliminar una columna', async () => {
    vi.mocked(App.GetColumns).mockResolvedValueOnce([column(1, 'Pendiente'), column(2, 'Hecho')]);
    vi.mocked(App.GetBoardTasks).mockResolvedValueOnce(
      new models.TaskListResult({ tasks: [], total: 2 }),
    );
    render(Config);

    const deleteButtons = await screen.findAllByLabelText('Eliminar columna');
    await fireEvent.click(deleteButtons[0]);

    expect(
      await screen.findByText(
        '¿Eliminar la columna “Pendiente”? Sus 2 tareas quedarán sin asignar.',
      ),
    ).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Eliminar' }));
    await waitFor(() => expect(App.DeleteColumn).toHaveBeenCalledWith(1));
  });

  it('permite eliminar la última columna aunque esté vacía', async () => {
    vi.mocked(App.GetColumns).mockResolvedValueOnce([column(3, 'Hecho')]);
    vi.mocked(App.GetBoardTasks).mockResolvedValueOnce(
      new models.TaskListResult({ tasks: [], total: 0 }),
    );
    render(Config);

    await fireEvent.click(await screen.findByLabelText('Eliminar columna'));

    expect(await screen.findByText('¿Eliminar la columna “Hecho”? No tiene tareas.')).toBeTruthy();
    await fireEvent.click(screen.getByRole('button', { name: 'Eliminar' }));
    await waitFor(() => expect(App.DeleteColumn).toHaveBeenCalledWith(3));
  });

  it('la pestaña Acerca de muestra la versión y las licencias', async () => {
    render(Config);
    await screen.findByText('Columnas');
    await fireEvent.click(screen.getByText('Acerca de'));

    expect(await screen.findByText('v9.9.9')).toBeTruthy();
    expect(screen.getByText(/MIT License/)).toBeTruthy();
    expect(screen.getByText('Licencias de terceros')).toBeTruthy();
    expect(
      screen.getByText('Versiones de las librerías incluidas en esta distribución.'),
    ).toBeTruthy();
    expect(screen.getByText('Chart.js')).toBeTruthy();
    expect(screen.getByText('4.6.3')).toBeTruthy();
    expect(screen.getByText('github.com/wailsapp/wails/v3')).toBeTruthy();
    expect(screen.getByText('v3.0.0')).toBeTruthy();
    expect(screen.queryByText('Ver todas las dependencias (Go)')).toBeNull();
    expect(screen.queryByText('github.com/bep/debounce')).toBeNull();
    expect(screen.getByText('Ver aviso legal completo')).toBeTruthy();
    expect(screen.getByText('Go modules linked into the executable')).toBeTruthy();
    expect(screen.getByText(/Wails v3 — MIT/)).toBeTruthy();
  });

  it('permite configurar la posición de los toasts', async () => {
    render(Config);
    await screen.findByText('Columnas');
    await fireEvent.click(screen.getByText('Preferencias'));

    const select = (await screen.findByLabelText(
      'Posición de las notificaciones',
    )) as HTMLSelectElement;
    expect(select.value).toBe('bottom-right');

    await fireEvent.change(select, { target: { value: 'top-left' } });
    await waitFor(() =>
      expect(App.UpdateSetting).toHaveBeenCalledWith('toast_position', 'top-left'),
    );
  });

  it('permite elegir el formato de fecha', async () => {
    render(Config);
    await screen.findByText('Columnas');
    await fireEvent.click(screen.getByText('Preferencias'));

    const select = (await screen.findByLabelText('Formato de fecha')) as HTMLSelectElement;
    expect(select.value).toBe('auto');

    await fireEvent.change(select, { target: { value: 'yyyy-MM-dd' } });
    await waitFor(() =>
      expect(App.UpdateSetting).toHaveBeenCalledWith('date_format', 'yyyy-MM-dd'),
    );
  });

  it('la paleta de colores vive en su propia pestaña', async () => {
    render(Config);
    await screen.findByText('Columnas');

    // Preferences no longer holds the palette
    await fireEvent.click(screen.getByText('Preferencias'));
    expect(screen.queryByText('Paleta de colores')).toBeNull();

    await fireEvent.click(screen.getByText('Apariencia'));
    expect(await screen.findByText('Paleta de colores')).toBeTruthy();
    expect(screen.getByText('Tema')).toBeTruthy();
    expect(screen.getByLabelText('Paleta Clásico')).toBeTruthy();
  });
});
