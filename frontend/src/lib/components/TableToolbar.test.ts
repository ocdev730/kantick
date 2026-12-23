import { cleanup, fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import TableToolbar from './TableToolbar.svelte';

afterEach(cleanup);

function activeTable(overrides: Record<string, unknown> = {}) {
  return {
    table: { attrs: { width: 50, align: 'left' } },
    cell: { attrs: { align: null, header: true } },
    tableIndex: 1,
    tablePathIndex: 0,
    rows: 2,
    cols: 3,
    canMergeRight: true,
    canMergeDown: false,
    canSplit: false,
    ...overrides,
  } as never;
}

function renderToolbar(overrides: Record<string, unknown> = {}) {
  const handlers = {
    onAddRowBefore: vi.fn(),
    onAddRowAfter: vi.fn(),
    onDeleteRow: vi.fn(),
    onAddColumnLeft: vi.fn(),
    onAddColumnRight: vi.fn(),
    onDeleteColumn: vi.fn(),
    onMergeRight: vi.fn(),
    onMergeDown: vi.fn(),
    onSplitCell: vi.fn(),
    onToggleHeaderRow: vi.fn(),
    onCellAlign: vi.fn(),
    onTableWidth: vi.fn(),
    onTableAlign: vi.fn(),
    onMoveUp: vi.fn(),
    onMoveDown: vi.fn(),
    onDelete: vi.fn(),
  };
  const result = render(TableToolbar, {
    props: {
      activeTable: activeTable(),
      canDrag: true,
      canMoveUp: true,
      canMoveDown: false,
      ...handlers,
      ...overrides,
    },
  });
  return { ...result, handlers };
}

describe('TableToolbar (3 niveles de frecuencia)', () => {
  it('muestra solo los controles primarios; las acciones estructurales están en menús', () => {
    renderToolbar();
    // Primarios visibles
    expect(screen.getByLabelText('Arrastrar tabla')).toBeTruthy();
    expect(screen.getByLabelText('Mover tabla arriba')).toBeTruthy();
    expect(screen.getByLabelText('Fila')).toBeTruthy();
    expect(screen.getByLabelText('Columna')).toBeTruthy();
    expect(screen.getByLabelText('Combinar')).toBeTruthy();
    expect(screen.getByLabelText('Fila de cabecera')).toBeTruthy();
    expect(screen.getByLabelText('Centrar celda')).toBeTruthy();
    expect(screen.getByLabelText('Ancho de tabla')).toBeTruthy();
    expect(screen.getByLabelText('Más acciones de tabla')).toBeTruthy();
    // Estructurales ocultas hasta abrir el menú
    expect(screen.queryByLabelText('Insertar fila arriba')).toBeNull();
    expect(screen.queryByLabelText('Insertar columna a la derecha')).toBeNull();
    expect(screen.queryByLabelText('Combinar con la celda derecha')).toBeNull();
    expect(screen.queryByLabelText('Alinear tabla a la izquierda')).toBeNull();
    expect(screen.queryByLabelText('Eliminar tabla')).toBeNull();
    expect(screen.getByLabelText('Ancho de tabla').textContent).toContain('50%');
  });

  it('menú Fila: inserta arriba/abajo y elimina fila, cerrando el menú', async () => {
    const { handlers } = renderToolbar();
    await fireEvent.click(screen.getByLabelText('Fila'));
    await fireEvent.click(screen.getByLabelText('Insertar fila arriba'));
    expect(handlers.onAddRowBefore).toHaveBeenCalledTimes(1);
    expect(screen.queryByLabelText('Insertar fila arriba')).toBeNull();

    await fireEvent.click(screen.getByLabelText('Fila'));
    await fireEvent.click(screen.getByLabelText('Insertar fila abajo'));
    expect(handlers.onAddRowAfter).toHaveBeenCalledTimes(1);

    await fireEvent.click(screen.getByLabelText('Fila'));
    await fireEvent.click(screen.getByLabelText('Eliminar fila'));
    expect(handlers.onDeleteRow).toHaveBeenCalledTimes(1);
  });

  it('menú Columna: inserta izquierda/derecha y elimina columna', async () => {
    const { handlers } = renderToolbar();
    await fireEvent.click(screen.getByLabelText('Columna'));
    await fireEvent.click(screen.getByLabelText('Insertar columna a la izquierda'));
    await fireEvent.click(screen.getByLabelText('Columna'));
    await fireEvent.click(screen.getByLabelText('Insertar columna a la derecha'));
    await fireEvent.click(screen.getByLabelText('Columna'));
    await fireEvent.click(screen.getByLabelText('Eliminar columna'));
    expect(handlers.onAddColumnLeft).toHaveBeenCalledTimes(1);
    expect(handlers.onAddColumnRight).toHaveBeenCalledTimes(1);
    expect(handlers.onDeleteColumn).toHaveBeenCalledTimes(1);
  });

  it('menú Combinar respeta disabled y ejecuta merge/split', async () => {
    const { handlers } = renderToolbar();
    await fireEvent.click(screen.getByLabelText('Combinar'));
    expect(
      (screen.getByLabelText('Combinar con la celda derecha') as HTMLButtonElement).disabled,
    ).toBe(false);
    expect(
      (screen.getByLabelText('Combinar con la celda de abajo') as HTMLButtonElement).disabled,
    ).toBe(true);
    expect((screen.getByLabelText('Dividir celda') as HTMLButtonElement).disabled).toBe(true);
    await fireEvent.click(screen.getByLabelText('Combinar con la celda derecha'));
    expect(handlers.onMergeRight).toHaveBeenCalledTimes(1);
  });

  it('dropdown de ancho muestra opciones, aplica y marca la activa', async () => {
    const { handlers } = renderToolbar();
    await fireEvent.click(screen.getByLabelText('Ancho de tabla'));
    const option75 = screen.getByLabelText('Ancho de tabla 75%');
    expect(option75.getAttribute('aria-pressed')).toBe('false');
    expect(screen.getByLabelText('Ancho de tabla 50%').getAttribute('aria-pressed')).toBe('true');
    await fireEvent.click(option75);
    expect(handlers.onTableWidth).toHaveBeenCalledWith(75);
    expect(screen.queryByLabelText('Ancho de tabla 75%')).toBeNull();
  });

  it('menú ⋯ agrupa alineación de tabla y eliminar tabla', async () => {
    const { handlers } = renderToolbar();
    await fireEvent.click(screen.getByLabelText('Más acciones de tabla'));
    const leftAlign = screen.getByLabelText('Alinear tabla a la izquierda');
    expect(leftAlign.getAttribute('aria-pressed')).toBe('true');
    await fireEvent.click(screen.getByLabelText('Centrar tabla'));
    expect(handlers.onTableAlign).toHaveBeenCalledWith('center');
    await fireEvent.click(screen.getByLabelText('Más acciones de tabla'));
    await fireEvent.click(screen.getByLabelText('Eliminar tabla'));
    expect(handlers.onDelete).toHaveBeenCalledTimes(1);
  });

  it('cierra el menú con Escape', async () => {
    renderToolbar();
    await fireEvent.click(screen.getByLabelText('Fila'));
    expect(screen.getByLabelText('Insertar fila arriba')).toBeTruthy();
    await fireEvent.keyDown(document, { key: 'Escape' });
    expect(screen.queryByLabelText('Insertar fila arriba')).toBeNull();
  });
});
