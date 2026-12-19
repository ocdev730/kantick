import { render, screen, waitFor } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import RichEditor from './RichEditor.svelte';

/**
 * Real mount of the wrapper: jsdom cannot simulate native typing on a
 * `contenteditable`, but it does verify the lifecycle (mount, initial document,
 * accessibility attributes), which is where the bugs lived.
 */
describe('RichEditor', () => {
  it('monta el editor con el HTML guardado', async () => {
    const { container } = render(RichEditor, {
      props: { value: '<p>Hola <strong>mundo</strong></p>', id: 'task-description' },
    });

    await waitFor(() => {
      expect(container.querySelector('.pm-editor')).not.toBeNull();
    });

    const editable = container.querySelector('.pm-editor') as HTMLElement;
    expect(editable.id).toBe('task-description');
    expect(editable.getAttribute('role')).toBe('textbox');
    expect(editable.textContent).toContain('Hola');
    expect(editable.textContent).toContain('mundo');
    expect(editable.querySelector('strong')).not.toBeNull();
  });

  it('acepta una descripción legacy en texto plano', async () => {
    const { container } = render(RichEditor, { props: { value: 'linea uno\nlinea dos' } });

    await waitFor(() => {
      expect(container.querySelector('.pm-editor')?.textContent).toContain('linea uno');
    });
    expect(container.querySelector('.pm-editor')?.textContent).toContain('linea dos');
  });

  it('renderiza imágenes de bloque con tamaño y alineación', async () => {
    const src = '/attachments/' + 'a'.repeat(64) + '.webp';
    const { container } = render(RichEditor, {
      props: {
        value: `<img class="pm-block-image" src="${src}" alt="foto" data-width="50" data-align="right">`,
        readonly: true,
      },
    });

    await waitFor(() => {
      expect(container.querySelector('img.pm-block-image')).not.toBeNull();
    });
    const image = container.querySelector('img.pm-block-image') as HTMLElement;
    expect(image.getAttribute('src')).toBe(src);
    expect(image.getAttribute('data-width')).toBe('50');
    expect(image.getAttribute('data-align')).toBe('right');
  });

  it('aplica el aria-label al elemento editable', async () => {
    const { container } = render(RichEditor, { props: { ariaLabel: 'Descripción' } });

    await waitFor(() => {
      expect(container.querySelector('.pm-editor')).not.toBeNull();
    });
    expect(container.querySelector('.pm-editor')?.getAttribute('aria-label')).toBe('Descripción');
    expect(screen.queryByLabelText('Descripción')).not.toBeNull();
  });

  it('destruye el editor al desmontar el componente', async () => {
    const { container, unmount } = render(RichEditor, { props: { value: '<p>x</p>' } });

    await waitFor(() => {
      expect(container.querySelector('.pm-editor')).not.toBeNull();
    });

    unmount();
    expect(container.querySelector('.pm-editor')).toBeNull();
    expect(document.querySelector('.pm-editor')).toBeNull();
  });
});
