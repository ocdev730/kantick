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

  it('pega una tabla en un párrafo vacío y conserva los párrafos de borde', () => {
    const { editor, parent } = setup('<p></p>');
    selectCollapsed(editor, '');
    const html =
      '<table><tbody><tr><th>H1</th><th>H2</th></tr><tr><td>A</td><td>B</td></tr></tbody></table>';
    const blocks = parseClipboardBlocks(html, editor.state.schema);
    expect(blocks).toHaveLength(1);
    expect(blocks[0]?.type.name).toBe('table');
    const tr = pasteBlocksTransaction(editor.state, blocks);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const children = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(children.map((element) => element.tagName)).toEqual(['P', 'TABLE', 'P']);
    const table = parent.querySelector('.pm-editor table.pm-table')!;
    expect(table.querySelectorAll('tr')).toHaveLength(2);
    expect(table.querySelectorAll('th')).toHaveLength(2);
    expect(table.querySelectorAll('td')).toHaveLength(2);
  });

  it('pega una tabla en el medio de un párrafo', () => {
    const { editor, parent } = setup('<p>Hola mundo</p>');
    selectCollapsed(editor, 'Hola', 3);
    const blocks = parseClipboardBlocks('<table><tr><td>X</td></tr></table>', editor.state.schema);
    const tr = pasteBlocksTransaction(editor.state, blocks);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const children = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(children.map((element) => element.tagName)).toEqual(['P', 'TABLE', 'P']);
    const paragraphs = parent.querySelectorAll('.pm-editor > p');
    expect(paragraphs[0]?.textContent).toBe('Hol');
    expect(paragraphs[1]?.textContent).toBe('a mundo');
    expect(parent.querySelector('.pm-editor table.pm-table')?.textContent).toBe('X');
  });

  it('pega una tabla dentro de una celda sin anidar tablas', () => {
    const { editor, parent } = setup(
      '<table data-pm-type="table"><tbody><tr data-pm-type="table_row"><td data-pm-type="table_cell">A</td></tr></tbody></table>',
    );
    selectCollapsed(editor, 'A', 0);
    const blocks = parseClipboardBlocks('<table><tr><td>B</td></tr></table>', editor.state.schema);
    const tr = pasteBlocksTransaction(editor.state, blocks);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    expect(parent.querySelectorAll('.pm-editor table')).toHaveLength(1);
    const cell = parent.querySelector('.pm-editor table td');
    expect(cell?.textContent).toBe('BA');
  });

  it('copia una tabla completa como HTML de tabla válido y texto con tabs', () => {
    const { editor } = setup(
      '<table class="pm-table" data-width="50" data-align="center" data-pm-type="table"><tbody>' +
        '<tr data-pm-type="table_row"><th data-pm-type="table_cell">H</th><th data-pm-type="table_cell">B</th></tr>' +
        '<tr data-pm-type="table_row"><td data-pm-type="table_cell">C</td><td data-pm-type="table_cell">D</td></tr>' +
        '</tbody></table>',
    );
    editor.view.dispatch(
      editor.state.tr.setSelection(new TextSelection(0, editor.state.doc.content.size)),
    );
    const payload = editor.getSelectionClipboard();
    expect(payload.html).toContain('<table class="pm-table" data-width="50" data-align="center">');
    expect(payload.html).toContain('<tbody><tr><th>H</th><th>B</th></tr>');
    expect(payload.html).toContain('<tr><td>C</td><td>D</td></tr></tbody></table>');
    expect(payload.plainText).toBe('H\tB\nC\tD');
  });

  it('borra el texto de una celda sin invalizar la tabla', () => {
    const { editor, parent } = setup(
      '<table data-pm-type="table"><tbody><tr data-pm-type="table_row"><td data-pm-type="table_cell">A</td><td data-pm-type="table_cell">B</td></tr></tbody></table>',
    );
    const first = collectTextblocks(editor.state.doc.content, 0, [])[0]!;
    editor.view.dispatch(
      editor.state.tr.setSelection(
        new TextSelection(first.contentStart, first.contentStart + first.contentSize),
      ),
    );
    editor.deleteSelection(false);
    expect(parent.querySelectorAll('.pm-editor table')).toHaveLength(1);
    expect(parent.querySelectorAll('.pm-editor table td')).toHaveLength(2);
    expect(parent.querySelector('.pm-editor table td')?.textContent).toBe('');
  });
});
