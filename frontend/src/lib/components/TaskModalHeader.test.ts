import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import TaskModalHeader from './TaskModalHeader.svelte';
import * as models from '../../../bindings/task-todo/internal/models';

const longTitle = 'Un título bastante largo que supera los cuarenta caracteres';

const task = new models.BoardTask({
  id: 1,
  title: longTitle,
  description: '',
  column_id: 1,
  category_id: 1,
  start_date: '2026-12-16',
  end_date: '2026-12-16',
  total_seconds: 7200,
  in_backlog: false,
  archived: false,
});

describe('TaskModalHeader', () => {
  it('shows the task title and wraps it in document mode', () => {
    render(TaskModalHeader, { props: { task, documentMode: true } });
    const heading = document.querySelector('#task-modal-title') as HTMLElement;
    expect(heading).not.toBeNull();
    expect(heading.textContent).toBe(longTitle);
    expect(heading.getAttribute('title')).toBe(longTitle);
    expect(heading.classList.contains('break-words')).toBe(true);
    expect(heading.classList.contains('truncate')).toBe(false);
  });

  it('shows the new task label without a task', () => {
    render(TaskModalHeader, { props: { documentMode: true } });
    expect(document.querySelector('#task-modal-title')?.textContent).toBe('Nueva tarea');
  });

  it('prefers the live title passed by the modal', () => {
    render(TaskModalHeader, { props: { task, taskTitle: 'Título editado en el modal' } });
    const heading = document.querySelector('#task-modal-title') as HTMLElement;
    expect(heading.textContent).toBe('Título editado en el modal');
    expect(heading.getAttribute('title')).toBe('Título editado en el modal');
  });

  it('does not show the edit button in read-only document mode', () => {
    render(TaskModalHeader, { props: { task, documentMode: true, readOnly: true } });
    expect(screen.queryByRole('button', { name: 'Editar' })).toBeNull();
  });

  it('keeps the close button visible in document mode', async () => {
    const onRequestClose = vi.fn();
    render(TaskModalHeader, {
      props: { task, documentMode: true, readOnly: true, onRequestClose },
    });
    const close = screen.getByRole('button', { name: 'Cerrar' });
    expect(close).toBeTruthy();
    await fireEvent.click(close);
    expect(onRequestClose).toHaveBeenCalledTimes(1);
  });

  it('offers the fullscreen toggle in read-only document mode', async () => {
    const onToggleFullscreen = vi.fn();
    render(TaskModalHeader, {
      props: { task, documentMode: true, readOnly: true, onToggleFullscreen },
    });
    const toggle = screen.getByRole('button', { name: 'Salir de pantalla completa' });
    expect(toggle).toBeTruthy();
    await fireEvent.click(toggle);
    expect(onToggleFullscreen).toHaveBeenCalledTimes(1);
  });

  it('truncates the title in compact mode', () => {
    render(TaskModalHeader, { props: { task, documentMode: false } });
    const heading = document.querySelector('#task-modal-title') as HTMLElement;
    expect(heading).not.toBeNull();
    expect(heading.textContent).toBe(longTitle);
    expect(heading.classList.contains('truncate')).toBe(true);
    expect(heading.classList.contains('break-words')).toBe(false);
  });
});
