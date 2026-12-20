import { afterEach, describe, expect, it } from 'vitest';
import { createRichEditor } from 'text-rich-editor-ts/controller';
import { TextSelection, collectTextblocks } from 'text-rich-editor-ts';
import { clearFormattingTransaction } from 'text-rich-editor-ts/clearFormatting';
import { htmlToDocJSON } from './richText';

type Editor = ReturnType<typeof createRichEditor>;
const instances: { editor: Editor; parent: HTMLElement }[] = [];

function setup(html: string) {
  const parent = document.createElement('div');
  document.body.appendChild(parent);
  const editor = createRichEditor({ parent, docJSON: htmlToDocJSON(html) });
  instances.push({ editor, parent });
  return { editor, parent };
}

function select(editor: Editor, from: number, to = from) {
  editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(from, to)));
}

function applyClearFormatting(editor: Editor) {
  const tr = clearFormattingTransaction(editor.state);
  expect(tr).not.toBeNull();
  editor.view.dispatch(tr!);
}

afterEach(() => {
  while (instances.length) {
    const { editor, parent } = instances.pop()!;
    editor.destroy();
    parent.remove();
  }
});

describe('clearFormattingTransaction', () => {
  it('quita todos los estilos inline de la selección', () => {
    const { editor, parent } = setup(
      '<p><strong>Uno</strong> <em>dos</em> <a href="https://example.com">tres</a> <code>cuatro</code></p>',
    );
    const block = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    select(editor, block.contentStart, block.contentStart + block.contentSize);
    applyClearFormatting(editor);
    expect(editor.getHTML()).toContain('>Uno dos tres cuatro</p>');
    expect(parent.querySelector('strong, em, a, code')).toBeNull();
  });

  it('conserva los estilos fuera de una selección parcial', () => {
    const { editor } = setup('<p><strong>Uno dos</strong> tres</p>');
    const block = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    select(editor, block.contentStart, block.contentStart + 3);
    applyClearFormatting(editor);
    const html = editor.getHTML();
    expect(html).not.toContain('<strong>Uno');
    expect(html).toContain('<strong> dos</strong>');
    expect(html).toContain('tres');
  });

  it('convierte títulos, citas, código y listas a párrafos', () => {
    const { editor, parent } = setup(
      '<h2>Título</h2><blockquote><p>Cita</p></blockquote><pre><code>const x = 1;</code></pre><ul><li><p>Item</p></li></ul><ol><li><p>Orden</p></li></ol><ul class="pm-check-list"><li data-checked="true"><p>Check</p></li></ul>',
    );
    select(editor, 0, editor.state.doc.content.size);
    applyClearFormatting(editor);

    expect(
      parent.querySelectorAll(
        '.pm-editor > h2, .pm-editor > blockquote, .pm-editor > pre, .pm-editor > ul, .pm-editor > ol',
      ),
    ).toHaveLength(0);
    expect(Array.from(parent.querySelectorAll('.pm-editor > p')).map((p) => p.textContent)).toEqual(
      ['Título', 'Cita', 'const x = 1;', 'Item', 'Orden', 'Check'],
    );
  });

  it('con el cursor colapsado limpia el bloque y los marks almacenados', () => {
    const { editor, parent } = setup('<h2><strong>Título</strong></h2>');
    const block = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    select(editor, block.contentStart + 2);
    applyClearFormatting(editor);
    expect(parent.querySelector('.pm-editor > h2')).toBeNull();
    expect(parent.querySelector('.pm-editor > p')).not.toBeNull();
    expect(editor.state.storedMarks ?? []).toHaveLength(0);
  });

  it('en una selección parcial dentro de una lista anidada conserva la estructura y solo limpia lo seleccionado', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p><strong>Hijo uno</strong> dos</p></li></ul></li></ul>',
    );
    const child = collectTextblocks(editor.state.doc.content, 0, [])[1]!;
    select(editor, child.contentStart, child.contentStart + 4);
    applyClearFormatting(editor);
    expect(parent.querySelector('.pm-editor > ul > li > ul > li')).not.toBeNull();
    const html = editor.getHTML();
    expect(html).not.toContain('<strong>Hijo');
    expect(html).toContain('<strong> uno</strong>');
    expect(html).toContain('dos');
  });

  it('en una selección parcial de un título conserva el tipo de bloque y solo limpia lo seleccionado', () => {
    const { editor, parent } = setup('<h2><strong>Título</strong></h2>');
    const block = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    select(editor, block.contentStart, block.contentStart + 3);
    applyClearFormatting(editor);
    expect(parent.querySelector('.pm-editor > h2')).not.toBeNull();
    const html = editor.getHTML();
    expect(html).not.toContain('<strong>Tít');
    expect(html).toContain('<strong>ulo</strong>');
  });

  it('al seleccionar un ítem completo solo quita la lista de ese ítem y conserva los vecinos', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Uno</p></li><li><p>Dos</p></li><li><p>Tres</p></li></ul>',
    );
    const block = collectTextblocks(editor.state.doc.content, 0, [])[1]!;
    select(editor, block.contentStart, block.contentStart + block.contentSize);
    applyClearFormatting(editor);
    const top = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(top.map((element) => element.tagName)).toEqual(['UL', 'P', 'UL']);
    expect(top[1]!.textContent).toBe('Dos');
  });

  it('al seleccionar parte de una sublista no destruye la estructura exterior', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>',
    );
    const child = collectTextblocks(editor.state.doc.content, 0, [])[1]!;
    select(editor, child.contentStart, child.contentStart + child.contentSize);
    expect(clearFormattingTransaction(editor.state)).toBeNull();
    const outerItems = parent.querySelectorAll('.pm-editor > ul > li');
    expect(outerItems).toHaveLength(2);
    expect(outerItems[0]!.textContent).toContain('Padre');
    expect(outerItems[0]!.querySelectorAll('ul li')).toHaveLength(2);
    expect(outerItems[1]!.textContent).toBe('Segundo');
  });

  it('al seleccionar una sublista completa sus ítems salen como bloques fuera de la lista exterior', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>',
    );
    const all = collectTextblocks(editor.state.doc.content, 0, []);
    select(editor, all[1]!.contentStart, all[2]!.contentStart + all[2]!.contentSize);
    applyClearFormatting(editor);
    const top = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(top.map((element) => element.tagName)).toEqual(['UL', 'P', 'P', 'UL']);
    expect(top.map((element) => element.textContent?.trim())).toEqual([
      'Padre',
      'Hijo 1',
      'Hijo 2',
      'Segundo',
    ]);
    expect(top[0]!.querySelector('ul')).toBeNull();
  });

  it('se revierte con un solo undo', () => {
    const { editor } = setup('<p><strong>Uno</strong></p>');
    const block = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    select(editor, block.contentStart, block.contentStart + block.contentSize);
    applyClearFormatting(editor);
    expect(editor.getHTML()).toContain('>Uno</p>');
    editor.undo();
    expect(editor.getHTML()).toContain('<strong>Uno</strong>');
  });
});
