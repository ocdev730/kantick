import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import RichEditor from './RichEditor.svelte';

const IMAGE_SRC = '/attachments/' + 'a'.repeat(64) + '.webp';

const { uploadEditorImageMock } = vi.hoisted(() => ({
  uploadEditorImageMock: vi.fn(async () => ({
    src: '/attachments/' + 'b'.repeat(64) + '.webp',
    alt: 'subida',
  })),
}));
vi.mock('../services/editorAttachments', () => ({ uploadEditorImage: uploadEditorImageMock }));

afterEach(() => {
  cleanup();
  uploadEditorImageMock.mockClear();
  document.querySelectorAll('[data-image-toolbar]').forEach((element) => element.remove());
});

describe('RichEditor con controller', () => {
  it('muestra la toolbar de formato y refleja el estado de los marks', async () => {
    render(RichEditor, { props: { value: '<p>Hola</p>', id: 'task-description' } });

    const bold = screen.getByLabelText('Negrita') as HTMLButtonElement;
    await waitFor(() => expect(bold.disabled).toBe(false));
    expect(bold.getAttribute('aria-pressed')).toBe('false');
    await fireEvent.click(bold);
    await waitFor(() => expect(bold.getAttribute('aria-pressed')).toBe('true'));
  });

  it('selecciona una imagen de bloque y aplica tamaño, alineación, alt y eliminación', async () => {
    const { container } = render(RichEditor, {
      props: {
        value: `<img class="pm-block-image" src="${IMAGE_SRC}" alt="foto" data-width="100" data-align="center">`,
      },
    });

    await waitFor(() => {
      expect(container.querySelector('img.pm-block-image')).not.toBeNull();
    });
    await fireEvent.click(container.querySelector('img.pm-block-image')!);
    await waitFor(() => expect(document.querySelector('[data-image-toolbar]')).not.toBeNull());

    const toolbar = document.querySelector('[data-image-toolbar]') as HTMLElement;
    await fireEvent.click(toolbar.querySelector('button[aria-label="Ancho 50%"]')!);
    await waitFor(() =>
      expect(container.querySelector('img.pm-block-image')?.getAttribute('data-width')).toBe('50'),
    );

    await fireEvent.click(toolbar.querySelector('button[aria-label="Alinear a la derecha"]')!);
    await waitFor(() =>
      expect(container.querySelector('img.pm-block-image')?.getAttribute('data-align')).toBe(
        'right',
      ),
    );

    const altButton = toolbar.querySelector(
      'button[aria-label="Texto alternativo"]',
    ) as HTMLButtonElement;
    expect(altButton.getAttribute('aria-pressed')).toBe('true');
    await fireEvent.click(altButton);
    await waitFor(() => expect(document.getElementById('image-alt-input')).not.toBeNull());

    const altInput = document.getElementById('image-alt-input') as HTMLInputElement;
    await fireEvent.input(altInput, { target: { value: 'Logo' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Guardar' }));
    await waitFor(() =>
      expect(container.querySelector('img.pm-block-image')?.getAttribute('alt')).toBe('Logo'),
    );

    const refreshedToolbar = document.querySelector('[data-image-toolbar]') as HTMLElement;
    await fireEvent.click(refreshedToolbar.querySelector('button[aria-label="Eliminar imagen"]')!);
    await waitFor(() => expect(container.querySelector('img.pm-block-image')).toBeNull());
  });

  it('arrastrar una imagen la mueve sin duplicarla ni disparar una subida', async () => {
    const { container } = render(RichEditor, {
      props: {
        value: `<p>Hola</p><img class="pm-block-image" src="${IMAGE_SRC}" alt="foto" data-width="50" data-align="center"><p>Fin</p>`,
      },
    });

    await waitFor(() => {
      expect(container.querySelector('img.pm-block-image')).not.toBeNull();
    });

    const editor = container.querySelector('.pm-editor') as HTMLElement;
    const image = editor.querySelector('img.pm-block-image') as HTMLElement;
    const target = editor.querySelectorAll(':scope > p')[1] as HTMLElement;
    const data = new Map<string, string>();
    const dataTransfer = {
      types: [] as string[],
      files: [new File(['x'], 'foto.png', { type: 'image/png' })],
      dropEffect: 'none',
      effectAllowed: 'all',
      setData(type: string, value: string) {
        data.set(type, value);
        if (!this.types.includes(type)) this.types.push(type);
      },
      getData(type: string) {
        return data.get(type) ?? '';
      },
    };
    for (const [type, targetElement] of [
      ['dragstart', image],
      ['dragover', target],
      ['drop', target],
    ] as const) {
      const event = new Event(type, { bubbles: true, cancelable: true });
      Object.assign(event, { dataTransfer, clientY: 0 });
      targetElement.dispatchEvent(event);
    }

    await waitFor(() => {
      const blocks = Array.from(editor.children).map((element) =>
        element.tagName === 'IMG' ? 'IMG' : element.textContent,
      );
      expect(blocks).toEqual(['Hola', 'Fin', 'IMG']);
    });
    expect(editor.querySelectorAll('img.pm-block-image')).toHaveLength(1);
    expect(editor.querySelector('img.pm-block-image')?.getAttribute('data-width')).toBe('50');
    expect(uploadEditorImageMock).not.toHaveBeenCalled();
  });

  it('soltar un archivo de imagen externo lo sube e inserta', async () => {
    const { container } = render(RichEditor, { props: { value: '<p>Hola</p>' } });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());

    const editor = container.querySelector('.pm-editor') as HTMLElement;
    const event = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(event, {
      dataTransfer: {
        types: ['Files'],
        files: [new File(['x'], 'foto.png', { type: 'image/png' })],
      },
    });
    editor.dispatchEvent(event);

    await waitFor(() => expect(uploadEditorImageMock).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(container.querySelector('img.pm-block-image')).not.toBeNull());
  });

  it('en solo lectura renderiza la imagen pero no muestra toolbars', async () => {
    const { container } = render(RichEditor, {
      props: {
        value: `<img class="pm-block-image" src="${IMAGE_SRC}" alt="foto" data-width="50" data-align="right">`,
        readonly: true,
      },
    });

    await waitFor(() => expect(container.querySelector('img.pm-block-image')).not.toBeNull());
    await fireEvent.click(container.querySelector('img.pm-block-image')!);
    expect(screen.queryByLabelText('Negrita')).toBeNull();
    expect(document.querySelector('[data-image-toolbar]')).toBeNull();
    expect(container.querySelector('img.pm-block-image')?.getAttribute('data-align')).toBe('right');
  });
});
