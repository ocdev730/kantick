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
  import { getPurifier, htmlToDocJSON, isSafeImageSrc, sanitizeHtml } from '../utils/richText';
  import { isImageFile } from '../utils/imageOptimize';
  import { uploadEditorImage } from '../services/editorAttachments';
  import { EMPTY_TOOLBAR_STATE } from '../utils/editorUi';
  import { toastError } from '../stores/toasts.svelte.ts';
  import RichEditorToolbar from './RichEditorToolbar.svelte';
  import ImageDialog from './ImageDialog.svelte';
  import ImageAltDialog from './ImageAltDialog.svelte';
  import ImageToolbar from './ImageToolbar.svelte';
  import LinkDialog from './LinkDialog.svelte';
  import { portal } from '../ui/portal';
  import { t } from '../i18n/index.svelte.ts';
  import type { EditorState } from 'text-rich-editor-ts';
  import type {
    EditorSnapshot,
    RichEditorController,
    SelectedImage,
    ToolbarState,
  } from 'text-rich-editor-ts/controller';

  type ListKind = 'bullet' | 'ordered' | 'check';

  let {
    value = $bindable(''),
    placeholder = '',
    disabled = false,
    readonly = false,
    id = '',
    ariaLabel = '',
    variant = 'compact',
  }: {
    value?: string;
    placeholder?: string;
    disabled?: boolean;
    readonly?: boolean;
    id?: string;
    ariaLabel?: string;
    variant?: 'compact' | 'document';
  } = $props();

  // Host where `mountEditor` inserts its contenteditable.
  let host: HTMLDivElement | undefined = $state();
  let rootEl: HTMLDivElement | undefined = $state();
  // Minimal reactive signals: the real controller is NOT reactive on purpose.
  let ready = $state(false);
  let viewDom: HTMLDivElement | null = $state(null);
  // When the editor cannot mount, the component degrades to a textarea.
  let failed = $state(false);
  // Toolbar state (immutable; refreshed on every transaction).
  let editorState = $state.raw<EditorState | null>(null);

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

  // Floating image toolbar (selected block image)
  let imageToolbarEl = $state<HTMLDivElement | null>(null);
  let imageToolbarPos = $state({ top: 0, left: 0 });

  let toolbarState = $state.raw<ToolbarState>(EMPTY_TOOLBAR_STATE);
  let selectedImage = $state.raw<SelectedImage | null>(null);
  const isReadOnly = $derived(disabled || readonly);
  const toolbarDisabled = $derived(isReadOnly || !ready);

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
    const initialDisabled = untrack(() => disabled || readonly);

    const applySnapshot = (snapshot: EditorSnapshot) => {
      editorState = snapshot.state;
      toolbarState = snapshot.toolbar;
      selectedImage = snapshot.selectedImage;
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
        const controllerLib = await import('text-rich-editor-ts/controller');
        if (cancelled) return;

        localController = controllerLib.createRichEditor({
          parent: element,
          docJSON: htmlToDocJSON(initialValue),
          editable: !initialDisabled,
          placeholder: initialPlaceholder || t('editor.placeholder'),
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
        editorState = initialSnapshot.state;
        toolbarState = initialSnapshot.toolbar;
        selectedImage = initialSnapshot.selectedImage;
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
      editorState = null;
      toolbarState = EMPTY_TOOLBAR_STATE;
      selectedImage = null;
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
      if (!files.length) return;
      event.preventDefault();
      event.stopPropagation();
      void uploadFiles(files);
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
      case 'code_block':
        if (state.inCodeBlock) controller.setBlockType('paragraph');
        else controller.setBlockType('code_block');
        break;
    }
  }

  function onList(kind: ListKind) {
    controller?.toggleList(kind);
  }

  function onUndo() {
    controller?.undo();
  }

  function onRedo() {
    controller?.redo();
  }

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
    if (!isSafeImageSrc(url)) {
      imageError = 'URL de imagen no válida';
      return;
    }
    if (!controller) return;
    const mode = untrack(() => imageDialogMode);
    let ok = false;
    if (mode === 'replace') {
      const current = controller.getSelectedImage();
      ok = controller.setImageAttrs({ src: url, alt: alt || current?.attrs.alt || null }, false);
    } else {
      ok = controller.insertImage({ src: url, alt: alt || null });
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
    : 'rich-editor w-full rounded-md border text-sm focus-within:border-transparent focus-within:ring-2'} {disabled &&
  !readonly
    ? 'opacity-60'
    : ''} {readonly ? 'rich-editor-readonly' : ''}"
  style={variant === 'document'
    ? 'color: var(--text)'
    : `color: var(--text); background: var(--bg-surface); border-color: var(--border-strong); --tw-ring-color: var(--accent)`}
  ondragstart={(event) => event.stopPropagation()}
  ondragenter={(event) => event.stopPropagation()}
  ondrop={(event) => event.stopPropagation()}
>
  {#if failed}
    <!-- Degradación: si el editor no puede montar (sin DOMPurify, chunk que no
         carga) el usuario sigue teniendo un campo de texto editable. -->
    <textarea
      id={id || undefined}
      aria-label={ariaLabel || undefined}
      class="min-h-24 w-full resize-vertical bg-transparent px-3 py-2 outline-none"
      {placeholder}
      disabled={disabled || readonly}
      bind:value></textarea>
  {:else}
    {#if !readonly}
      <RichEditorToolbar
        {toolbarState}
        disabled={toolbarDisabled}
        {onMark}
        {onBlock}
        {onList}
        onLink={openLinkDialog}
        onImage={openImageDialog}
        {onUndo}
        {onRedo}
      />
    {/if}
    <div
      class={variant === 'document'
        ? 'editor-host editor-host-document py-2'
        : 'editor-host min-h-24 px-3 py-2'}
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
      canMoveDown={selectedImage.index < (editorState?.doc.content.childCount ?? 1) - 1}
      onWidth={(width) => controller?.setImageAttrs({ width }, false)}
      onAlign={(align) => controller?.setImageAttrs({ align }, false)}
      onMove={(direction) => controller?.moveImage(direction, false)}
      onEditAlt={openAltDialog}
      onReplace={openReplaceImageDialog}
      onDelete={() => controller?.removeImage(false)}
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

<style>
  /* Just enough: inherit the project typography and compact the library inside
     the modal. The library tokens are mapped to the app palette so the editor
     follows light/dark mode and every configured theme. */
  .editor-host :global(.pm-editor) {
    min-height: 6rem;
    padding: 0;
    font-family: inherit;
    font-size: 0.875rem;
    line-height: 1.25rem;
    color: var(--text);
    background: transparent;
    white-space: pre-wrap;
    --tr-bg: var(--bg-surface);
    --tr-surface: var(--bg-subtle);
    --tr-border: var(--border);
    --tr-text: var(--text);
    --tr-muted: var(--text-muted);
    --tr-primary: var(--accent);
    --tr-code-bg: var(--accent-soft);
    --tr-code-inverse-bg: var(--bg-app);
    --tr-code-inverse-text: var(--text);
    --tr-focus-ring: color-mix(in srgb, var(--accent) 18%, transparent);
    --tr-radius: var(--radius-md);
    --tr-radius-sm: var(--radius-sm);
    --tr-font: var(--font-sans);
    --tr-mono: var(--font-mono);
  }

  .editor-host :global(.pm-editor blockquote) {
    color: var(--text-secondary);
    background: var(--bg-subtle);
    border-left-color: var(--accent);
  }
  .editor-host :global(.pm-editor code) {
    color: var(--text);
    background: var(--accent-soft);
  }
  .editor-host :global(.pm-editor pre) {
    border: 1px solid var(--border);
  }
  .editor-host :global(.pm-editor pre code) {
    padding: 0;
    color: inherit;
    background: transparent;
  }
  .editor-host :global(.pm-editor .pm-empty),
  .editor-host :global(.pm-editor [data-pm-hint]::before) {
    color: var(--text-muted);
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
    color: var(--accent);
    text-decoration: underline;
    text-decoration-color: color-mix(in srgb, var(--accent) 55%, transparent);
  }
  .editor-host :global(.pm-editor a:hover) {
    color: var(--accent-hover);
  }
  .editor-host :global(.pm-editor .shj-syn-cmnt) {
    color: var(--text-muted);
  }
  .editor-host :global(.pm-editor .shj-syn-err),
  .editor-host :global(.pm-editor .shj-syn-var),
  .editor-host :global(.pm-editor .shj-syn-deleted) {
    color: var(--danger);
  }
  .editor-host :global(.pm-editor .shj-syn-kwd),
  .editor-host :global(.pm-editor .shj-syn-type),
  .editor-host :global(.pm-editor .shj-syn-oper),
  .editor-host :global(.pm-editor .shj-syn-section) {
    color: var(--accent);
  }
  .editor-host :global(.pm-editor .shj-syn-num),
  .editor-host :global(.pm-editor .shj-syn-bool),
  .editor-host :global(.pm-editor .shj-syn-class) {
    color: var(--warning);
  }
  .editor-host :global(.pm-editor .shj-syn-str),
  .editor-host :global(.pm-editor .shj-syn-func),
  .editor-host :global(.pm-editor .shj-syn-insert) {
    color: var(--success);
  }
  .editor-host :global(.pm-editor ul),
  .editor-host :global(.pm-editor ol) {
    margin: 0.5em 0;
    padding-left: 1.5em;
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
    margin: 0.2em 0;
  }
  .editor-host :global(.pm-editor ul.pm-check-list li[data-checked='true']) {
    opacity: 0.8;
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
</style>
