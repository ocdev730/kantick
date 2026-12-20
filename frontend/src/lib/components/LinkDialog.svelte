<script lang="ts">
  import { tick } from 'svelte';
  import { sanitizeHref } from '../utils/richText';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    open = false,
    initialHref = '',
    error = '',
    onClose = () => {},
    onApply = (_href: string) => false,
    onRemove = () => false,
  }: {
    open?: boolean;
    initialHref?: string | null;
    error?: string;
    onClose?: () => void;
    onApply?: (href: string) => boolean;
    onRemove?: () => boolean;
  } = $props();

  let href = $state('');
  let localError = $state('');
  let urlInput = $state<HTMLInputElement | undefined>();

  const valid = $derived(href.trim().length > 0 && sanitizeHref(href) !== null);
  const shownError = $derived(localError || error);

  $effect(() => {
    if (open) {
      href = initialHref ?? '';
      localError = '';
      tick().then(() => {
        if (open) urlInput?.focus();
      });
    }
  });

  function apply() {
    const value = href.trim();
    if (!value || sanitizeHref(value) === null) {
      localError = t('editor.linkInvalid');
      return;
    }
    localError = '';
    onApply(value);
  }
</script>

<Modal {open} {onClose} size="sm" ariaLabelledBy="link-dialog-title">
  <div class="flex items-center justify-between border-b p-4" style="border-color: var(--border)">
    <div class="flex items-center gap-2">
      <Icon name="link" size={18} />
      <h2 id="link-dialog-title" class="text-base font-semibold" style="color: var(--text)">
        {t('editor.linkTitle')}
      </h2>
    </div>
    <IconButton icon="x" label={t('common.close')} onclick={onClose} />
  </div>

  <div class="p-4">
    <label for="link-href" class="mb-1 block text-sm font-medium">{t('editor.linkUrl')}</label>
    <input
      id="link-href"
      bind:this={urlInput}
      type="url"
      bind:value={href}
      placeholder="https://ejemplo.com"
      class="input"
      onkeydown={(e) => {
        if (e.key === 'Enter') apply();
      }}
    />
    {#if shownError}
      <p class="mt-2 text-sm" style="color: var(--danger)" role="alert">{shownError}</p>
    {/if}
  </div>

  <div
    class="flex flex-wrap justify-end gap-2 border-t p-4"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    {#if initialHref}
      <Button
        variant="ghost"
        class="mr-auto"
        onclick={() => {
          localError = '';
          if (!onRemove()) localError = t('editor.linkRemoveMissing');
        }}
      >
        {t('editor.linkRemove')}
      </Button>
    {/if}
    <Button variant="secondary" onclick={onClose}>{t('common.cancel')}</Button>
    <Button variant="primary" disabled={!valid} onclick={apply}>{t('editor.linkApply')}</Button>
  </div>
</Modal>
