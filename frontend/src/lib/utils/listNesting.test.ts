import { afterEach, describe, expect, it } from 'vitest';
import { createRichEditor } from 'text-rich-editor-ts/controller';
import { TextSelection, collectTextblocks } from 'text-rich-editor-ts';
import { singleListItemToggle } from 'text-rich-editor-ts/plugins/lists';
import { htmlToDocJSON } from './richText';

type Editor = ReturnType<typeof createRichEditor>;
const instances: { editor: Editor; parent: HTMLElement }[] = [];

const NESTED =
  '<ul><li><p>Padre</p><ul><li><p>Hijo 1</p></li><li><p>Hijo 2</p></li></ul></li><li><p>Segundo</p></li></ul>';

function setup(html = NESTED) {
  const parent = document.createElement('div');
  document.body.appendChild(parent);
  const editor = createRichEditor({
    parent,
    docJSON: htmlToDocJSON(html),
  });
  instances.push({ editor, parent });
  return { editor, parent };
}

function blocks(editor: Editor) {
  return collectTextblocks(editor.state.doc.content, 0, []);
}

function selectText(editor: Editor, needle: string, offset = 0) {
  const block = blocks(editor).find((candidate) =>
    editor.state.doc
      .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
      .includes(needle),
  );
  if (!block) throw new Error(`Textblock not found: ${needle}`);
  const selected = new TextSelection(block.contentStart + offset);
  editor.view.dispatch(editor.state.tr.setSelection(selected));
}

function press(editor: Editor, key: string, shiftKey = false) {
  const event = new KeyboardEvent('keydown', {
    key,
    shiftKey,
    bubbles: true,
    cancelable: true,
  });
  editor.view.dom.dispatchEvent(event);
  return event;
}

function dispatchBeforeInput(editor: Editor, inputType: string) {
  const event = new Event('beforeinput', { bubbles: true, cancelable: true });
  Object.defineProperty(event, 'inputType', { value: inputType });
  editor.view.dom.dispatchEvent(event);
  return event;
}

afterEach(() => {
  while (instances.length) {
    const { editor, parent } = instances.pop()!;
    editor.destroy();
    parent.remove();
  }
});

describe('anidamiento de listas', () => {
  it('Tab anida el ítem actual bajo el anterior y lo agrega a la sublista existente', () => {
    const { editor, parent } = setup('<ul><li><p>Padre</p></li><li><p>Hijo</p></li></ul>');
    selectText(editor, 'Hijo');
    const event = press(editor, 'Tab');
    expect(event.defaultPrevented).toBe(true);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(outer.children).toHaveLength(1);
    expect(outer.children[0]!.querySelector(':scope > ul > li')?.textContent).toContain('Hijo');
  });

  it('Tab sobre un hermano de nivel superior lo mueve a la sublista del anterior', () => {
    const { editor, parent } = setup();
    selectText(editor, 'Segundo');
    press(editor, 'Tab');
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(outer.querySelectorAll(':scope > li')).toHaveLength(1);
    const nestedItems = Array.from(outer.querySelectorAll(':scope > li > ul > li')).map((item) =>
      item.textContent?.trim(),
    );
    expect(nestedItems).toEqual(['Hijo 1', 'Hijo 2', 'Segundo']);
  });

  it('Shift+Tab desanida un ítem intermedio al nivel exterior después de su padre', () => {
    const { editor, parent } = setup();
    selectText(editor, 'Hijo 2');
    press(editor, 'Tab', true);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(Array.from(outer.children).map((item) => item.textContent?.trim())).toEqual([
      'PadreHijo 1',
      'Hijo 2',
      'Segundo',
    ]);
  });

  it('Shift+Tab sobre el primer hijo conserva el resto y mueve el cursor al ítem desanidado', () => {
    const { editor, parent } = setup();
    const block = blocks(editor)[1]!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart + 2)));
    press(editor, 'Tab', true);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(Array.from(outer.children).map((item) => item.textContent?.trim())).toEqual([
      'PadreHijo 2',
      'Hijo 1',
      'Segundo',
    ]);
    const headBlock = blocks(editor).find(
      (candidate) =>
        editor.state.selection.head >= candidate.contentStart &&
        editor.state.selection.head <= candidate.contentStart + candidate.contentSize,
    )!;
    expect(
      editor.state.doc.textBetween(
        headBlock.contentStart,
        headBlock.contentStart + headBlock.contentSize,
      ),
    ).toBe('Hijo 1');
  });

  it('Shift+Tab en una lista de nivel superior quita el formato de lista de esa línea', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Uno</p></li><li><p>Dos</p></li><li><p>Tres</p></li></ul>',
    );
    selectText(editor, 'Dos');
    press(editor, 'Tab', true);
    const top = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(top.map((element) => element.tagName)).toEqual(['UL', 'P', 'UL']);
    expect(top[1]!.textContent).toBe('Dos');
  });

  it('Enter dentro de un ítem anidado lo divide en hermanos del mismo nivel', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Uno dos</p></li></ul></li></ul>',
    );
    const block = blocks(editor)[1]!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart + 3)));
    const event = press(editor, 'Enter');
    expect(event.defaultPrevented).toBe(true);
    const nested = parent.querySelectorAll('.pm-editor > ul > li > ul > li');
    expect(Array.from(nested).map((item) => item.textContent?.trim())).toEqual(['Uno', 'dos']);
  });

  it('Enter al final del párrafo padre con hijos crea un hermano sin mover la sublista', () => {
    const { editor, parent } = setup('<ul><li><p>Padre</p><ul><li><p>Hijo</p></li></ul></li></ul>');
    const block = blocks(editor)[0]!;
    editor.view.dispatch(
      editor.state.tr.setSelection(new TextSelection(block.contentStart + block.contentSize)),
    );
    press(editor, 'Enter');
    const outer = parent.querySelectorAll('.pm-editor > ul > li');
    expect(outer).toHaveLength(2);
    expect(outer[0]!.querySelector('ul li')?.textContent?.trim()).toBe('Hijo');
    expect(outer[1]!.textContent?.trim()).toBe('');
  });

  it('Enter en un ítem anidado vacío lo desanida un nivel', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p></p></li></ul></li><li><p>Segundo</p></li></ul>',
    );
    const block = blocks(editor)[1]!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart)));
    press(editor, 'Enter');
    const outer = parent.querySelectorAll('.pm-editor > ul > li');
    expect(outer).toHaveLength(3);
    expect(outer[0]!.querySelector('ul')).toBeNull();
    expect(outer[1]!.textContent?.trim()).toBe('');
  });

  it('Backspace al inicio de un ítem anidado lo une con el hermano anterior', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Uno</p></li><li><p>Dos</p></li></ul></li></ul>',
    );
    const block = blocks(editor).find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .startsWith('Dos'),
    )!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart)));
    dispatchBeforeInput(editor, 'deleteContentBackward');
    const nestedItems = parent.querySelectorAll('.pm-editor > ul > li > ul > li');
    expect(Array.from(nestedItems).map((item) => item.textContent?.trim())).toEqual(['UnoDos']);
  });

  it('Backspace al inicio del primer ítem anidado lo desanida', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Uno</p></li><li><p>Dos</p></li></ul></li></ul>',
    );
    const block = blocks(editor).find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .startsWith('Uno'),
    )!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart)));
    dispatchBeforeInput(editor, 'deleteContentBackward');
    const outerItems = parent.querySelectorAll('.pm-editor > ul > li');
    expect(Array.from(outerItems).map((item) => item.textContent?.trim())).toEqual([
      'PadreDos',
      'Uno',
    ]);
  });

  it('Delete al final de un ítem anidado lo une con el siguiente', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Uno</p></li><li><p>Dos</p></li></ul></li></ul>',
    );
    const block = blocks(editor).find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .startsWith('Uno'),
    )!;
    editor.view.dispatch(
      editor.state.tr.setSelection(new TextSelection(block.contentStart + block.contentSize)),
    );
    dispatchBeforeInput(editor, 'deleteContentForward');
    const nestedItems = parent.querySelectorAll('.pm-editor > ul > li > ul > li');
    expect(Array.from(nestedItems).map((item) => item.textContent?.trim())).toEqual(['UnoDos']);
  });

  it('Tab con varios ítems seleccionados los anida en grupo bajo el anterior', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Uno</p></li><li><p>Dos</p></li><li><p>Tres</p></li></ul>',
    );
    const all = blocks(editor);
    editor.view.dispatch(
      editor.state.tr.setSelection(
        new TextSelection(all[1]!.contentStart, all[2]!.contentStart + all[2]!.contentSize),
      ),
    );
    press(editor, 'Tab');
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(outer.querySelectorAll(':scope > li')).toHaveLength(1);
    const nested = Array.from(outer.querySelectorAll(':scope > li > ul > li')).map((item) =>
      item.textContent?.trim(),
    );
    expect(nested).toEqual(['Dos', 'Tres']);
  });

  it('Shift+Tab con varios ítems anidados seleccionados los desanida en grupo', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Padre</p><ul><li><p>Uno</p></li><li><p>Dos</p></li><li><p>Tres</p></li></ul></li><li><p>Segundo</p></li></ul>',
    );
    const all = blocks(editor);
    const dos = all.find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .startsWith('Dos'),
    )!;
    const tres = all.find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .startsWith('Tres'),
    )!;
    editor.view.dispatch(
      editor.state.tr.setSelection(
        new TextSelection(dos.contentStart, tres.contentStart + tres.contentSize),
      ),
    );
    press(editor, 'Tab', true);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(
      Array.from(outer.querySelectorAll(':scope > li')).map((item) => item.textContent?.trim()),
    ).toEqual(['PadreUno', 'Dos', 'Tres', 'Segundo']);
  });

  it('Shift+Tab con varios ítems de nivel superior los saca de la lista', () => {
    const { editor, parent } = setup(
      '<ul><li><p>Uno</p></li><li><p>Dos</p></li><li><p>Tres</p></li></ul>',
    );
    const all = blocks(editor);
    editor.view.dispatch(
      editor.state.tr.setSelection(
        new TextSelection(all[1]!.contentStart, all[2]!.contentStart + all[2]!.contentSize),
      ),
    );
    press(editor, 'Tab', true);
    const top = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(top.map((element) => element.tagName)).toEqual(['UL', 'P', 'P']);
    expect(top.slice(1).map((element) => element.textContent?.trim())).toEqual(['Dos', 'Tres']);
  });

  it('el estado de toolbar detecta la lista anidada más cercana', () => {
    const { editor } = setup(
      '<ul><li><p>Padre</p><ul class="pm-check-list"><li data-checked="false"><p>Hijo</p></li></ul></li></ul>',
    );
    const hijo = blocks(editor).find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .startsWith('Hijo'),
    )!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(hijo.contentStart)));
    const toolbar = editor.getToolbarState();
    expect(toolbar.listKind).toBe('check');
    expect(toolbar.blockType).toBe('paragraph');
  });

  it('Tab en una lista de un solo ítem lo sangra visualmente y Shift+Tab lo revierte', () => {
    const { editor, parent } = setup('<ul><li><p>Solo</p></li></ul>');
    const block = blocks(editor)[0]!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart)));
    expect(editor.getToolbarState().canIndent).toBe(true);
    const event = press(editor, 'Tab');
    expect(event.defaultPrevented).toBe(true);
    const item = parent.querySelector('.pm-editor > ul > li')!;
    expect(item.getAttribute('data-indent')).toBe('1');
    expect(editor.getHTML()).toContain('data-indent="1"');

    press(editor, 'Tab', true);
    expect(parent.querySelector('.pm-editor > ul > li')!.getAttribute('data-indent')).toBeNull();
    expect(parent.querySelector('.pm-editor > ul')).not.toBeNull();

    press(editor, 'Tab', true);
    expect(parent.querySelector('.pm-editor > ul')).toBeNull();
    expect(parent.querySelector('.pm-editor > p')?.textContent).toBe('Solo');
  });

  it('Tab en una checklist de un solo ítem también aplica la sangría visual', () => {
    const { editor, parent } = setup(
      '<ul class="pm-check-list"><li data-checked="false"><p>Tarea</p></li></ul>',
    );
    const block = blocks(editor)[0]!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart)));
    expect(editor.getToolbarState().canIndent).toBe(true);
    press(editor, 'Tab');
    const item = parent.querySelector('.pm-editor > ul.pm-check-list > li')!;
    expect(item.getAttribute('data-indent')).toBe('1');
    expect(item.getAttribute('data-checked')).toBe('false');
    expect(editor.getHTML()).toContain('data-indent="1"');

    press(editor, 'Tab', true);
    expect(
      parent.querySelector('.pm-editor > ul.pm-check-list > li')!.getAttribute('data-indent'),
    ).toBeNull();
    expect(parent.querySelector('.pm-editor > ul.pm-check-list')).not.toBeNull();
  });

  it('el estado de toolbar refleja si se puede sangrar o desangrar', () => {
    const { editor } = setup('<ul><li><p>Uno</p></li><li><p>Dos</p></li></ul>');
    const all = blocks(editor);
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(all[0]!.contentStart)));
    expect(editor.getToolbarState().canIndent).toBe(true);
    expect(editor.getToolbarState().canOutdent).toBe(true);
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(all[1]!.contentStart)));
    expect(editor.getToolbarState().canIndent).toBe(true);
    expect(editor.getToolbarState().canOutdent).toBe(true);

    const outside = setup('<p>Hola</p>');
    expect(outside.editor.getToolbarState().canIndent).toBe(false);
    expect(outside.editor.getToolbarState().canOutdent).toBe(false);
  });

  it('singleListItemToggle convierte solo el ítem anidado seleccionado', () => {
    const { editor, parent } = setup();
    selectText(editor, 'Hijo 2');
    const tr = singleListItemToggle(editor.state, 'check');
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    const outer = parent.querySelector('.pm-editor > ul')!;
    expect(outer.querySelectorAll(':scope > li')).toHaveLength(2);
    const nestedLists = outer.querySelectorAll(':scope > li > ul');
    expect(nestedLists).toHaveLength(2);
    expect(nestedLists[0]!.querySelector('li')?.textContent?.trim()).toBe('Hijo 1');
    expect(nestedLists[1]!.classList.contains('pm-check-list')).toBe(true);
    expect(nestedLists[1]!.querySelector('li')?.textContent?.trim()).toBe('Hijo 2');
  });
});
