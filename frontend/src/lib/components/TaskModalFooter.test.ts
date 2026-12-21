import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import TaskModalFooter from './TaskModalFooter.svelte';

describe('TaskModalFooter', () => {
  it('offers only edit on the edit tab in read-only document mode', async () => {
    const onStartEditing = vi.fn();
    render(TaskModalFooter, {
      props: {
        activeTab: 'edit',
        documentMode: true,
        readOnly: true,
        onStartEditing,
      },
    });

    expect(screen.queryByRole('button', { name: 'Cerrar' })).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    expect(onStartEditing).toHaveBeenCalledTimes(1);
  });

  it('offers only edit on other tabs in read-only document mode', async () => {
    const onStartEditing = vi.fn();
    render(TaskModalFooter, {
      props: {
        activeTab: 'history',
        documentMode: true,
        readOnly: true,
        onStartEditing,
      },
    });

    expect(screen.queryByRole('button', { name: 'Cerrar' })).toBeNull();
    await fireEvent.click(screen.getByRole('button', { name: 'Editar' }));
    expect(onStartEditing).toHaveBeenCalledTimes(1);
  });
});
