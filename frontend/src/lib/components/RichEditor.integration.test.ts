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
      expect(blocks).toEqual(['Hola', 'Fin', 'IMG', '']);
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
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'PRE', 'P']);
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
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'PRE', 'P']);
    });
    await fireEvent.click(screen.getByLabelText('Mover arriba'));
    await waitFor(() => {
      const blocks = Array.from(container.querySelectorAll('.pm-editor > *'));
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'PRE', 'P', 'P']);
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
      expect(blocks.map((element) => element.tagName)).toEqual(['P', 'IMG', 'P']);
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

  const TABLE_VALUE =
    '<table class="pm-table" data-width="100" data-align="left" data-pm-type="table">' +
    '<tbody>' +
    '<tr data-pm-type="table_row">' +
    '<td data-pm-type="table_cell">A</td><td data-pm-type="table_cell">B</td>' +
    '</tr>' +
    '<tr data-pm-type="table_row">' +
    '<td data-pm-type="table_cell">C</td><td data-pm-type="table_cell">D</td>' +
    '</tr>' +
    '</tbody></table>';

  async function mountFocused(value: string, readonly = false) {
    const rendered = render(RichEditor, { props: { value, readonly } });
    await waitFor(() => expect(rendered.container.querySelector('.pm-editor')).not.toBeNull());
    const editor = rendered.container.querySelector('.pm-editor') as HTMLElement;
    editor.focus();
    await fireEvent.focus(editor);
    return rendered;
  }

  const tableToolbar = () => document.querySelector('[data-table-toolbar]') as HTMLElement | null;

  it('inserta una tabla desde el diálogo y muestra su barra flotante', async () => {
    const { container } = render(RichEditor, { props: { value: '<p>Hola</p>' } });
    await waitFor(() => expect(container.querySelector('.pm-editor')).not.toBeNull());

    await fireEvent.click(screen.getByLabelText('Insertar tabla'));
    await waitFor(() => expect(document.getElementById('table-dialog-rows')).not.toBeNull());
    const rows = document.getElementById('table-dialog-rows') as HTMLInputElement;
    const cols = document.getElementById('table-dialog-cols') as HTMLInputElement;
    const header = document.getElementById('table-dialog-header') as HTMLInputElement;
    expect(header.checked).toBe(true);
    await fireEvent.input(rows, { target: { value: '2' } });
    await fireEvent.input(cols, { target: { value: '3' } });
    await fireEvent.click(screen.getByRole('button', { name: 'Insertar' }));

    await waitFor(() =>
      expect(container.querySelector('.pm-editor table.pm-table')).not.toBeNull(),
    );
    const table = container.querySelector('.pm-editor table.pm-table') as HTMLElement;
    expect(table.querySelectorAll('tbody > tr')).toHaveLength(2);
    expect(table.querySelectorAll('tbody > tr:first-child th')).toHaveLength(3);
    expect(table.querySelectorAll('tbody > tr:nth-child(2) td')).toHaveLength(3);
    await waitFor(() => expect(tableToolbar()).not.toBeNull());
  });

  it('aplica acciones de tabla desde la barra flotante', async () => {
    const { container } = await mountFocused(TABLE_VALUE);
    await waitFor(() => expect(tableToolbar()).not.toBeNull());

    const menuTriggerFor: Record<string, string> = {
      'Insertar fila arriba': 'Fila',
      'Insertar fila abajo': 'Fila',
      'Eliminar fila': 'Fila',
      'Insertar columna a la izquierda': 'Columna',
      'Insertar columna a la derecha': 'Columna',
      'Eliminar columna': 'Columna',
      'Combinar con la celda derecha': 'Combinar',
      'Combinar con la celda de abajo': 'Combinar',
      'Dividir celda': 'Combinar',
      'Ancho de tabla 25%': 'Ancho de tabla',
      'Ancho de tabla 50%': 'Ancho de tabla',
      'Ancho de tabla 75%': 'Ancho de tabla',
      'Ancho de tabla 100%': 'Ancho de tabla',
      'Alinear tabla a la izquierda': 'Más acciones de tabla',
      'Centrar tabla': 'Más acciones de tabla',
      'Alinear tabla a la derecha': 'Más acciones de tabla',
      'Eliminar tabla': 'Más acciones de tabla',
    };

    const clickTool = async (label: string) => {
      let button = tableToolbar()?.querySelector(
        `button[aria-label="${label}"]`,
      ) as HTMLButtonElement | null;
      if (!button) {
        const trigger = menuTriggerFor[label];
        expect(trigger, `no menu trigger mapped for ${label}`).toBeTruthy();
        const triggerButton = tableToolbar()?.querySelector(
          `button[aria-label="${trigger}"]`,
        ) as HTMLButtonElement | null;
        expect(triggerButton, `missing toolbar menu ${trigger}`).not.toBeNull();
        await fireEvent.click(triggerButton!);
        button = tableToolbar()?.querySelector(
          `button[aria-label="${label}"]`,
        ) as HTMLButtonElement | null;
      }
      expect(button, `missing toolbar button ${label}`).not.toBeNull();
      await fireEvent.click(button!);
    };

    // Active cell is A (row 0, col 0).
    await clickTool('Insertar fila abajo');
    await waitFor(() => expect(container.querySelectorAll('.pm-editor table tr')).toHaveLength(3));
    await clickTool('Insertar columna a la derecha');
    await waitFor(() =>
      expect(container.querySelectorAll('.pm-editor table tr:first-child td')).toHaveLength(3),
    );

    // Selection is now in the new cell of the new row (row 1, col 1).
    await clickTool('Fila de cabecera');
    await waitFor(() =>
      expect(container.querySelectorAll('.pm-editor table tr:nth-child(2) th')).toHaveLength(3),
    );

    await clickTool('Centrar celda');
    await waitFor(() =>
      expect(
        container
          .querySelector('.pm-editor table tr:nth-child(2) th:nth-child(2)')
          ?.getAttribute('data-align'),
      ).toBe('center'),
    );

    await clickTool('Ancho de tabla 50%');
    await waitFor(() =>
      expect(container.querySelector('.pm-editor table.pm-table')?.getAttribute('data-width')).toBe(
        '50',
      ),
    );
    await clickTool('Centrar tabla');
    await waitFor(() =>
      expect(container.querySelector('.pm-editor table.pm-table')?.getAttribute('data-align')).toBe(
        'center',
      ),
    );

    await clickTool('Combinar con la celda derecha');
    await waitFor(() =>
      expect(container.querySelectorAll('.pm-editor table tr:nth-child(2) > *')).toHaveLength(2),
    );
    expect(
      container
        .querySelector('.pm-editor table tr:nth-child(2) > *:nth-child(2)')
        ?.getAttribute('colspan'),
    ).toBe('2');

    await clickTool('Dividir celda');
    await waitFor(() =>
      expect(container.querySelectorAll('.pm-editor table tr:nth-child(2) > *')).toHaveLength(3),
    );

    await clickTool('Combinar con la celda de abajo');
    await waitFor(() =>
      expect(
        container
          .querySelector('.pm-editor table tr:nth-child(2) > *:nth-child(2)')
          ?.getAttribute('rowspan'),
      ).toBe('2'),
    );

    await clickTool('Eliminar fila');
    await waitFor(() => expect(container.querySelectorAll('.pm-editor table tr')).toHaveLength(2));
    await clickTool('Eliminar columna');
    await waitFor(() =>
      expect(container.querySelectorAll('.pm-editor table tr:first-child > *')).toHaveLength(2),
    );

    await clickTool('Eliminar tabla');
    await waitFor(() => expect(container.querySelector('.pm-editor table.pm-table')).toBeNull());
    await waitFor(() => expect(tableToolbar()).toBeNull());
  });

  it('mueve la tabla arriba y abajo desde la barra flotante', async () => {
    const { container } = await mountFocused(`${TABLE_VALUE}<p>Fin</p>`);
    await waitFor(() => expect(tableToolbar()).not.toBeNull());

    const clickTool = async (label: string) => {
      const button = tableToolbar()?.querySelector(
        `button[aria-label="${label}"]`,
      ) as HTMLButtonElement | null;
      expect(button, `missing toolbar button ${label}`).not.toBeNull();
      await fireEvent.click(button!);
    };

    await clickTool('Mover tabla abajo');
    await waitFor(() =>
      expect(
        Array.from(container.querySelectorAll('.pm-editor > *')).map((el) => el.tagName),
      ).toEqual(['P', 'TABLE', 'P']),
    );
    await clickTool('Mover tabla arriba');
    await waitFor(() =>
      expect(
        Array.from(container.querySelectorAll('.pm-editor > *')).map((el) => el.tagName),
      ).toEqual(['P', 'TABLE', 'P', 'P']),
    );
  });

  it('en solo lectura renderiza la tabla pero no muestra la barra de tabla', async () => {
    const { container } = await mountFocused(TABLE_VALUE, true);
    expect(container.querySelector('.pm-editor table.pm-table')).not.toBeNull();
    expect(screen.queryByLabelText('Negrita')).toBeNull();
    expect(tableToolbar()).toBeNull();
  });

  it('deshabilita los controles de bloque mientras el cursor está dentro de una tabla', async () => {
    await mountFocused(TABLE_VALUE);
    expect((screen.getByLabelText('Estilo de párrafo') as HTMLSelectElement).disabled).toBe(true);
    expect((screen.getByLabelText('Lista con viñetas') as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByLabelText('Insertar bloque de código') as HTMLButtonElement).disabled).toBe(
      true,
    );
    expect((screen.getByLabelText('Insertar imagen') as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByLabelText('Aumentar sangría') as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByLabelText('Disminuir sangría') as HTMLButtonElement).disabled).toBe(true);
    expect((screen.getByLabelText('Negrita') as HTMLButtonElement).disabled).toBe(false);
    expect((screen.getByLabelText('Insertar tabla') as HTMLButtonElement).disabled).toBe(false);
  });

  it('arrastra la tabla desde su barra para reordenarla a nivel superior', async () => {
    const { container } = await mountFocused(`${TABLE_VALUE}<p>Fin</p>`);
    await waitFor(() => expect(tableToolbar()).not.toBeNull());
    const handle = tableToolbar()?.querySelector('[aria-label="Arrastrar tabla"]') as HTMLElement;
    expect(handle).not.toBeNull();

    const dataTransfer = {
      effectAllowed: '',
      dropEffect: '',
      setData: vi.fn(),
      getData: vi.fn(),
    };
    const dragStart = new Event('dragstart', { bubbles: true, cancelable: true });
    Object.assign(dragStart, { dataTransfer });
    handle.dispatchEvent(dragStart);

    const target = container.querySelector('.pm-editor > p') as HTMLElement;
    for (const type of ['dragover', 'drop']) {
      const event = new Event(type, { bubbles: true, cancelable: true });
      Object.assign(event, { dataTransfer, clientY: 0 });
      target.dispatchEvent(event);
    }

    await waitFor(() =>
      expect(
        Array.from(container.querySelectorAll('.pm-editor > *')).map((el) => el.tagName),
      ).toEqual(['P', 'TABLE', 'P']),
    );
    expect((container.querySelector('.pm-editor table.pm-table') as HTMLElement).textContent).toBe(
      'ABCD',
    );
    expect(tableToolbar()).not.toBeNull();
  });
});
