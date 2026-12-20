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
    const { container } = render(RichEditor, {
      props: { value: '<p>Hola</p>', id: 'task-description' },
    });

    const bold = screen.getByLabelText('Negrita') as HTMLButtonElement;
    await waitFor(() => expect(bold.disabled).toBe(false));
    const editorHost = container.querySelector('.editor-host') as HTMLElement;
    expect(editorHost.className).toContain('max-h-[min(14rem,16vh)]');
    expect(editorHost.className).toContain('overflow-y-auto');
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

  it('muestra la barra flotante del bloque de código con sus acciones', async () => {
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    });
    const { container } = render(RichEditor, {
      props: {
        value:
          '<pre><code class="language-js">function f(){\nconst x=1;\nif(x){\nreturn x;\n}\n}</code></pre>',
      },
    });

    await waitFor(() =>
      expect(container.querySelector('pre')?.getAttribute('data-language')).toBe('js'),
    );
    await waitFor(() => expect(container.querySelector('pre code .shj-syn-kwd')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await waitFor(() => expect(document.querySelector('[data-code-toolbar]')).not.toBeNull());

    const toolbar = document.querySelector('[data-code-toolbar]') as HTMLElement;
    const language = toolbar.querySelector('select') as HTMLSelectElement;
    expect(language.value).toBe('js');

    await fireEvent.click(screen.getByLabelText('Formatear código'));
    await waitFor(() =>
      expect(container.querySelector('pre code')?.textContent).toContain('  const x=1;'),
    );

    await fireEvent.change(language, { target: { value: 'py' } });
    await waitFor(() =>
      expect(container.querySelector('pre')?.getAttribute('data-language')).toBe('py'),
    );

    await fireEvent.click(screen.getByLabelText('Copiar código'));
    await waitFor(() =>
      expect(writeText).toHaveBeenCalledWith(expect.stringContaining('const x=1;')),
    );

    await fireEvent.click(screen.getByLabelText('Convertir en párrafo'));
    await waitFor(() => expect(container.querySelector('pre')).toBeNull());
  });

  it('inserta un bloque de código desde el modal y lo elimina desde la barra flotante', async () => {
    const { container } = render(RichEditor, { props: { value: '<p>Hola</p>' } });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());

    await fireEvent.click(screen.getByLabelText('Insertar bloque de código'));
    await waitFor(() => expect(document.getElementById('code-block-language')).not.toBeNull());
    const language = document.getElementById('code-block-language') as HTMLSelectElement;
    await fireEvent.change(language, { target: { value: 'json' } });
    const codeInput = document.getElementById('code-block-code') as HTMLTextAreaElement;
    await fireEvent.input(codeInput, { target: { value: '{"a":1}' } });
    const preview = screen.getByLabelText('Vista previa');
    expect(preview.textContent).toContain('{"a":1}');
    await fireEvent.click(screen.getByLabelText('Formatear al insertar'));
    await waitFor(() => expect(preview.textContent).toContain('"a": 1'));
    await fireEvent.click(screen.getByRole('button', { name: 'Insertar' }));

    await waitFor(() =>
      expect(container.querySelector('pre')?.getAttribute('data-language')).toBe('json'),
    );
    expect(container.querySelector('pre code')?.textContent).toContain('"a": 1');
    await waitFor(() => expect(document.querySelector('[data-code-toolbar]')).not.toBeNull());

    await fireEvent.click(screen.getByLabelText('Eliminar bloque de código'));
    await waitFor(() => expect(container.querySelector('pre')).toBeNull());
    expect(container.querySelector('.pm-editor')?.textContent).toContain('Hola');
  });

  it('permite arrastrar un bloque de código entre bloques', async () => {
    const { container } = render(RichEditor, {
      props: {
        value: '<pre><code class="language-js">const x = 1;</code></pre><p>Después</p>',
      },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    const handle = await screen.findByLabelText('Arrastrar bloque de código');
    const dataTransfer = {
      setData: vi.fn(),
      effectAllowed: '',
      dropEffect: '',
      types: ['application/x-tr-code-block'],
    };
    const dragStart = new Event('dragstart', { bubbles: true, cancelable: true });
    Object.assign(dragStart, { dataTransfer });
    await fireEvent(handle, dragStart);

    const paragraph = container.querySelector('.pm-editor p') as HTMLElement;
    const drop = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(drop, { clientY: 0, dataTransfer });
    await fireEvent(paragraph, drop);

    await waitFor(() => {
      const blocks = Array.from(container.querySelectorAll('.pm-editor > *'));
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'PRE']);
    });
  });

  it('mueve el bloque de código con las flechas arriba y abajo', async () => {
    const { container } = render(RichEditor, {
      props: {
        value: '<pre><code class="language-js">const x = 1;</code></pre><p>Después</p>',
      },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    const down = await screen.findByLabelText('Mover abajo');
    expect((screen.getByLabelText('Mover arriba') as HTMLButtonElement).disabled).toBe(true);
    await fireEvent.click(down);
    await waitFor(() => {
      const blocks = Array.from(container.querySelectorAll('.pm-editor > *'));
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'PRE']);
    });
    await fireEvent.click(screen.getByLabelText('Mover arriba'));
    await waitFor(() => {
      const blocks = Array.from(container.querySelectorAll('.pm-editor > *'));
      expect(blocks.map((element) => element.tagName)).toEqual(['PRE', 'P']);
    });
  });

  it('permite arrastrar una imagen desde la barra flotante', async () => {
    const { container } = render(RichEditor, {
      props: {
        value: `<img class="pm-block-image" src="${IMAGE_SRC}" alt="foto"><p>Fin</p>`,
      },
    });
    await waitFor(() => expect(container.querySelector('img.pm-block-image')).not.toBeNull());
    await fireEvent.click(container.querySelector('img.pm-block-image')!);
    await waitFor(() => expect(document.querySelector('[data-image-toolbar]')).not.toBeNull());
    const handle = screen.getByLabelText('Arrastrar imagen');
    const dataTransfer = {
      setData: vi.fn(),
      effectAllowed: '',
      dropEffect: '',
      types: ['application/x-tr-block-image'],
    };
    const dragStart = new Event('dragstart', { bubbles: true, cancelable: true });
    Object.assign(dragStart, { dataTransfer });
    await fireEvent(handle, dragStart);

    const paragraph = container.querySelector('.pm-editor p') as HTMLElement;
    const drop = new Event('drop', { bubbles: true, cancelable: true });
    Object.assign(drop, { clientY: 0, dataTransfer });
    await fireEvent(paragraph, drop);

    await waitFor(() => {
      const blocks = Array.from(container.querySelectorAll('.pm-editor > *'));
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'IMG']);
    });
    expect(document.querySelector('[data-image-toolbar]')).not.toBeNull();
  });

  it('muestra botones de sangría con atajos y desindenta la selección', async () => {
    const { container } = render(RichEditor, {
      props: { value: '<ul><li><p>Uno</p></li><li><p>Dos</p></li></ul>' },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const indent = screen.getByLabelText('Aumentar sangría') as HTMLButtonElement;
    const outdent = screen.getByLabelText('Disminuir sangría') as HTMLButtonElement;
    expect(indent.title).toBe('Aumentar sangría (Tab)');
    expect(outdent.title).toBe('Disminuir sangría (Shift+Tab)');
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });
    await waitFor(() => expect(outdent.disabled).toBe(false));
    expect(indent.disabled).toBe(false);
    await fireEvent.click(outdent);
    await waitFor(() => expect(container.querySelectorAll('.pm-editor > ul')).toHaveLength(0));
    expect(container.querySelectorAll('.pm-editor > p')).toHaveLength(2);
  });

  it('sangra una lista de un solo ítem y conserva data-indent al serializar', async () => {
    const { container } = render(RichEditor, {
      props: { value: '<ul><li><p>Solo</p></li></ul>' },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });
    const indent = screen.getByLabelText('Aumentar sangría') as HTMLButtonElement;
    await waitFor(() => expect(indent.disabled).toBe(false));
    await fireEvent.click(indent);
    await waitFor(() =>
      expect(container.querySelector('.pm-editor > ul > li')?.getAttribute('data-indent')).toBe(
        '1',
      ),
    );
    expect((container.querySelector('.pm-editor > ul > li') as HTMLElement).textContent).toBe(
      'Solo',
    );
  });

  it('sangra una checklist de un solo ítem con el botón de la toolbar', async () => {
    const { container } = render(RichEditor, {
      props: { value: '<ul class="pm-check-list"><li data-checked="false"><p>Tarea</p></li></ul>' },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });
    const indent = screen.getByLabelText('Aumentar sangría') as HTMLButtonElement;
    await waitFor(() => expect(indent.disabled).toBe(false));
    await fireEvent.click(indent);
    const item = await waitFor(() => {
      const element = container.querySelector('.pm-editor > ul.pm-check-list > li');
      expect(element?.getAttribute('data-indent')).toBe('1');
      return element as HTMLElement;
    });
    expect(item.getAttribute('data-checked')).toBe('false');
    expect(item.textContent).toBe('Tarea');
  });

  it('muestra el menú contextual con selección y limpia el formato', async () => {
    const { container } = render(RichEditor, {
      props: { value: '<p><strong>Hola</strong> mundo</p>' },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });
    await fireEvent(
      editor,
      new MouseEvent('contextmenu', {
        bubbles: true,
        cancelable: true,
        clientX: 100,
        clientY: 100,
      }),
    );
    await waitFor(() => expect(document.querySelector('[role="menu"]')).not.toBeNull());
    await waitFor(() =>
      expect(document.activeElement).toBe(document.querySelector('[role="menu"]')),
    );
    expect(document.activeElement).not.toBe(screen.getByRole('menuitem', { name: 'Copiar' }));
    await fireEvent.click(screen.getByRole('menuitem', { name: 'Limpiar formato' }));
    await waitFor(() => expect(container.querySelector('strong')).toBeNull());
    expect(container.querySelector('.pm-editor')?.textContent).toContain('Hola mundo');
  });

  it('Escape cierra solo el menú contextual sin cerrar el modal', async () => {
    const { container } = render(RichEditor, { props: { value: '<p>Hola</p>' } });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });
    await fireEvent(
      editor,
      new MouseEvent('contextmenu', {
        bubbles: true,
        cancelable: true,
        clientX: 100,
        clientY: 100,
      }),
    );
    await waitFor(() => expect(document.querySelector('[role="menu"]')).not.toBeNull());
    const menu = document.querySelector('[role="menu"]')!;
    let windowSawEscape = false;
    const listener = (event: KeyboardEvent) => {
      if (event.key === 'Escape') windowSawEscape = true;
    };
    window.addEventListener('keydown', listener);
    menu.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    window.removeEventListener('keydown', listener);
    await waitFor(() => expect(document.querySelector('[role="menu"]')).toBeNull());
    expect(windowSawEscape).toBe(false);
  });

  it('copia y corta la selección desde el menú contextual', async () => {
    const writeText = vi.fn(async () => {});
    Object.defineProperty(navigator, 'clipboard', {
      value: { writeText },
      configurable: true,
    });
    const { container } = render(RichEditor, { props: { value: '<p>Hola mundo</p>' } });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });
    await fireEvent(
      editor,
      new MouseEvent('contextmenu', {
        bubbles: true,
        cancelable: true,
        clientX: 100,
        clientY: 100,
      }),
    );
    await waitFor(() => expect(document.querySelector('[role="menu"]')).not.toBeNull());
    await fireEvent.click(screen.getByRole('menuitem', { name: 'Copiar' }));
    await waitFor(() => expect(writeText).toHaveBeenCalledWith('Hola mundo'));

    await fireEvent(
      editor,
      new MouseEvent('contextmenu', {
        bubbles: true,
        cancelable: true,
        clientX: 100,
        clientY: 100,
      }),
    );
    await waitFor(() => expect(document.querySelector('[role="menu"]')).not.toBeNull());
    await fireEvent.click(screen.getByRole('menuitem', { name: 'Cortar' }));
    await waitFor(() => expect(container.querySelector('.pm-editor')?.textContent).toBe(''));
  });

  it('copia y pega listas anidadas conservando su estructura', async () => {
    const nested =
      '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>';
    const { container } = render(RichEditor, { props: { value: nested } });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const editor = container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    await fireEvent.keyDown(editor, { key: 'a', ctrlKey: true });

    const clipboard: Record<string, string> = {};
    const copyEvent = new Event('copy', { bubbles: true, cancelable: true });
    Object.defineProperty(copyEvent, 'clipboardData', {
      value: {
        setData: (type: string, value: string) => {
          clipboard[type] = value;
        },
      },
    });
    editor.dispatchEvent(copyEvent);
    expect(copyEvent.defaultPrevented).toBe(true);
    expect(clipboard['text/html']).toContain('<ul><li><p>Padre</p><ul><li><p>Hijo 1</p>');
    expect(clipboard['text/plain']).toContain('- Padre');

    const pasteEvent = new Event('paste', { bubbles: true, cancelable: true });
    Object.defineProperty(pasteEvent, 'clipboardData', {
      value: {
        items: [],
        getData: (type: string) => clipboard[type] ?? '',
      },
    });
    editor.dispatchEvent(pasteEvent);
    expect(pasteEvent.defaultPrevented).toBe(true);
    await waitFor(() => expect(container.querySelectorAll('.pm-editor > ul > li')).toHaveLength(2));
    expect(container.querySelectorAll('.pm-editor > ul > li > ul > li')).toHaveLength(2);
  });

  it('alterna el contorno punteado de nodos desde la barra sin cambiar el layout', async () => {
    const { container } = render(RichEditor, {
      props: { value: '<ul><li><p>Uno</p></li></ul>' },
    });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());
    const root = container.querySelector('.rich-editor') as HTMLElement;
    const button = screen.getByLabelText('Mostrar contorno de nodos') as HTMLButtonElement;
    expect(button.getAttribute('aria-pressed')).toBe('false');
    expect(root.classList.contains('show-node-outlines')).toBe(false);

    await fireEvent.click(button);
    expect(button.getAttribute('aria-pressed')).toBe('true');
    expect(root.classList.contains('show-node-outlines')).toBe(true);
    expect(container.querySelector('.pm-editor [data-pm-node]')).not.toBeNull();

    await fireEvent.click(button);
    expect(button.getAttribute('aria-pressed')).toBe('false');
    expect(root.classList.contains('show-node-outlines')).toBe(false);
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
