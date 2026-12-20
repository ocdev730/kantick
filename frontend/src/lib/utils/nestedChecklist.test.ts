import { afterEach, describe, expect, it } from 'vitest';
import { createRichEditor } from 'text-rich-editor-ts/controller';
import { TextSelection, collectTextblocks } from 'text-rich-editor-ts';
import { toggleCheckItem } from 'text-rich-editor-ts/plugins/lists';
import { htmlToDocJSON } from './richText';

type Editor = ReturnType<typeof createRichEditor>;
const instances: { editor: Editor; parent: HTMLElement }[] = [];

const NESTED_CHECK =
  '<ul><li><p>Padre</p><ul class="pm-check-list"><li data-checked="false"><p>Hijo</p></li></ul></li></ul>';

function setup(html = NESTED_CHECK) {
  const parent = document.createElement('div');
  document.body.appendChild(parent);
  const editor = createRichEditor({
    parent,
    docJSON: htmlToDocJSON(html),
  });
  instances.push({ editor, parent });
  return { editor, parent };
}

afterEach(() => {
  while (instances.length) {
    const { editor, parent } = instances.pop()!;
    editor.destroy();
    parent.remove();
  }
});

describe('checklist anidada', () => {
  it('toggleCheckItem cambia checked en un ítem anidado', () => {
    const { editor, parent } = setup();
    const block = collectTextblocks(editor.state.doc.content, 0, []).find((candidate) =>
      editor.state.doc
        .textBetween(candidate.contentStart, candidate.contentStart + candidate.contentSize)
        .includes('Hijo'),
    )!;
    editor.view.dispatch(editor.state.tr.setSelection(new TextSelection(block.contentStart)));
    let tr = null;
    expect(
      toggleCheckItem()(editor.state, (transaction) => {
        tr = transaction;
      }),
    ).toBe(true);
    expect(tr).not.toBeNull();
    editor.view.dispatch(tr!);
    expect(parent.querySelector('li[data-checked]')?.getAttribute('data-checked')).toBe('true');
  });

  it('el clic en la casilla de un ítem anidado lo marca y no lo desmarca por doble manejo', () => {
    const { parent } = setup();
    const li = parent.querySelector('li[data-checked]') as HTMLElement;
    li.dispatchEvent(
      new MouseEvent('mousedown', { bubbles: true, cancelable: true, clientX: 5, clientY: 5 }),
    );
    li.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
    expect(parent.querySelector('li[data-checked]')?.getAttribute('data-checked')).toBe('true');
  });

  it('el clic fuera de la zona de la casilla no cambia checked', () => {
    const { parent } = setup();
    const li = parent.querySelector('li[data-checked]') as HTMLElement;
    li.dispatchEvent(
      new MouseEvent('mousedown', { bubbles: true, cancelable: true, clientX: 80, clientY: 5 }),
    );
    li.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }));
    expect(parent.querySelector('li[data-checked]')?.getAttribute('data-checked')).toBe('false');
  });
});
