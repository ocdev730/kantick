<script lang="ts">
  /**
   * RichEditor — Svelte wrapper around the headless rich text editor.
   *
   * It owns the `EditorView` lifecycle: it mounts it once per instance and
   * destroys it in the effect cleanup. `value` is the serialized and sanitized
   * HTML of the document; the editor is never recreated when it changes.
   */
  import { tick, untrack } from 'svelte';
  import 'text-rich-editor-ts/editor.css';
  import {
    EMPTY_TOOLBAR_STATE,
    type ActiveCodeBlock,
    type ActiveTable,
    type EditorSnapshot,
    type RichEditorController,
    type SelectedImage,
    type ToolbarState,
  } from 'text-rich-editor-ts/controller';
  import {
    getPurifier,
    htmlToDocJSON,
    sanitizeHref,
    sanitizeHtml,
    sanitizeImageSrc,
  } from '../utils/richText';
  import { isImageFile } from '../utils/imageOptimize';
  import { uploadEditorImage } from '../services/editorAttachments';
  import { toastError } from '../stores/toasts.svelte.ts';
  import RichEditorToolbar from './RichEditorToolbar.svelte';
  import ImageDialog from './ImageDialog.svelte';
  import ImageAltDialog from './ImageAltDialog.svelte';
  import ImageToolbar from './ImageToolbar.svelte';
  import LinkDialog from './LinkDialog.svelte';
  import CodeBlockDialog from './CodeBlockDialog.svelte';
  import CodeBlockToolbar from './CodeBlockToolbar.svelte';
  import TableDialog from './TableDialog.svelte';
  import TableToolbar from './TableToolbar.svelte';
  import EditorContextMenu from './EditorContextMenu.svelte';
  import { portal, portalTo } from '../ui/portal';
  import { t } from '../i18n/index.svelte.ts';
  import type { ToolbarActions, ToolbarListKind } from './editorToolbar';

  let {
    value = $bindable(''),
    placeholder = '',
    readonly = false,
    id = '',
    ariaLabel = '',
    variant = 'compact',
    toolbarTarget = undefined,
  }: {
    value?: string;
    placeholder?: string;
    readonly?: boolean;
    id?: string;
    ariaLabel?: string;
    variant?: 'compact' | 'document';
    toolbarTarget?: HTMLElement | null;
  } = $props();

  // Host where `mountEditor` inserts its contenteditable.
  let host: HTMLDivElement | undefined = $state();
  let rootEl: HTMLDivElement | undefined = $state();
  // Minimal reactive signals: the real controller is NOT reactive on purpose.
  let ready = $state(false);
  let viewDom: HTMLDivElement | null = $state(null);
  // When the editor cannot mount, the component degrades to a textarea.
  let failed = $state(false);

  let controller: RichEditorController | null = null;
  // Last version of `value` that came out of the editor. A different `value`
  // means the change comes from outside (another task, a form reset).
  let lastEmitted = '';
  // Value that the mounted editor represents right now. It is compared with
  // `value` to decide whether a remount is needed. The INPUT value is stored
  // (not its canonical serialization) so what the editor already shows is not
  // remounted.
  let syncedValue: string | null = null;
  // Last emitted document: `onChange` runs on every transaction (selection
  // changes too), but we only serialize when the document itself changes.
  let lastDoc: unknown = null;

  // Toolbar dialogs
  let showImageDialog = $state(false);
  let imageDialogMode = $state<'insert' | 'replace'>('insert');
  let imageBusy = $state(false);
  let imageError = $state('');
  let showLinkDialog = $state(false);
  let linkError = $state('');
  let showAltDialog = $state(false);
  let showCodeDialog = $state(false);
  let codeDialogInitialText = $state('');
  let showTableDialog = $state(false);
  let contextMenu = $state<{ x: number; y: number } | null>(null);

  // Floating image toolbar (selected block image)
  let imageToolbarEl = $state<HTMLDivElement | null>(null);
  let imageToolbarPos = $state({ top: 0, left: 0 });

  // Floating code block toolbar
  let codeToolbarEl = $state<HTMLDivElement | null>(null);
  let codeToolbarPos = $state({ top: 0, left: 0 });
  // Floating table toolbar (active table cell)
  let tableToolbarEl = $state<HTMLDivElement | null>(null);
  let tableToolbarPos = $state({ top: 0, left: 0 });
  let editorFocused = $state(false);
  let showNodeOutlines = $state(false);
  let codeCopied = $state(false);
  let copyResetTimer: ReturnType<typeof setTimeout> | undefined;
  type BlockDragType = 'code_block' | 'block_image' | 'table';
  let blockDrag: { index: number; type: BlockDragType } | null = null;

  let toolbarState = $state.raw<ToolbarState>(EMPTY_TOOLBAR_STATE);
  let selectedImage = $state.raw<SelectedImage | null>(null);
  let activeCodeBlock = $state.raw<ActiveCodeBlock | null>(null);
  let activeTable = $state.raw<ActiveTable | null>(null);
  let blockCount = $state(0);
  const isReadOnly = $derived(readonly);
  const toolbarDisabled = $derived(isReadOnly || !ready);
  const codeBlockIndex = $derived(
    activeCodeBlock?.path.length === 1 ? (activeCodeBlock.path[0]?.index ?? null) : null,
  );
  const canMoveCodeUp = $derived(codeBlockIndex !== null && codeBlockIndex > 0);
  const canMoveCodeDown = $derived(codeBlockIndex !== null && codeBlockIndex < blockCount - 1);
  const tableIndex = $derived(
    activeTable && activeTable.tablePathIndex === 0 ? activeTable.tableIndex : null,
  );
  const canMoveTableUp = $derived(tableIndex !== null && tableIndex > 0);
  const canMoveTableDown = $derived(tableIndex !== null && tableIndex < blockCount - 1);
  const showCodeToolbar = $derived(
    Boolean(
      activeCodeBlock &&
      ready &&
      !isReadOnly &&
      !showCodeDialog &&
      !showImageDialog &&
      !showLinkDialog &&
      !showAltDialog &&
      editorFocused,
    ),
  );
  const showTableToolbar = $derived(
    Boolean(
      activeTable &&
      ready &&
      !isReadOnly &&
      !showTableDialog &&
      !showCodeDialog &&
      !showImageDialog &&
      !showLinkDialog &&
      !showAltDialog &&
      editorFocused,
    ),
  );

  // Mounting. The effect depends on `host` and `generation`: when the value
  // comes from outside (another open task, a form reset) the generation is
  // incremented and the editor is remounted with the new document instead of
  // being patched. Remounting leaves intact what `setDoc` could not guarantee:
  // the undo stack and the plugin state start clean, so `Ctrl+Z` can never
  // bring back another task's description.
  let generation = $state(0);
  // Remembers whether the editor had focus, to restore it after a remount.
  let hadFocus = false;
  $effect(() => {
    const element = host;
    // The generation is tracked, not the value: our own changes do not remount.
    void generation;
    if (!element) return;

    let cancelled = false;
    let localController: RichEditorController | null = null;
    const initialValue = untrack(() => value);
    const initialPlaceholder = untrack(() => placeholder);
    const initialDisabled = untrack(() => readonly);

    const applySnapshot = (snapshot: EditorSnapshot) => {
      toolbarState = snapshot.toolbar;
      selectedImage = snapshot.selectedImage;
      activeCodeBlock = snapshot.activeCodeBlock;
      activeTable = snapshot.activeTable;
      blockCount = snapshot.blockCount;
      if (snapshot.state.doc === lastDoc) return;
      lastDoc = snapshot.state.doc;
      const html = sanitizeHtml(localController ? localController.getHTML() : '');
      if (html === lastEmitted) return;
      lastEmitted = html;
      syncedValue = html;
      value = html;
    };

    (async () => {
      try {
        // Without DOMPurify we do not store unsanitized HTML: degrading to
        // plain text is better than persisting unsafe markup.
        if (!getPurifier()) {
          throw new Error('DOMPurify no está disponible en este entorno');
        }
        const [controllerLib, highlightLib] = await Promise.all([
          import('text-rich-editor-ts/controller'),
          import('text-rich-editor-ts/plugins/codeHighlight'),
        ]);
        if (cancelled) return;

        localController = controllerLib.createRichEditor({
          parent: element,
          docJSON: htmlToDocJSON(initialValue),
          editable: !initialDisabled,
          placeholder: initialPlaceholder || t('editor.placeholder'),
          plugins: [highlightLib.codeHighlight()],
          onChange: (snapshot) => {
            if (cancelled) return;
            applySnapshot(snapshot);
          },
        });

        if (cancelled) {
          localController.destroy();
          return;
        }
        controller = localController;
        viewDom = localController.view.dom;
        const initialSnapshot = localController.getSnapshot();
        lastDoc = initialSnapshot.state.doc;
        toolbarState = initialSnapshot.toolbar;
        selectedImage = initialSnapshot.selectedImage;
        activeCodeBlock = initialSnapshot.activeCodeBlock;
        activeTable = initialSnapshot.activeTable;
        blockCount = initialSnapshot.blockCount;
        // What the editor represents is exactly the received `value`, even when
        // its canonical serialization differs (legacy plain-text description,
        // non-canonical HTML): that way the external detector does not remount
        // in a loop.
        syncedValue = initialValue;
        lastEmitted = sanitizeHtml(localController.getHTML());
        ready = true;

        // A remount triggered by an external value must not steal the focus the
        // editor already had (the user was typing in it).
        if (hadFocus) {
          hadFocus = false;
          localController.focus();
        }
      } catch (error) {
        // The modal must not break when the editor cannot mount.
        if (!cancelled) failed = true;
        console.error('RichEditor: no se pudo montar el editor', error);
      }
    })();

    return () => {
      cancelled = true;
      hadFocus = hadFocus || Boolean(localController?.view.hasFocus());
      ready = false;
      viewDom = null;
      controller = null;
      toolbarState = EMPTY_TOOLBAR_STATE;
      selectedImage = null;
      activeCodeBlock = null;
      activeTable = null;
      blockCount = 0;
      lastDoc = null;
      syncedValue = null;
      localController?.destroy();
    };
  });

  // External `value` change (another task, reset): remount the editor.
  $effect(() => {
    const external = value;
    if (!ready) return;
    if (syncedValue !== null && external === syncedValue) return;
    generation += 1;
  });

  // Enable/disable without unmounting.
  $effect(() => {
    if (!ready || !controller) return;
    controller.setEditable(!isReadOnly);
  });

  // Accessibility: id/aria-label on the editable element.
  $effect(() => {
    const element = viewDom;
    if (!element) return;
    if (id) element.id = id;
    else element.removeAttribute('id');
    if (ariaLabel) element.setAttribute('aria-label', ariaLabel);
    else element.removeAttribute('aria-label');
  });

  // Track editor focus so the code block toolbar only shows while editing it.
  $effect(() => {
    const element = viewDom;
    if (!element) return;
    const onFocus = () => {
      editorFocused = true;
    };
    element.addEventListener('focus', onFocus);
    return () => {
      element.removeEventListener('focus', onFocus);
      editorFocused = false;
    };
  });

  // Hide on pointer interactions outside the editor, but keep it while the
  // user operates the floating toolbar (including its native language select,
  // which temporarily moves focus away from the contenteditable).
  $effect(() => {
    if (!ready) return;
    const onPointerDown = (event: PointerEvent) => {
      const target = event.target as Node | null;
      if (!target) return;
      if (codeToolbarEl?.contains(target)) return;
      if (tableToolbarEl?.contains(target)) return;
      if (rootEl?.contains(target)) return;
      if (toolbarTarget?.contains(target)) return;
      editorFocused = false;
    };
    document.addEventListener('pointerdown', onPointerDown, true);
    return () => document.removeEventListener('pointerdown', onPointerDown, true);
  });

  $effect(() => () => {
    if (copyResetTimer) clearTimeout(copyResetTimer);
  });

  function codeBlockDomElement(blockStart: number): HTMLElement | null {
    const dom = viewDom;
    if (!dom) return null;
    const selection = window.getSelection();
    const anchor = selection?.anchorNode;
    if (anchor && dom.contains(anchor)) {
      const element =
        anchor.nodeType === Node.ELEMENT_NODE ? (anchor as HTMLElement) : anchor.parentElement;
      const pre = element?.closest('pre');
      if (pre && dom.contains(pre)) return pre as HTMLElement;
    }
    const state = controller?.state;
    if (!state) return null;
    let index = 0;
    let found = -1;
    state.doc.descendants((node, pos) => {
      if (node.type.name === 'code_block') {
        if (pos === blockStart) found = index;
        index += 1;
      }
    });
    const pres = dom.querySelectorAll<HTMLElement>('pre');
    return (found >= 0 ? pres[found] : pres[0]) ?? null;
  }

  function clearBlockDropIndicator() {
    for (const child of Array.from(viewDom?.children ?? [])) {
      child.classList.remove('tr-block-drop-before', 'tr-block-drop-after');
    }
  }

  function blockDropBoundaryAt(clientY: number, target: EventTarget | null): number {
    const dom = viewDom;
    if (!dom) return 0;
    const blocks = Array.from(dom.children) as HTMLElement[];
    if (!blocks.length) return 0;
    let measured = false;
    for (let index = 0; index < blocks.length; index += 1) {
      const rect = blocks[index].getBoundingClientRect();
      if (rect.height > 0) {
        measured = true;
        if (clientY < rect.top + rect.height / 2) return index;
      }
    }
    if (measured) return blocks.length;
    let node = target instanceof Node ? target : null;
    while (node && node.parentNode && node.parentNode !== dom) node = node.parentNode;
    if (node && node.parentNode === dom) {
      const index = Array.prototype.indexOf.call(dom.childNodes, node);
      if (index >= 0) return index + 1;
    }
    return blocks.length;
  }

  function updateBlockDropIndicator(boundary: number) {
    const dom = viewDom;
    if (!dom) return;
    const blocks = Array.from(dom.children) as HTMLElement[];
    for (const block of blocks) {
      block.classList.remove('tr-block-drop-before', 'tr-block-drop-after');
    }
    if (boundary < blocks.length) {
      blocks[boundary]?.classList.add('tr-block-drop-before');
    } else if (blocks.length) {
      blocks[blocks.length - 1]?.classList.add('tr-block-drop-after');
    }
  }

  function startBlockDrag(event: DragEvent, index: number, type: BlockDragType) {
    blockDrag = { index, type };
    const dataTransfer = event.dataTransfer;
    if (dataTransfer) {
      try {
        const mime =
          type === 'block_image'
            ? 'application/x-tr-block-image'
            : type === 'table'
              ? 'application/x-tr-table'
              : 'application/x-tr-code-block';
        dataTransfer.setData(mime, String(index));
        dataTransfer.effectAllowed = 'move';
      } catch {
        // Ignore dataTransfer implementations without custom types.
      }
    }
  }

  function onCodeDragStart(event: DragEvent) {
    if (!controller) {
      event.preventDefault();
      return;
    }
    const located = controller.getActiveCodeBlock();
    const sourceIndex = located?.path.length === 1 ? located.path[0]?.index : undefined;
    if (sourceIndex === undefined) {
      event.preventDefault();
      return;
    }
    startBlockDrag(event, sourceIndex, 'code_block');
  }

  function onImageDragStart(event: DragEvent) {
    if (!controller || !selectedImage) {
      event.preventDefault();
      return;
    }
    const child = controller.state.doc.content.child(selectedImage.index);
    if (!child || child.type.name !== 'block_image') {
      event.preventDefault();
      return;
    }
    startBlockDrag(event, selectedImage.index, 'block_image');
  }

  function onTableDragStart(event: DragEvent) {
    if (!controller || !activeTable || activeTable.tablePathIndex !== 0) {
      event.preventDefault();
      return;
    }
    startBlockDrag(event, activeTable.tableIndex, 'table');
  }

  function moveTopLevelBlock(sourceIndex: number, boundary: number, type: BlockDragType) {
    if (!controller) return;
    const source = controller.state.doc.content.child(sourceIndex);
    if (!source || source.type.name !== type) return;
    if (controller.moveTopLevelBlock(sourceIndex, boundary)) editorFocused = true;
  }

  function moveCodeBlock(direction: -1 | 1) {
    if (!controller) return;
    if (controller.moveCodeBlock(direction)) editorFocused = true;
  }

  // Drag & drop for top-level blocks (code blocks and images), with a drop indicator.
  $effect(() => {
    const element = viewDom;
    if (!element) return;
    const onDragOver = (event: DragEvent) => {
      if (!blockDrag) return;
      event.preventDefault();
      if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
      updateBlockDropIndicator(blockDropBoundaryAt(event.clientY, event.target));
    };
    const onDrop = (event: DragEvent) => {
      if (!blockDrag) return;
      event.preventDefault();
      event.stopPropagation();
      const drag = blockDrag;
      blockDrag = null;
      clearBlockDropIndicator();
      const boundary = blockDropBoundaryAt(event.clientY, event.target);
      moveTopLevelBlock(drag.index, boundary, drag.type);
    };
    const onDragEnd = () => {
      blockDrag = null;
      clearBlockDropIndicator();
    };
    element.addEventListener('dragover', onDragOver);
    element.addEventListener('drop', onDrop);
    element.addEventListener('dragend', onDragEnd);
    window.addEventListener('dragend', onDragEnd, true);
    return () => {
      element.removeEventListener('dragover', onDragOver);
      element.removeEventListener('drop', onDrop);
      element.removeEventListener('dragend', onDragEnd);
      window.removeEventListener('dragend', onDragEnd, true);
      blockDrag = null;
      clearBlockDropIndicator();
    };
  });

  // Position the floating code toolbar next to its <pre> block.
  $effect(() => {
    const active = activeCodeBlock;
    const toolbar = codeToolbarEl;
    if (!showCodeToolbar || !active || !viewDom || !toolbar) return;
    let scheduled = false;
    const update = () => {
      scheduled = false;
      const pre = codeBlockDomElement(active.target.start);
      if (!pre || !codeToolbarEl) return;
      const rect = pre.getBoundingClientRect();
      const box = codeToolbarEl.getBoundingClientRect();
      const gap = 8;
      let top = rect.top - box.height - gap;
      if (top < gap) {
        top = Math.min(window.innerHeight - box.height - gap, rect.bottom + gap);
      }
      const left = Math.max(gap, Math.min(window.innerWidth - box.width - gap, rect.left));
      codeToolbarPos = { top, left };
    };
    const schedule = () => {
      if (scheduled) return;
      scheduled = true;
      void tick().then(update);
    };
    schedule();
    window.addEventListener('scroll', schedule, true);
    window.addEventListener('resize', schedule);
    return () => {
      window.removeEventListener('scroll', schedule, true);
      window.removeEventListener('resize', schedule);
    };
  });

  function tableDomElement(active: ActiveTable): HTMLElement | null {
    const dom = viewDom;
    if (!dom) return null;
    const selection = window.getSelection();
    const anchor = selection?.anchorNode;
    if (anchor && dom.contains(anchor)) {
      const element =
        anchor.nodeType === Node.ELEMENT_NODE ? (anchor as HTMLElement) : anchor.parentElement;
      const table = element?.closest('table.pm-table');
      if (table && dom.contains(table)) return table as HTMLElement;
    }
    if (active.tablePathIndex === 0) {
      const candidate = dom.children[active.tableIndex] as HTMLElement | undefined;
      if (candidate?.tagName.toLowerCase() === 'table') return candidate;
    }
    return dom.querySelector<HTMLElement>('table.pm-table');
  }

  // Position the floating table toolbar next to its table, following scroll and
  // resize while the selection stays inside a cell.
  $effect(() => {
    const active = activeTable;
    const toolbar = tableToolbarEl;
    if (!showTableToolbar || !active || !viewDom || !toolbar) return;
    let scheduled = false;
    const update = () => {
      scheduled = false;
      const table = tableDomElement(active);
      if (!table || !tableToolbarEl) return;
      const rect = table.getBoundingClientRect();
      const box = tableToolbarEl.getBoundingClientRect();
      const gap = 8;
      let top = rect.top - box.height - gap;
      if (top < gap) {
        top = Math.min(window.innerHeight - box.height - gap, rect.bottom + gap);
      }
      const left = Math.max(
        gap,
        Math.min(window.innerWidth - box.width - gap, rect.left + rect.width / 2 - box.width / 2),
      );
      tableToolbarPos = { top, left };
    };
    const schedule = () => {
      if (scheduled) return;
      scheduled = true;
      void tick().then(update);
    };
    schedule();
    window.addEventListener('scroll', schedule, true);
    window.addEventListener('resize', schedule);
    return () => {
      window.removeEventListener('scroll', schedule, true);
      window.removeEventListener('resize', schedule);
    };
  });

  // Position the floating toolbar next to the selected block image, following
  // scroll and resize while the selection stays active.
  $effect(() => {
    const selected = selectedImage;
    const dom = viewDom;
    const toolbar = imageToolbarEl;
    if (!selected || isReadOnly || !dom || !toolbar) return;
    let scheduled = false;
    const update = () => {
      scheduled = false;
      const image = dom.querySelector<HTMLElement>('.tr-image-selected');
      if (!image || !imageToolbarEl) return;
      const rect = image.getBoundingClientRect();
      const box = imageToolbarEl.getBoundingClientRect();
      const gap = 8;
      let top = rect.top - box.height - gap;
      if (top < gap) {
        top = Math.min(window.innerHeight - box.height - gap, rect.bottom + gap);
      }
      const left = Math.max(
        gap,
        Math.min(window.innerWidth - box.width - gap, rect.left + rect.width / 2 - box.width / 2),
      );
      imageToolbarPos = { top, left };
    };
    const schedule = () => {
      if (scheduled) return;
      scheduled = true;
      void tick().then(update);
    };
    schedule();
    window.addEventListener('scroll', schedule, true);
    window.addEventListener('resize', schedule);
    return () => {
      window.removeEventListener('scroll', schedule, true);
      window.removeEventListener('resize', schedule);
    };
  });

  // Clicking outside the editor/toolbar clears the image selection so the
  // floating toolbar does not linger over unrelated controls.
  $effect(() => {
    const selected = selectedImage;
    if (!selected || isReadOnly) return;
    const onPointerDown = (event: PointerEvent) => {
      if (showImageDialog || showLinkDialog || showAltDialog) return;
      const target = event.target as Node | null;
      if (!target) return;
      if (imageToolbarEl?.contains(target)) return;
      if (rootEl?.contains(target)) return;
      if (!controller) return;
      controller.clearImageSelection(false);
    };
    document.addEventListener('pointerdown', onPointerDown, true);
    return () => document.removeEventListener('pointerdown', onPointerDown, true);
  });

  // Paste / drop of images: intercepted before the editor turns the file into
  // plain text. Paste uses capture; drop runs in bubble so the editor's image
  // plugin can consume internal image drags first (it calls preventDefault).
  $effect(() => {
    const el = rootEl;
    if (!el) return;

    const handlePaste = (event: ClipboardEvent) => {
      if (!controller || isReadOnly) return;
      const items = Array.from(event.clipboardData?.items ?? []);
      const files = items
        .filter((item) => item.kind === 'file')
        .map((item) => item.getAsFile())
        .filter((file): file is File => file !== null && isImageFile(file));
      if (files.length) {
        event.preventDefault();
        event.stopPropagation();
        void uploadFiles(files);
        return;
      }
      const html = event.clipboardData?.getData('text/html') ?? '';
      if (!html) return;
      const ok = controller.pasteHTML(html, {
        validateHref: sanitizeHref,
        validateImageSrc: sanitizeImageSrc,
      });
      if (!ok) return;
      event.preventDefault();
      event.stopPropagation();
      editorFocused = true;
    };

    const handleDrop = (event: DragEvent) => {
      if (!controller || isReadOnly) return;
      // Internal block-image drags are already moved by the library plugin.
      if (event.defaultPrevented) return;
      const files = Array.from(event.dataTransfer?.files ?? []).filter(isImageFile);
      if (!files.length) return;
      event.preventDefault();
      event.stopPropagation();
      void uploadFiles(files);
    };

    el.addEventListener('paste', handlePaste, true);
    el.addEventListener('drop', handleDrop, false);
    return () => {
      el.removeEventListener('paste', handlePaste, true);
      el.removeEventListener('drop', handleDrop, false);
    };
  });

  // Copy/cut are handled by the library core (accurate nested-list clipboard
  // payload + single-step cut cleanup). The host only adapts the context menu.

  // ---- Toolbar actions ----

  function onMark(mark: 'strong' | 'em' | 'code') {
    controller?.toggleMark(mark);
  }

  function onBlock(block: string) {
    if (!controller) return;
    const state = controller.getToolbarState();
    switch (block) {
      case 'paragraph':
        controller.setBlockType('paragraph');
        break;
      case 'h1':
      case 'h2':
      case 'h3':
        controller.setBlockType('heading', { level: Number(block[1]) });
        break;
      case 'blockquote':
        if (state.inBlockquote) controller.lift();
        else controller.wrapIn('blockquote');
        break;
    }
  }

  function onList(kind: ToolbarListKind) {
    if (!controller) return;
    if (controller.toggleListItem(kind)) editorFocused = true;
  }

  function onIndent() {
    if (!controller) return;
    if (controller.indentList()) editorFocused = true;
  }

  function onOutdent() {
    if (!controller) return;
    if (controller.outdentList()) editorFocused = true;
  }

  function openCodeBlockDialog() {
    if (!controller) return;
    const state = controller.state;
    codeDialogInitialText = state.selection.empty
      ? ''
      : state.doc.textBetween(state.selection.from, state.selection.to, '\n');
    showCodeDialog = true;
  }

  function closeCodeBlockDialog() {
    showCodeDialog = false;
  }

  function insertCodeBlock(language: string, format: boolean, text: string) {
    if (!controller) return;
    const ok = controller.insertCodeBlock({ language: language || null, format, text });
    if (!ok) return;
    showCodeDialog = false;
    void tick().then(() => {
      controller?.focus();
      editorFocused = true;
    });
  }

  function onCodeLanguage(language: string) {
    if (!controller) return;
    controller.setCodeBlockLanguage(language || null);
  }

  function formatActiveCodeBlock(): boolean {
    if (!controller) return false;
    const ok = controller.formatCodeBlock();
    if (ok) editorFocused = true;
    return ok;
  }

  async function onCopyCode() {
    if (!controller) return;
    const located = controller.getActiveCodeBlock();
    if (!located) return;
    const source = located.block.textBetween(0, located.block.content.size);
    try {
      await navigator.clipboard.writeText(source);
      codeCopied = true;
      if (copyResetTimer) clearTimeout(copyResetTimer);
      copyResetTimer = setTimeout(() => {
        codeCopied = false;
      }, 1500);
    } catch {
      toastError(t('editor.copyCodeError'));
    }
  }

  function onRemoveCodeFormat() {
    if (!controller) return;
    if (controller.removeCodeBlockFormat()) editorFocused = true;
  }

  function onDeleteCodeBlock() {
    if (!controller) return;
    if (controller.deleteCodeBlock()) editorFocused = true;
  }

  function openTableDialog() {
    showTableDialog = true;
  }

  function closeTableDialog() {
    showTableDialog = false;
  }

  function insertTable(options: { rows: number; cols: number; headerRow: boolean }) {
    if (!controller) return;
    const ok = controller.insertTable(options);
    if (!ok) return;
    showTableDialog = false;
    void tick().then(() => {
      controller?.focus();
      editorFocused = true;
    });
  }

  function runTableAction(action: (c: RichEditorController) => boolean) {
    if (!controller) return;
    if (action(controller)) editorFocused = true;
  }

  function onUndo() {
    controller?.undo();
  }

  async function writeSelectionClipboard(html: string, plainText: string): Promise<boolean> {
    try {
      if (typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write) {
        await navigator.clipboard.write([
          new ClipboardItem({
            'text/html': new Blob([html], { type: 'text/html' }),
            'text/plain': new Blob([plainText], { type: 'text/plain' }),
          }),
        ]);
        return true;
      }
    } catch {
      // Fall back to plain text when rich clipboard writing is unavailable.
    }
    try {
      await navigator.clipboard.writeText(plainText);
      return true;
    } catch {
      return false;
    }
  }

  function handleEditorContextMenu(event: MouseEvent) {
    if (!controller || isReadOnly || !viewDom) return;
    const target = event.target;
    if (!(target instanceof Node) || !viewDom.contains(target)) return;
    if (controller.state.selection.empty) return;
    event.preventDefault();
    contextMenu = { x: event.clientX, y: event.clientY };
  }

  async function onContextCopy() {
    if (!controller) return;
    const state = controller.state;
    if (!state.selection.empty) {
      const payload = controller.getSelectionClipboard();
      const ok = await writeSelectionClipboard(payload.html, payload.plainText);
      if (!ok) toastError(t('editor.copySelectionError'));
    }
    contextMenu = null;
    controller.focus();
    editorFocused = true;
  }

  async function onContextCut() {
    if (!controller) return;
    const state = controller.state;
    if (state.selection.empty) {
      contextMenu = null;
      return;
    }
    const payload = controller.getSelectionClipboard();
    const ok = await writeSelectionClipboard(payload.html, payload.plainText);
    if (ok) {
      try {
        controller.deleteSelection(false);
        controller.focus();
        editorFocused = true;
      } catch {
        toastError(t('editor.copySelectionError'));
      }
    } else {
      toastError(t('editor.copySelectionError'));
    }
    contextMenu = null;
  }

  function onContextClearFormat() {
    if (!controller) return;
    if (controller.clearFormatting()) editorFocused = true;
    contextMenu = null;
  }

  function onRedo() {
    controller?.redo();
  }

  const toolbarActions: ToolbarActions = {
    onMark,
    onBlock,
    onList,
    onIndent,
    onOutdent,
    onLink: openLinkDialog,
    onImage: openImageDialog,
    onTable: openTableDialog,
    onCodeBlock: openCodeBlockDialog,
    onUndo,
    onRedo,
    onToggleOutlines: () => (showNodeOutlines = !showNodeOutlines),
  };

  function openLinkDialog() {
    linkError = '';
    showLinkDialog = true;
  }

  function applyLink(href: string): boolean {
    if (!controller) return false;
    const ok = controller.setLink(href);
    if (ok) {
      showLinkDialog = false;
      linkError = '';
    } else {
      linkError = 'Seleccioná una palabra o un texto para aplicarle el enlace.';
    }
    return ok;
  }

  function removeLink(): boolean {
    if (!controller) return false;
    const ok = controller.unsetLink();
    if (ok) {
      showLinkDialog = false;
      linkError = '';
    }
    return ok;
  }

  function openImageDialog() {
    imageError = '';
    imageDialogMode = 'insert';
    showImageDialog = true;
  }

  function openReplaceImageDialog() {
    if (!selectedImage) return;
    imageError = '';
    imageDialogMode = 'replace';
    showImageDialog = true;
  }

  async function uploadFiles(files: File[], mode: 'insert' | 'replace' = 'insert') {
    if (!controller) return;
    const images = files.filter(isImageFile);
    if (!images.length) return;
    if (mode === 'replace' && images.length > 1) images.splice(1);
    imageBusy = true;
    imageError = '';
    const dialogOpen = untrack(() => showImageDialog);
    try {
      for (const file of images) {
        const uploaded = await uploadEditorImage(file);
        if (!controller) throw new Error('El editor se cerró');
        if (mode === 'replace') {
          const current = controller.getSelectedImage();
          const ok = controller.setImageAttrs(
            { src: uploaded.src, alt: current?.attrs.alt || uploaded.alt },
            false,
          );
          if (!ok) throw new Error('No se pudo reemplazar la imagen');
        } else {
          const ok = controller.insertImage({ src: uploaded.src, alt: uploaded.alt });
          if (!ok) throw new Error('No se pudo insertar la imagen');
        }
      }
      showImageDialog = false;
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      imageError = message;
      if (!dialogOpen) toastError(t('editor.imageError', { message }));
    } finally {
      imageBusy = false;
    }
  }

  function imageFromFile(file: File) {
    void uploadFiles(
      [file],
      untrack(() => imageDialogMode),
    );
  }

  function imageFromUrl(url: string, alt: string) {
    const safeUrl = sanitizeImageSrc(url);
    if (!safeUrl) {
      imageError = 'URL de imagen no válida';
      return;
    }
    if (!controller) return;
    const mode = untrack(() => imageDialogMode);
    let ok = false;
    if (mode === 'replace') {
      const current = controller.getSelectedImage();
      ok = controller.setImageAttrs(
        { src: safeUrl, alt: alt || current?.attrs.alt || null },
        false,
      );
    } else {
      ok = controller.insertImage({ src: safeUrl, alt: alt || null });
    }
    if (ok) {
      showImageDialog = false;
      imageError = '';
    } else {
      imageError = 'No se pudo insertar la imagen';
    }
  }

  function closeImageDialog() {
    if (imageBusy) return;
    showImageDialog = false;
    imageError = '';
  }

  function closeLinkDialog() {
    showLinkDialog = false;
    linkError = '';
  }

  function openAltDialog() {
    showAltDialog = true;
  }

  function closeAltDialog() {
    showAltDialog = false;
  }

  function applyAlt(alt: string): boolean {
    if (!controller) return false;
    const ok = controller.setImageAttrs({ alt: alt.trim() || null }, false);
    if (ok) showAltDialog = false;
    return ok;
  }
</script>

<!-- El drag&drop de tarjetas lo gestiona el Tablero: no dejamos que los
     eventos nativos del editor burbujeen fuera del host. El `<div>` es un
     contenedor de presentación: el role/aria-label los pone la librería en el
     contenteditable. -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  bind:this={rootEl}
  class="{variant === 'document'
    ? 'rich-editor rich-editor-document w-full'
    : 'rich-editor w-full overflow-hidden rounded-md border text-sm focus-within:border-transparent focus-within:ring-2'} {readonly
    ? 'rich-editor-readonly'
    : ''} {showNodeOutlines ? 'show-node-outlines' : ''}"
  style={variant === 'document'
    ? 'color: #111827; background: #f3f4f6'
    : `color: #111827; background: #f3f4f6; border-color: var(--border-strong); --tw-ring-color: var(--accent)`}
  ondragstart={(event) => event.stopPropagation()}
  ondragenter={(event) => event.stopPropagation()}
  ondrop={(event) => event.stopPropagation()}
  oncontextmenu={handleEditorContextMenu}
>
  {#if failed}
    <!-- Degradación: si el editor no puede montar (sin DOMPurify, chunk que no
         carga) el usuario sigue teniendo un campo de texto editable. -->
    <textarea
      id={id || undefined}
      aria-label={ariaLabel || undefined}
      class="min-h-24 w-full resize-vertical bg-transparent px-3 py-2 outline-none {variant ===
      'compact'
        ? 'max-h-[min(14rem,16vh)]'
        : ''}"
      {placeholder}
      disabled={readonly}
      bind:value></textarea>
  {:else}
    {#if !readonly}
      <div
        use:portalTo={toolbarTarget}
        class={variant === 'document' ? 'mx-auto w-full max-w-[52rem]' : 'w-full'}
      >
        <RichEditorToolbar
          {toolbarState}
          disabled={toolbarDisabled}
          centered={variant === 'document'}
          roundedTop={variant === 'compact'}
          outlines={showNodeOutlines}
          actions={toolbarActions}
        />
      </div>
    {/if}
    <div
      class={variant === 'document'
        ? 'editor-host editor-host-document py-2'
        : 'editor-host max-h-[min(14rem,16vh)] min-h-24 overflow-y-auto overscroll-contain px-3 py-2'}
      bind:this={host}
    ></div>
  {/if}
</div>

{#if selectedImage && !isReadOnly && ready && !showImageDialog && !showLinkDialog && !showAltDialog}
  <div
    bind:this={imageToolbarEl}
    use:portal
    class="fixed z-[70] flex max-w-[calc(100vw-1rem)] flex-wrap items-center gap-1 rounded-lg border p-1 shadow-xl"
    style="top: {imageToolbarPos.top}px; left: {imageToolbarPos.left}px; border-color: var(--border); background: var(--bg-surface); color: var(--text)"
    role="toolbar"
    aria-label={t('editor.imageTools')}
    data-image-toolbar
  >
    <ImageToolbar
      {selectedImage}
      canMoveDown={selectedImage.index < blockCount - 1}
      onWidth={(width) => controller?.setImageAttrs({ width }, false)}
      onAlign={(align) => controller?.setImageAttrs({ align }, false)}
      onMove={(direction) => controller?.moveImage(direction, false)}
      onEditAlt={openAltDialog}
      onReplace={openReplaceImageDialog}
      onDragStart={onImageDragStart}
      onDelete={() => controller?.removeImage(false)}
    />
  </div>
{/if}

{#if activeCodeBlock && showCodeToolbar}
  <div
    bind:this={codeToolbarEl}
    use:portal
    class="fixed z-[70] flex max-w-[calc(100vw-1rem)] flex-wrap items-center gap-1 rounded-lg border p-1 shadow-xl"
    style="top: {codeToolbarPos.top}px; left: {codeToolbarPos.left}px; border-color: var(--border); background: var(--bg-surface); color: var(--text)"
    role="toolbar"
    aria-label={t('editor.codeBlockTools')}
    data-code-toolbar
  >
    <CodeBlockToolbar
      codeLanguage={activeCodeBlock.language}
      copied={codeCopied}
      canDrag={activeCodeBlock.path.length === 1}
      canMoveUp={canMoveCodeUp}
      canMoveDown={canMoveCodeDown}
      onLanguage={onCodeLanguage}
      onFormat={formatActiveCodeBlock}
      onCopy={onCopyCode}
      onRemoveFormat={onRemoveCodeFormat}
      onMoveUp={() => moveCodeBlock(-1)}
      onMoveDown={() => moveCodeBlock(1)}
      onDragStart={onCodeDragStart}
      onDelete={onDeleteCodeBlock}
    />
  </div>
{/if}

{#if activeTable && showTableToolbar}
  <div
    bind:this={tableToolbarEl}
    use:portal
    class="fixed z-[70] flex max-w-[calc(100vw-1rem)] flex-wrap items-center gap-1 rounded-lg border p-1 shadow-xl"
    style="top: {tableToolbarPos.top}px; left: {tableToolbarPos.left}px; border-color: var(--border); background: var(--bg-surface); color: var(--text)"
    role="toolbar"
    aria-label={t('editor.tableTools')}
    data-table-toolbar
  >
    <TableToolbar
      {activeTable}
      canDrag={activeTable.tablePathIndex === 0}
      canMoveUp={canMoveTableUp}
      canMoveDown={canMoveTableDown}
      onAddRowBefore={() => runTableAction((c) => c.addTableRow('before'))}
      onAddRowAfter={() => runTableAction((c) => c.addTableRow('after'))}
      onDeleteRow={() => runTableAction((c) => c.deleteTableRow())}
      onAddColumnLeft={() => runTableAction((c) => c.addTableColumn('left'))}
      onAddColumnRight={() => runTableAction((c) => c.addTableColumn('right'))}
      onDeleteColumn={() => runTableAction((c) => c.deleteTableColumn())}
      onMergeRight={() => runTableAction((c) => c.mergeTableCell('right'))}
      onMergeDown={() => runTableAction((c) => c.mergeTableCell('down'))}
      onSplitCell={() => runTableAction((c) => c.splitTableCell())}
      onToggleHeaderRow={() => runTableAction((c) => c.toggleTableHeaderRow())}
      onCellAlign={(align) => runTableAction((c) => c.setTableCellAlign(align))}
      onTableWidth={(width) => runTableAction((c) => c.setTableWidth(width))}
      onTableAlign={(align) => runTableAction((c) => c.setTableAlign(align))}
      onMoveUp={() => runTableAction((c) => c.moveTable(-1))}
      onMoveDown={() => runTableAction((c) => c.moveTable(1))}
      onDragStart={onTableDragStart}
      onDelete={() => runTableAction((c) => c.deleteTable())}
    />
  </div>
{/if}

<ImageDialog
  open={showImageDialog}
  mode={imageDialogMode}
  busy={imageBusy}
  error={imageError}
  onClose={closeImageDialog}
  onSubmitFile={imageFromFile}
  onSubmitUrl={imageFromUrl}
/>

<ImageAltDialog
  open={showAltDialog}
  alt={selectedImage?.attrs.alt ?? ''}
  onClose={closeAltDialog}
  onApply={applyAlt}
/>

<LinkDialog
  open={showLinkDialog}
  initialHref={toolbarState.linkHref}
  error={linkError}
  onClose={closeLinkDialog}
  onApply={applyLink}
  onRemove={removeLink}
/>

<CodeBlockDialog
  open={showCodeDialog}
  initialText={codeDialogInitialText}
  onClose={closeCodeBlockDialog}
  onInsert={insertCodeBlock}
/>

<TableDialog open={showTableDialog} onClose={closeTableDialog} onInsert={insertTable} />

{#if contextMenu}
  <EditorContextMenu
    x={contextMenu.x}
    y={contextMenu.y}
    onCopy={onContextCopy}
    onCut={onContextCut}
    onClearFormat={onContextClearFormat}
    onClose={() => (contextMenu = null)}
  />
{/if}

<style>
  /* Just enough: inherit the project typography and compact the library inside
     the modal. The library tokens are mapped to the app palette so the editor
     follows light/dark mode and every configured theme. */
  .editor-host :global(.pm-editor)::selection,
  .editor-host :global(.pm-editor *:not(pre):not(pre *))::selection {
    background: #111827;
    color: #ffffff;
  }
  .editor-host :global(.pm-editor pre)::selection,
  .editor-host :global(.pm-editor pre *)::selection {
    background: #f9fafb;
    color: #111827;
  }
  .rich-editor textarea::selection {
    background: #111827;
    color: #ffffff;
  }

  .editor-host :global(.pm-editor) {
    min-height: 6rem;
    padding: 0;
    font-family: inherit;
    font-size: 0.875rem;
    line-height: 1.25rem;
    color: #111827;
    background: transparent;
    white-space: pre-wrap;
    --tr-bg: #f3f4f6;
    --tr-surface: #f3f4f6;
    --tr-border: #d1d5db;
    --tr-text: #111827;
    --tr-muted: #6b7280;
    --tr-primary: #1d4ed8;
    --tr-code-bg: #e5e7eb;
    --tr-code-inverse-bg: #111827;
    --tr-code-inverse-text: #f9fafb;
    --tr-focus-ring: color-mix(in srgb, var(--accent) 18%, transparent);
    --tr-radius: var(--radius-md);
    --tr-radius-sm: var(--radius-sm);
    --tr-font: var(--font-sans);
    --tr-mono: var(--font-mono);
  }

  /* Node boundary inspection: outline (not border/margin/padding) so
     showing it never changes the document layout or spacing. */
  .rich-editor.show-node-outlines
    .editor-host
    :global(.pm-editor [data-pm-node]:not([data-pm-node='hard_break']):not(.tr-image-selected)) {
    outline: 1.5px dashed rgba(37, 99, 235, 0.7);
    outline-offset: -1px;
    border-radius: 2px;
  }

  .editor-host :global(.pm-editor blockquote) {
    color: #374151;
    background: #f3f4f6;
    border-left-color: var(--accent);
  }
  .editor-host :global(.pm-editor code) {
    color: #111827;
    background: #e5e7eb;
  }
  .editor-host :global(.pm-editor pre) {
    border: 1px solid #d1d5db;
  }
  .editor-host :global(.pm-editor > .tr-block-drop-before) {
    box-shadow: 0 -3px 0 0 var(--accent);
  }
  .editor-host :global(.pm-editor > .tr-block-drop-after) {
    box-shadow: 0 3px 0 0 var(--accent);
  }
  .editor-host :global(.pm-editor pre code) {
    padding: 0;
    color: inherit;
    background: transparent;
  }
  .editor-host :global(.pm-editor .pm-empty),
  .editor-host :global(.pm-editor [data-pm-hint]::before) {
    color: #6b7280;
  }
  .editor-host :global(.pm-editor:focus) {
    box-shadow: none;
  }
  .editor-host :global(.pm-editor p) {
    margin: 0 0 0.5em;
  }
  .editor-host :global(.pm-editor p:last-child) {
    margin-bottom: 0;
  }
  .editor-host :global(.pm-editor h1),
  .editor-host :global(.pm-editor h2),
  .editor-host :global(.pm-editor h3) {
    font-size: 1em;
    font-weight: 600;
    margin: 0.5em 0 0.25em;
  }
  .editor-host :global(.pm-editor pre) {
    margin: 0.5em 0;
  }
  .editor-host :global(.pm-editor img:not(.pm-block-image)) {
    max-width: 100%;
    height: auto;
    border-radius: 0.375rem;
    margin: 0.25rem 0;
    vertical-align: middle;
  }
  .editor-host :global(.pm-editor a) {
    color: #1d4ed8;
    text-decoration: underline;
    text-decoration-color: color-mix(in srgb, #1d4ed8 55%, transparent);
  }
  .editor-host :global(.pm-editor a:hover) {
    color: #1e40af;
  }
  .editor-host :global(.pm-editor ul),
  .editor-host :global(.pm-editor ol) {
    margin: 0.5em 0;
    padding-left: 1.5em;
  }
  .editor-host :global(.pm-editor li[data-indent='1']) {
    margin-left: 1.5em;
  }
  .editor-host :global(.pm-editor li[data-indent='2']) {
    margin-left: 3em;
  }
  .editor-host :global(.pm-editor li[data-indent='3']) {
    margin-left: 4.5em;
  }
  .editor-host :global(.pm-editor li[data-indent='4']) {
    margin-left: 6em;
  }
  .editor-host :global(.pm-editor ul) {
    list-style: disc;
  }
  .editor-host :global(.pm-editor ol) {
    list-style: decimal;
  }
  .editor-host :global(.pm-editor ul.pm-check-list) {
    list-style: none;
    padding-left: 0.25em;
  }
  .editor-host :global(.pm-editor ul.pm-check-list li) {
    padding-left: 1.8em;
    margin-top: 0.2em;
    margin-bottom: 0.2em;
  }
  .editor-host :global(.pm-editor ul.pm-check-list li::before) {
    box-sizing: border-box;
    border: 2px solid #6b7280;
    background: #ffffff;
  }
  .editor-host :global(.pm-editor ul.pm-check-list li[data-checked='true']) {
    opacity: 0.8;
  }
  .editor-host :global(.pm-editor ul.pm-check-list li[data-checked='true']::before) {
    border-color: #1d4ed8;
    background: #1d4ed8
      url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='%23ffffff' stroke-width='3.5' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='M20 6 9 17l-5-5'/%3E%3C/svg%3E")
      center / 0.75em no-repeat;
  }

  /* Document variant: word-processor typography. */
  .editor-host-document :global(.pm-editor) {
    min-height: 55vh;
    padding: 0;
    font-size: 1rem;
    line-height: 1.75;
    font-family: inherit;
  }
  .editor-host-document :global(.pm-editor p) {
    margin: 0 0 0.85em;
  }
  .editor-host-document :global(.pm-editor h1) {
    font-size: 1.9em;
    margin: 0.8em 0 0.4em;
  }
  .editor-host-document :global(.pm-editor h2) {
    font-size: 1.5em;
    margin: 0.75em 0 0.35em;
  }
  .editor-host-document :global(.pm-editor h3) {
    font-size: 1.2em;
    margin: 0.7em 0 0.3em;
  }
  .editor-host-document :global(.pm-editor blockquote) {
    margin: 0.8em 0;
    padding: 0.4em 1em;
  }
  .editor-host-document :global(.pm-editor pre) {
    margin: 0.8em 0;
    padding: 0.9em 1em;
    font-size: 0.9em;
  }
  .editor-host-document :global(.pm-editor img:not(.pm-block-image)) {
    margin: 0.6em 0;
    border-radius: 0.5rem;
  }
  .editor-host-document :global(.pm-editor ul.pm-check-list li::before) {
    top: 0.42em;
  }

  /* Tables: KanTick light paper palette, widths and alignment from data attrs. */
  .editor-host :global(.pm-editor table.pm-table) {
    width: 100%;
    margin: 0.65em 0;
    border-collapse: collapse;
    font-size: 0.95em;
  }
  .editor-host :global(.pm-editor table.pm-table[data-width='25']) {
    width: 25%;
  }
  .editor-host :global(.pm-editor table.pm-table[data-width='50']) {
    width: 50%;
  }
  .editor-host :global(.pm-editor table.pm-table[data-width='75']) {
    width: 75%;
  }
  .editor-host :global(.pm-editor table.pm-table[data-width='100']) {
    width: 100%;
  }
  .editor-host :global(.pm-editor table.pm-table[data-align='left']) {
    margin-left: 0;
    margin-right: auto;
  }
  .editor-host :global(.pm-editor table.pm-table[data-align='center']) {
    margin-left: auto;
    margin-right: auto;
  }
  .editor-host :global(.pm-editor table.pm-table[data-align='right']) {
    margin-left: auto;
    margin-right: 0;
  }
  .editor-host :global(.pm-editor table.pm-table th),
  .editor-host :global(.pm-editor table.pm-table td) {
    min-width: 2rem;
    padding: 0.35rem 0.55rem;
    border: 1px solid #d1d5db;
    vertical-align: top;
    text-align: left;
  }
  .editor-host :global(.pm-editor table.pm-table th) {
    background: #e5e7eb;
    font-weight: 600;
  }
  .editor-host :global(.pm-editor table.pm-table th[data-align='left']),
  .editor-host :global(.pm-editor table.pm-table td[data-align='left']) {
    text-align: left;
  }
  .editor-host :global(.pm-editor table.pm-table th[data-align='center']),
  .editor-host :global(.pm-editor table.pm-table td[data-align='center']) {
    text-align: center;
  }
  .editor-host :global(.pm-editor table.pm-table th[data-align='right']),
  .editor-host :global(.pm-editor table.pm-table td[data-align='right']) {
    text-align: right;
  }
  .editor-host :global(.pm-editor table.pm-table th.pm-empty),
  .editor-host :global(.pm-editor table.pm-table td.pm-empty) {
    min-height: 1.4em;
  }
  .editor-host :global(.pm-editor table.pm-table td:focus),
  .editor-host :global(.pm-editor table.pm-table th:focus) {
    outline: none;
    box-shadow: inset 0 0 0 2px var(--accent);
  }
  .editor-host-document :global(.pm-editor table.pm-table) {
    font-size: 1em;
  }
</style>
