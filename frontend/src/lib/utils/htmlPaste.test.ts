import { afterEach, describe, expect, it } from 'vitest';
import { createRichEditor } from 'text-rich-editor-ts/controller';
import { TextSelection, collectTextblocks } from 'text-rich-editor-ts';
import { htmlToDocJSON } from './richText';
import { parseClipboardBlocks, pasteBlocksTransaction } from 'text-rich-editor-ts/paste';

type Editor = ReturnType<typeof createRichEditor>;
const instances: { editor: Editor; parent: HTMLElement }[] = [];

function setup(html: string) {
  const parent = document.createElement('div');
  document.body.appendChild(parent);
  const editor = createRichEditor({ parent, docJSON: htmlToDocJSON(html) });
  instances.push({ editor, parent });
  return { editor, parent };
}

function selectCollapsed(editor: Editor, needle: string, offset = 0) {
  const block = collectTextblocks(editor.state.doc.content, 0, []).find((candidate) =>
    editor.state.doc
      .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
      .includes(needle),
  );
  if (!block) throw new Error(`No block for ${needle}`);
  editor.view.dispatch(
    editor.state.tr.setSelection(new TextSelection(block.contentStart + offset)),
  );
}

afterEach(() => {
  while (instances.length) {
    const { editor, parent } = instances.pop()!;
    editor.destroy();
    parent.remove();
  }
});

describe('pegar HTML estructurado', () => {
  it('pega una lista anidada completa dentro de un párrafo vacío', () => {
    const { editor, parent } = setup('<p></p>');
    selectCollapsed(editor, '');
    const html =
      '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>';
    const blocks = parseClipboardBlocks(html, editor.state.schema);
    expect(blocks).toHaveLength(1);
    const tr = pasteBlocksTransaction(editor.state, blocks);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const list = parent.querySelector('.pm-editor > ul')!;
    expect(list).not.toBeNull();
    expect(list.querySelectorAll(':scope > li')).toHaveLength(2);
    expect(list.querySelectorAll(':scope > li > ul > li')).toHaveLength(2);
    expect(list.querySelector(':scope > li > p')?.textContent).toBe('Padre');
  });

  it('pega un párrafo con marcas dentro de un párrafo existente en el cursor', () => {
    const { editor, parent } = setup('<p>Hola mundo</p>');
    selectCollapsed(editor, 'Hola', 4);
    const blocks = parseClipboardBlocks('<p><strong> lindo</strong></p>', editor.state.schema);
    const tr = pasteBlocksTransaction(editor.state, blocks);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const p = parent.querySelector('.pm-editor > p')!;
    expect(p.textContent).toBe('Hola lindo mundo');
    expect(p.innerHTML).toContain('<strong> lindo</strong>');
  });

  it('pega una lista anidada dentro de un ítem de lista existente', () => {
    const { editor, parent } = setup('<ul><li><p>Padre</p></li></ul>');
    const block = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    editor.view.dispatch(
      editor.state.tr.setSelection(new TextSelection(block.contentStart + block.contentSize)),
    );
    const blocks = parseClipboardBlocks(
      '<ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul>',
      editor.state.schema,
    );
    const tr = pasteBlocksTransaction(editor.state, blocks);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(outer.querySelectorAll(':scope > li')).toHaveLength(1);
    const nestedItems = outer.querySelectorAll(':scope > li > ul > li');
    expect(Array.from(nestedItems).map((item) => item.textContent?.trim())).toEqual([
      'Hijo 1',
      'Hijo 2',
    ]);
  });

  it('ignora HTML sin contenido real', () => {
    const { editor } = setup('<p>x</p>');
    expect(parseClipboardBlocks('<p></p>', editor.state.schema)).toEqual([]);
    expect(parseClipboardBlocks('<div><br></div>', editor.state.schema)).toEqual([]);
  });
});
