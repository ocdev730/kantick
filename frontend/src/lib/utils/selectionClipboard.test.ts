import { afterEach, describe, expect, it } from 'vitest';
import { createRichEditor } from 'text-rich-editor-ts/controller';
import { TextSelection, collectTextblocks } from 'text-rich-editor-ts';
import { htmlToDocJSON } from './richText';
import {
  deleteSelectionTransaction,
  selectionClipboardPayload,
} from 'text-rich-editor-ts/clipboard';

type Editor = ReturnType<typeof createRichEditor>;
const instances: { editor: Editor; parent: HTMLElement }[] = [];

const NESTED =
  '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>';

function setup(html = NESTED) {
  const parent = document.createElement('div');
  document.body.appendChild(parent);
  const editor = createRichEditor({ parent, docJSON: htmlToDocJSON(html) });
  instances.push({ editor, parent });
  return { editor, parent };
}

function blocks(editor: Editor) {
  return collectTextblocks(editor.state.doc.content, 0, []);
}

function selectRange(editor: Editor, startText: string, endText: string) {
  const all = blocks(editor);
  const start = all.find((block) =>
    editor.state.doc
      .textBetween(block.contentStart, block.contentStart + block.contentSize)
      .startsWith(startText),
  )!;
  const end = all.find((block) =>
    editor.state.doc
      .textBetween(block.contentStart, block.contentStart + block.contentSize)
      .startsWith(endText),
  )!;
  editor.view.dispatch(
    editor.state.tr.setSelection(
      new TextSelection(start.contentStart, end.contentStart + end.contentSize),
    ),
  );
}

afterEach(() => {
  while (instances.length) {
    const { editor, parent } = instances.pop()!;
    editor.destroy();
    parent.remove();
  }
});

describe('portapapeles de selección', () => {
  it('copia una lista anidada completa conservando su estructura', () => {
    const { editor } = setup();
    const all = blocks(editor);
    selectRange(editor, 'Padre', 'Segundo');
    const payload = selectionClipboardPayload(editor.state);
    expect(payload.html).toBe(
      '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>',
    );
    expect(payload.plainText).toContain('- Padre');
    expect(payload.plainText).toContain('  - Hijo 1');
    expect(payload.plainText).toContain('- Segundo');
    expect(all).toHaveLength(4);
  });

  it('copia solo los ítems anidados seleccionados sin incluir el padre', () => {
    const { editor } = setup();
    selectRange(editor, 'Hijo 1', 'Hijo 2');
    const payload = selectionClipboardPayload(editor.state);
    expect(payload.html).toBe('<ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul>');
    expect(payload.plainText).not.toContain('Padre');
    expect(payload.plainText).not.toContain('Segundo');
  });

  it('copia una combinación de nivel exterior y anidado sin ítems no seleccionados', () => {
    const { editor } = setup();
    selectRange(editor, 'Hijo 1', 'Segundo');
    const payload = selectionClipboardPayload(editor.state);
    expect(payload.html).toBe(
      '<ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li><li><p>Segundo</p></li></ul>',
    );
    expect(payload.plainText).not.toContain('Padre');
  });

  it('copia una combinación parcial del padre y un hijo sin arrastrar el resto', () => {
    const { editor } = setup();
    selectRange(editor, 'Padre', 'Hijo 2');
    // Hijo 2 starts after Hijo 1, so selecting Padre..Hijo 2 includes both
    // nested children while still excluding Segundo.
    const payload = selectionClipboardPayload(editor.state);
    expect(payload.html).toBe(
      '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li></ul>',
    );
    expect(payload.plainText).not.toContain('Segundo');
  });

  it('copiar solo un sublista ordenada conserva su tipo y su start', () => {
    const { editor } = setup(
      '<ul><li><p>Padre</p><ol start="3"><li><p>Tres</p></li><li><p>Cuatro</p></li></ol></li></ul>',
    );
    selectRange(editor, 'Tres', 'Cuatro');
    const payload = selectionClipboardPayload(editor.state);
    expect(payload.html).toBe('<ol start="3"><li><p>Tres</p></li><li><p>Cuatro</p></li></ol>');
  });

  it('cortar los ítems anidados elimina la sublista vacía y conserva el resto', () => {
    const { editor, parent } = setup();
    selectRange(editor, 'Hijo 1', 'Hijo 2');
    const tr = deleteSelectionTransaction(editor.state);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(outer.querySelectorAll(':scope > li')).toHaveLength(2);
    expect(outer.querySelector(':scope > li > ul')).toBeNull();
    expect(outer.children[0]!.textContent?.trim()).toBe('Padre');
    expect(outer.children[1]!.textContent?.trim()).toBe('Segundo');
  });

  it('cortar toda la lista deja un párrafo vacío válido', () => {
    const { editor, parent } = setup();
    selectRange(editor, 'Padre', 'Segundo');
    const tr = deleteSelectionTransaction(editor.state);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    expect(parent.querySelector('.pm-editor ul')).toBeNull();
    expect(parent.querySelectorAll('.pm-editor > p')).toHaveLength(1);
    expect(parent.querySelector('.pm-editor')?.textContent).toBe('');
  });
});
