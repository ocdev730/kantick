import { fireEvent, render, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it } from 'vitest';
import TaskEditPanel from './TaskEditPanel.svelte';

let restoreScrollHeight: (() => void) | undefined;

// jsdom has no layout, so scrollHeight is always 0. Simulate one 40px row per
// line to exercise the auto-resize effect, and restore the original descriptor.
function mockScrollHeight() {
  const proto = HTMLTextAreaElement.prototype;
  const original = Object.getOwnPropertyDescriptor(proto, 'scrollHeight');
  Object.defineProperty(proto, 'scrollHeight', {
    configurable: true,
    get() {
      const el = this as unknown as HTMLTextAreaElement;
      return (el.value.split('\n').length || 1) * 40;
    },
  });
  restoreScrollHeight = () => {
    if (original) Object.defineProperty(proto, 'scrollHeight', original);
    else delete (proto as { scrollHeight?: number }).scrollHeight;
  };
}

afterEach(() => {
  restoreScrollHeight?.();
  restoreScrollHeight = undefined;
});

describe('TaskEditPanel', () => {
  it('uses a one-row textarea for the title in document mode', () => {
    const { container } = render(TaskEditPanel, {
      props: { title: 'Título de prueba', documentMode: true },
    });
    const titleInput = container.querySelector('#task-title') as HTMLElement;
    expect(titleInput.tagName).toBe('TEXTAREA');
    expect(titleInput.getAttribute('rows')).toBe('1');
    expect(titleInput.classList.contains('resize-none')).toBe(true);
    expect(titleInput.classList.contains('overflow-hidden')).toBe(true);
    expect(titleInput.classList.contains('break-words')).toBe(true);
  });

  it('uses a compact input for the title outside document mode', () => {
    const { container } = render(TaskEditPanel, {
      props: { title: 'Título de prueba', documentMode: false },
    });
    const titleInput = container.querySelector('#task-title') as HTMLElement;
    expect(titleInput.tagName).toBe('INPUT');
    expect(titleInput.classList.contains('input')).toBe(true);
  });

  it('auto-resizes the title textarea to its content height', async () => {
    mockScrollHeight();
    const { container } = render(TaskEditPanel, {
      props: { title: 'uno', documentMode: true },
    });
    const textarea = container.querySelector('#task-title') as HTMLTextAreaElement;
    await waitFor(() => expect(textarea.style.height).toBe('40px'));

    await fireEvent.input(textarea, { target: { value: 'uno\ndos' } });
    await waitFor(() => expect(textarea.style.height).toBe('80px'));
  });
});
