import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import DatePicker from './DatePicker.svelte';
import { todayISO } from '../utils/dates';

describe('DatePicker', () => {
  it('shows the formatted value and selects a day from the portaled calendar', async () => {
    const onChange = vi.fn();
    render(DatePicker, {
      props: { ariaLabel: 'Fecha inicio', value: '2026-12-19', onChange },
    });

    const trigger = screen.getByLabelText('Fecha inicio');
    expect(trigger.textContent).toContain('19/12/2026');

    await fireEvent.click(trigger);
    const dialog = await screen.findByRole('dialog', { name: 'Fecha inicio' });
    expect(dialog.parentElement).toBe(document.body);
    expect(screen.getByRole('button', { name: '19/12/2026' }).getAttribute('aria-pressed')).toBe(
      'true',
    );

    await fireEvent.click(screen.getByRole('button', { name: '21/12/2026' }));
    expect(onChange).toHaveBeenCalledWith('2026-12-21');
    expect(screen.queryByRole('dialog')).toBeNull();
    expect(trigger.textContent).toContain('21/12/2026');
  });

  it('supports today and clear shortcuts', async () => {
    const onChange = vi.fn();
    render(DatePicker, { props: { ariaLabel: 'Fecha', value: '', onChange } });

    const trigger = screen.getByLabelText('Fecha');
    await fireEvent.click(trigger);
    await fireEvent.click(await screen.findByRole('button', { name: 'Hoy' }));
    expect(onChange).toHaveBeenLastCalledWith(todayISO());

    await fireEvent.click(trigger);
    await fireEvent.click(await screen.findByRole('button', { name: 'Limpiar' }));
    expect(onChange).toHaveBeenLastCalledWith('');
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('navigates with the keyboard and closes with Escape restoring focus', async () => {
    render(DatePicker, { props: { ariaLabel: 'Fecha', value: '2026-12-19' } });
    const trigger = screen.getByLabelText('Fecha');
    await fireEvent.click(trigger);

    await waitFor(() =>
      expect(document.activeElement?.getAttribute('data-day')).toBe('2026-12-19'),
    );
    await fireEvent.keyDown(document.activeElement!, { key: 'ArrowRight' });
    await waitFor(() =>
      expect(document.activeElement?.getAttribute('data-day')).toBe('2026-12-20'),
    );
    await fireEvent.keyDown(document.activeElement!, { key: 'ArrowDown' });
    await waitFor(() =>
      expect(document.activeElement?.getAttribute('data-day')).toBe('2026-12-27'),
    );
    await fireEvent.keyDown(document.activeElement!, { key: 'PageDown' });
    await waitFor(() =>
      expect(document.activeElement?.getAttribute('data-day')).toBe('2027-01-27'),
    );

    await fireEvent.keyDown(document.activeElement!, { key: 'Escape' });
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => expect(document.activeElement).toBe(trigger));
  });

  it('disables days outside min and max and closes on outside pointer down', async () => {
    render(DatePicker, {
      props: {
        ariaLabel: 'Fecha',
        value: '2026-12-19',
        min: '2026-12-18',
        max: '2026-12-20',
      },
    });
    const trigger = screen.getByLabelText('Fecha');
    await fireEvent.click(trigger);

    expect((screen.getByRole('button', { name: '17/12/2026' }) as HTMLButtonElement).disabled).toBe(
      true,
    );
    expect((screen.getByRole('button', { name: '18/12/2026' }) as HTMLButtonElement).disabled).toBe(
      false,
    );
    expect((screen.getByRole('button', { name: '20/12/2026' }) as HTMLButtonElement).disabled).toBe(
      false,
    );
    expect((screen.getByRole('button', { name: '21/12/2026' }) as HTMLButtonElement).disabled).toBe(
      true,
    );

    await fireEvent.pointerDown(document.body);
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
