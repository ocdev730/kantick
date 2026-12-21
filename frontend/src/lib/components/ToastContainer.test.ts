import { afterEach, describe, expect, it } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import ToastContainer from './ToastContainer.svelte';
import { addToast, getToasts, removeToast } from '../stores/toasts.svelte.ts';
import { getSettings } from '../stores/settings.svelte.ts';

function clearToasts() {
  while (getToasts().length > 0) {
    removeToast(getToasts()[0].id);
  }
}

describe('ToastContainer', () => {
  afterEach(() => {
    clearToasts();
    delete getSettings().toast_position;
  });

  it('muestra los toasts abajo a la derecha por defecto', () => {
    addToast('Hola', 'info');
    render(ToastContainer);

    const container = screen.getByRole('alert').parentElement as HTMLElement;
    expect(container.className).toContain('bottom-[5rem]');
    expect(container.className).toContain('right-6');
    expect(screen.getByRole('alert').className).toContain('animate-toast-in');
  });

  it('respeta la posición configurada', () => {
    getSettings().toast_position = 'top-left';
    addToast('Hola', 'info');
    render(ToastContainer);

    const container = screen.getByRole('alert').parentElement as HTMLElement;
    expect(container.className).toContain('top-[5.5rem]');
    expect(container.className).toContain('left-6');
    expect(screen.getByRole('alert').className).toContain('animate-toast-in-top');
  });
});
