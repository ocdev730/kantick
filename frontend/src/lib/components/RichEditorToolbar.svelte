<script lang="ts">
  import { EMPTY_TOOLBAR_STATE, type ToolbarState } from 'text-rich-editor-ts/controller';
  import Icon from '../ui/Icon.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import type { IconName } from '../ui/icons';
  import { t } from '../i18n/index.svelte.ts';
  import type { MessageKey } from '../i18n/messages.ts';
  import {
    EMPTY_TOOLBAR_ACTIONS,
    type ToolbarActions,
    type ToolbarListKind,
    type ToolbarMark,
  } from './editorToolbar';

  let {
    toolbarState = null,
    disabled = false,
    centered = false,
    outlines = false,
    roundedTop = false,
    actions = EMPTY_TOOLBAR_ACTIONS,
  }: {
    toolbarState?: ToolbarState | null;
    disabled?: boolean;
    centered?: boolean;
    outlines?: boolean;
    roundedTop?: boolean;
    actions?: ToolbarActions;
  } = $props();

  const ts = $derived(toolbarState ?? EMPTY_TOOLBAR_STATE);
  // Inside a table cell, block-level changes would corrupt the table structure:
  // keep only inline formatting (marks, link, code) and the table button.
  const inTable = $derived(ts.blockType === 'table_cell');

  const blockValue = $derived(
    ts.inBlockquote
      ? 'blockquote'
      : ts.blockType === 'heading'
        ? `h${ts.headingLevel ?? 1}`
        : 'paragraph',
  );

  const markButtons: {
    key: ToolbarMark;
    icon: IconName;
    labelKey: MessageKey;
    shortcut: string;
  }[] = [
    { key: 'strong', icon: 'bold', labelKey: 'editor.bold', shortcut: 'Ctrl+B' },
    { key: 'em', icon: 'italic', labelKey: 'editor.italic', shortcut: 'Ctrl+I' },
    { key: 'code', icon: 'code', labelKey: 'editor.inlineCode', shortcut: 'Ctrl+E' },
  ];

  const listButtons: {
    kind: ToolbarListKind;
    icon: IconName;
    labelKey: MessageKey;
    shortcut: string;
  }[] = [
    {
      kind: 'bullet',
      icon: 'list-bullet',
      labelKey: 'editor.bulletList',
      shortcut: 'Ctrl+Shift+8',
    },
    {
      kind: 'ordered',
      icon: 'list-ordered',
      labelKey: 'editor.numberedList',
      shortcut: 'Ctrl+Shift+7',
    },
    { kind: 'check', icon: 'list-check', labelKey: 'editor.taskList', shortcut: 'Ctrl+Shift+9' },
  ];

  /** Label with shortcut: "Bold (Ctrl+B)". */
  function withShortcut(labelKey: MessageKey, shortcut: string): string {
    return t('editor.withShortcut', { label: t(labelKey), shortcut });
  }

  function preventBlur(e: MouseEvent) {
    e.preventDefault();
  }
</script>

<div
  class="rich-toolbar sticky top-0 z-10 flex w-full flex-wrap items-center gap-1 border-b px-2 py-1.5 {centered
    ? 'justify-center'
    : ''} {roundedTop ? 'rounded-t-md' : ''}"
  style="border-color: var(--border); background: color-mix(in srgb, var(--bg-subtle) 92%, transparent); color: var(--text); backdrop-filter: blur(6px)"
  role="toolbar"
  aria-label={t('editor.toolbar')}
>
  <select
    aria-label={t('editor.paragraphStyle')}
    title={t('editor.paragraphStyle')}
    disabled={disabled || inTable}
    value={blockValue}
    onchange={(e) => actions.onBlock((e.target as HTMLSelectElement).value)}
    class="select select-sm w-auto max-w-[9.5rem]"
  >
    <option value="paragraph">{t('editor.paragraph')}</option>
    <option value="h1">{t('editor.h1')}</option>
    <option value="h2">{t('editor.h2')}</option>
    <option value="h3">{t('editor.h3')}</option>
    <option value="blockquote" disabled={inTable}>{t('editor.quote')}</option>
  </select>

  <span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

  {#each markButtons as b (b.key)}
    <button
      type="button"
      class="icon-btn icon-btn-sm {ts.marks[b.key] ? 'active' : ''}"
      aria-label={t(b.labelKey)}
      title={withShortcut(b.labelKey, b.shortcut)}
      aria-pressed={ts.marks[b.key]}
      {disabled}
      onmousedown={preventBlur}
      onclick={() => actions.onMark(b.key)}
    >
      <Icon name={b.icon} size={16} />
    </button>
  {/each}

  <IconButton
    icon="code-block"
    label={t('editor.codeBlockTitle')}
    title={t('editor.codeBlockTitle')}
    small
    disabled={disabled || inTable}
    onclick={actions.onCodeBlock}
  />

  <button
    type="button"
    class="icon-btn icon-btn-sm {ts.marks.link ? 'active' : ''}"
    aria-label={t('editor.link')}
    title={t('editor.link')}
    aria-pressed={ts.marks.link}
    {disabled}
    onmousedown={preventBlur}
    onclick={actions.onLink}
  >
    <Icon name="link" size={16} />
  </button>

  <span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

  {#each listButtons as l (l.kind)}
    <button
      type="button"
      class="icon-btn icon-btn-sm {ts.listKind === l.kind ? 'active' : ''}"
      aria-label={t(l.labelKey)}
      title={withShortcut(l.labelKey, l.shortcut)}
      aria-pressed={ts.listKind === l.kind}
      disabled={disabled || inTable}
      onmousedown={preventBlur}
      onclick={() => actions.onList(l.kind)}
    >
      <Icon name={l.icon} size={16} />
    </button>
  {/each}

  <button
    type="button"
    class="icon-btn icon-btn-sm"
    aria-label={t('editor.indentList')}
    title={withShortcut('editor.indentList', 'Tab')}
    disabled={disabled || inTable || !ts.canIndent}
    onmousedown={preventBlur}
    onclick={actions.onIndent}
  >
    <Icon name="list-indent" size={16} />
  </button>
  <button
    type="button"
    class="icon-btn icon-btn-sm"
    aria-label={t('editor.outdentList')}
    title={withShortcut('editor.outdentList', 'Shift+Tab')}
    disabled={disabled || inTable || !ts.canOutdent}
    onmousedown={preventBlur}
    onclick={actions.onOutdent}
  >
    <Icon name="list-outdent" size={16} />
  </button>

  <IconButton
    icon="image"
    label={t('editor.image')}
    title={t('editor.image')}
    small
    disabled={disabled || inTable}
    onclick={actions.onImage}
  />

  <IconButton
    icon="table"
    label={t('editor.tableInsert')}
    title={t('editor.tableInsert')}
    small
    {disabled}
    onclick={actions.onTable}
  />

  <span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

  <button
    type="button"
    class="icon-btn icon-btn-sm"
    aria-label={t('editor.undo')}
    title={t('editor.undoHint')}
    {disabled}
    onmousedown={preventBlur}
    onclick={actions.onUndo}
  >
    <Icon name="undo" size={16} />
  </button>
  <button
    type="button"
    class="icon-btn icon-btn-sm"
    aria-label={t('editor.redo')}
    title={t('editor.redoHint')}
    {disabled}
    onmousedown={preventBlur}
    onclick={actions.onRedo}
  >
    <Icon name="redo" size={16} />
  </button>

  <span class="mx-0.5 h-5 w-px" style="background: var(--border)" aria-hidden="true"></span>

  <button
    type="button"
    class="icon-btn icon-btn-sm {outlines ? 'active' : ''}"
    aria-label={t('editor.nodeOutlines')}
    title={t('editor.nodeOutlines')}
    aria-pressed={outlines}
    {disabled}
    onmousedown={preventBlur}
    onclick={actions.onToggleOutlines}
  >
    <Icon name="node-outline" size={16} />
  </button>
</div>
