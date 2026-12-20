<script lang="ts">
  import { tick } from 'svelte';
  import { sanitizeImageSrc } from '../utils/richText';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    open = false,
    mode = 'insert',
    busy = false,
    error = '',
    onClose = () => {},
    onSubmitFile = (_file: File) => {},
    onSubmitUrl = (_url: string, _alt: string) => {},
  }: {
    open?: boolean;
    mode?: 'insert' | 'replace';
    busy?: boolean;
    error?: string;
    onClose?: () => void;
    onSubmitFile?: (file: File) => void;
    onSubmitUrl?: (url: string, alt: string) => void;
  } = $props();

  let tab = $state<'file' | 'url'>('file');
  let selectedFile = $state<File | null>(null);
  let previewUrl = $state('');
  let url = $state('');
  let alt = $state('');
  let localError = $state('');
  let fileInput = $state<HTMLInputElement | undefined>();
  let urlInput = $state<HTMLInputElement | undefined>();

  const urlValid = $derived(/^https?:\/\//i.test(url.trim()) && sanitizeImageSrc(url) !== null);
  const shownError = $derived(localError || error);

  $effect(() => {
    if (open) {
      tab = 'file';
      selectedFile = null;
      previewUrl = '';
      url = '';
      alt = '';
      localError = '';
      tick().then(() => {
        if (open) fileInput?.focus();
      });
    }
  });

  $effect(() => {
    const current = previewUrl;
    return () => {
      if (current) URL.revokeObjectURL(current);
    };
  });

  function handleFileChange(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0] ?? null;
    localError = '';
    if (previewUrl) URL.revokeObjectURL(previewUrl);
    selectedFile = file;
    previewUrl = file ? URL.createObjectURL(file) : '';
  }

  function submitFile() {
    if (!selectedFile) {
      localError = t('editor.imagePickFirst');
      return;
    }
    localError = '';
    onSubmitFile(selectedFile);
  }

  function submitUrl() {
    if (!url.trim()) {
      localError = t('editor.imageUrlRequired');
      return;
    }
    if (!urlValid) {
      localError = t('editor.imageInvalid');
      return;
    }
    localError = '';
    onSubmitUrl(url.trim(), alt.trim());
  }

  function switchTab(next: 'file' | 'url') {
    tab = next;
    localError = '';
    tick().then(() => {
      if (next === 'file') fileInput?.focus();
      else urlInput?.focus();
    });
  }
</script>

<Modal {open} onClose={() => !busy && onClose()} size="md" ariaLabelledBy="image-dialog-title">
  <div class="flex items-center justify-between border-b p-4" style="border-color: var(--border)">
    <div class="flex items-center gap-2">
      <Icon name="image" size={18} />
      <h2 id="image-dialog-title" class="text-base font-semibold" style="color: var(--text)">
        {t(mode === 'replace' ? 'editor.imageReplaceTitle' : 'editor.imageTitle')}
      </h2>
    </div>
    <IconButton icon="x" label={t('common.close')} disabled={busy} onclick={onClose} />
  </div>

  <div class="scroll-area flex-1 overflow-y-auto p-4">
    <div class="segmented mb-4">
      <button
        type="button"
        class="segment {tab === 'file' ? 'active' : ''}"
        aria-pressed={tab === 'file'}
        onclick={() => switchTab('file')}
      >
        Archivo
      </button>
      <button
        type="button"
        class="segment {tab === 'url' ? 'active' : ''}"
        aria-pressed={tab === 'url'}
        onclick={() => switchTab('url')}
      >
        URL
      </button>
    </div>

    {#if tab === 'file'}
      <div class="space-y-3">
        <input
          bind:this={fileInput}
          type="file"
          accept="image/*"
          aria-label={t('editor.imageFile')}
          onchange={handleFileChange}
          disabled={busy}
          class="input file:mr-3 file:rounded-md file:border-0 file:bg-[var(--accent-soft)] file:px-3 file:py-1.5 file:text-sm file:font-medium file:text-[var(--accent)]"
        />
        <p class="text-xs" style="color: var(--text-muted)">
          {t('editor.imageOptimizedHint')}
        </p>
        {#if previewUrl}
          <div
            class="flex items-center justify-center rounded-lg border p-2"
            style="border-color: var(--border); background: var(--bg-subtle)"
          >
            <img
              src={previewUrl}
              alt={t('editor.imagePreview')}
              class="max-h-48 rounded object-contain"
            />
          </div>
        {/if}
      </div>
    {:else}
      <div class="space-y-3">
        <div>
          <label for="image-url" class="mb-1 block text-sm font-medium">
            {t('editor.imageUrl')}
          </label>
          <input
            id="image-url"
            bind:this={urlInput}
            type="url"
            bind:value={url}
            placeholder="https://ejemplo.com/imagen.png"
            disabled={busy}
            class="input"
            onkeydown={(e) => {
              if (e.key === 'Enter') submitUrl();
            }}
          />
        </div>
        <div>
          <label for="image-alt" class="mb-1 block text-sm font-medium">
            {t('editor.imageAlt')}
          </label>
          <input
            id="image-alt"
            type="text"
            bind:value={alt}
            placeholder={t('editor.imageAltPlaceholder')}
            disabled={busy}
            class="input"
          />
        </div>
        {#if urlValid}
          <div
            class="flex items-center justify-center rounded-lg border p-2"
            style="border-color: var(--border); background: var(--bg-subtle)"
          >
            <img
              src={url.trim()}
              alt={alt || t('editor.imagePreview')}
              class="max-h-48 rounded object-contain"
            />
          </div>
        {/if}
      </div>
    {/if}

    {#if mode === 'replace' && tab === 'file'}
      <p class="mt-3 text-xs" style="color: var(--text-muted)">
        {t('editor.imageReplaceHint')}
      </p>
    {/if}

    {#if shownError}
      <p class="mt-3 text-sm" style="color: var(--danger)" role="alert">{shownError}</p>
    {/if}
  </div>

  <div
    class="flex justify-end gap-2 border-t p-4"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    <Button variant="secondary" disabled={busy} onclick={onClose}>{t('common.cancel')}</Button>
    <Button
      variant="primary"
      loading={busy}
      disabled={tab === 'file' ? !selectedFile : !urlValid}
      onclick={() => (tab === 'file' ? submitFile() : submitUrl())}
    >
      {busy
        ? t('editor.imageUploading')
        : t(mode === 'replace' ? 'editor.imageReplace' : 'editor.imageInsert')}
    </Button>
  </div>
</Modal>
