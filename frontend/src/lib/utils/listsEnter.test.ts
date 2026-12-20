import { afterEach, describe, expect, it } from 'vitest';
import { createRichEditor } from 'text-rich-editor-ts/controller';
import { collectTextblocks, TextSelection } from 'text-rich-editor-ts';
import { singleListItemToggle } from 'text-rich-editor-ts/plugins/lists';
import { htmlToDocJSON } from './richText';

type Editor = ReturnType<typeof createRichEditor>;
const instances: { editor: Editor; parent: HTMLElement }[] = [];

function setup(html: string) {
  const parent = document.createElement('div');
  document.body.appendChild(parent);
  const editor = createRichEditor({
    parent,
    docJSON: htmlToDocJSON(html),
  });
  instances.push({ editor, parent });
  return { editor, parent };
}

function select(editor: Editor, from: number, to = from) {
  editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(from, to)));
}

function pressEnter(editor: Editor) {
  const event = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true });
  editor.view.dom.dispatchEvent(event);
  return event;
}

function firstTextBlock(editor: Editor) {
  const blocks = collectTextblocks(editor.state.doc.content, 0, []);
  return blocks[0]!;
}

afterEach(() => {
  while (instances.length) {
    const { editor, parent } = instances.pop()!;
    editor.destroy();
    parent.remove();
  }
});

describe('listas en el editor', () => {
  it.each([
    ['bullet', 'UL', false],
    ['ordered', 'OL', false],
    ['check', 'UL', true],
  ] as const)('crea lista %s e inserta una nueva línea partiendo el ítem', (kind, tag, isCheck) => {
    const { editor, parent } = setup('<p>Unodos</p>');
    editor.toggleList(kind);
    const block = firstTextBlock(editor);
    select(editor, block.contentStart + 3);
    const event = pressEnter(editor);

    expect(event.defaultPrevented).toBe(true);
    const list = parent.querySelector('.pm-editor > ul, .pm-editor > ol')!;
    expect(list.tagName).toBe(tag);
    expect(list.classList.contains('pm-check-list')).toBe(isCheck);
    const items = Array.from(list.querySelectorAll('li'));
    expect(items.map((item) => item.textContent)).toEqual(['Uno', 'dos']);
    if (isCheck) {
      expect(items.every((item) => item.getAttribute('data-checked') === 'false')).toBe(true);
    }
  });

  it.each(['bullet', 'ordered', 'check'] as const)(
    'inserta una nueva línea al final de un ítem %s',
    (kind) => {
      const { editor, parent } = setup('<p>Uno</p>');
      editor.toggleList(kind);
      const block = firstTextBlock(editor);
      select(editor, block.contentStart + block.contentSize);
      pressEnter(editor);

      const items = Array.from(parent.querySelectorAll('.pm-editor li'));
      expect(items).toHaveLength(2);
      expect(items[1]!.textContent).toBe('');
      if (kind === 'check') {
        expect(items[1]!.getAttribute('data-checked')).toBe('false');
      }

      // Enter on the empty item exits the list (standard behavior).
      pressEnter(editor);
      expect(parent.querySelectorAll('.pm-editor li')).toHaveLength(1);
    },
  );

  it('mantiene los estilos al partir un ítem y aplica estilos en la nueva línea', () => {
    const { editor, parent } = setup('<p><strong>Uno</strong> dos</p>');
    editor.toggleList('check');
    const block = firstTextBlock(editor);
    select(editor, block.contentStart + 3);
    pressEnter(editor);

    let items = Array.from(parent.querySelectorAll('.pm-editor li'));
    expect(items).toHaveLength(2);
    expect(items[0]!.innerHTML).toContain('<strong>Uno</strong>');
    expect(items[1]!.textContent?.trim()).toBe('dos');

    // Apply italic to the second line.
    const second = collectTextblocks(editor.state.doc.content, 0, [])[1]!;
    select(editor, second.contentStart, second.contentStart + second.contentSize);
    editor.toggleMark('em', null, false);
    expect(parent.querySelectorAll('.pm-editor li')[1]!.innerHTML).toContain('<em>');

    // Splitting the styled line preserves the inline mark.
    const styled = collectTextblocks(editor.state.doc.content, 0, [])[1]!;
    select(editor, styled.contentStart + styled.contentSize);
    pressEnter(editor);
    items = Array.from(parent.querySelectorAll('.pm-editor li'));
    expect(items[1]!.innerHTML).toContain('<em>');
  });

  it('transforma solo una línea de la lista en otro tipo y conserva el resto', () => {
    const { editor, parent } = setup('<p>Uno</p><p>Dos</p><p>Tres</p>');
    select(editor, 1, editor.state.doc.content.size - 1);
    editor.toggleList('bullet');

    const blocks = collectTextblocks(editor.state.doc.content, 0, []);
    select(editor, blocks[1]!.contentStart);
    const convert = singleListItemToggle(editor.state, 'check');
    expect(convert).not.toBeNull();
    editor.view.dispatch(convert!);

    const top = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(top.map((element) => element.tagName)).toEqual(['UL', 'UL', 'UL']);
    expect(top[0]!.querySelectorAll('li')).toHaveLength(1);
    expect(top[0]!.textContent).toBe('Uno');
    expect(top[1]!.classList.contains('pm-check-list')).toBe(true);
    expect(top[1]!.querySelectorAll('li')).toHaveLength(1);
    expect(top[1]!.textContent).toBe('Dos');
    expect(top[2]!.textContent).toBe('Tres');

    // Toggling the active kind off on one line removes only that item.
    const second = collectTextblocks(editor.state.doc.content, 0, [])[1]!;
    select(editor, second.contentStart);
    const unwrap = singleListItemToggle(editor.state, 'check');
    expect(unwrap).not.toBeNull();
    editor.view.dispatch(unwrap!);
    const topAfter = Array.from(parent.querySelectorAll('.pm-editor > *'));
    expect(topAfter.map((element) => element.tagName)).toEqual(['UL', 'P', 'UL']);
    expect(topAfter[1]!.textContent).toBe('Dos');
  });

  it('transforma una lista completa en otra y la deshace con el mismo tipo', () => {
    const { editor, parent } = setup('<p>Uno</p><p>Dos</p>');
    select(editor, 1, editor.state.doc.content.size - 1);
    editor.toggleList('bullet');
    expect(parent.querySelectorAll('.pm-editor > ul > li')).toHaveLength(2);

    const first = firstTextBlock(editor);
    select(editor, first.contentStart);
    editor.toggleList('ordered');
    let list = parent.querySelector('.pm-editor > ol')!;
    expect(list.querySelectorAll('li')).toHaveLength(2);

    editor.toggleList('check');
    list = parent.querySelector('.pm-editor > ul.pm-check-list')!;
    expect(list.querySelectorAll('li[data-checked="false"]')).toHaveLength(2);

    editor.toggleList('bullet');
    list = parent.querySelector('.pm-editor > ul')!;
    expect(list.classList.contains('pm-check-list')).toBe(false);
    expect(list.querySelectorAll('li')).toHaveLength(2);

    // Same kind again unwraps the whole list into paragraphs.
    editor.toggleList('bullet');
    expect(parent.querySelector('.pm-editor > ul')).toBeNull();
    expect(parent.querySelectorAll('.pm-editor > p')).toHaveLength(2);
  });
});
