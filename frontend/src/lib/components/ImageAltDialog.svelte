<script lang="ts">
  import { tick } from 'svelte';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    open = false,
    alt = '',
    onClose = () => {},
    onApply = (_alt: string) => false,
  }: {
    open?: boolean;
    alt?: string;
    onClose?: () => void;
    onApply?: (alt: string) => boolean;
  } = $props();

  let draft = $state('');
  let input = $state<HTMLInputElement | undefined>();

  $effect(() => {
    if (open) {
      draft = alt;
      tick().then(() => {
        if (!open || !input) return;
        input.focus();
        input.select();
      });
    }
  });

  function apply() {
    if (onApply(draft)) onClose();
  }
</script>

<Modal {open} {onClose} size="sm" ariaLabelledBy="image-alt-dialog-title">
  <div class="flex items-center justify-between border-b p-4" style="border-color: var(--border)">
    <div class="flex items-center gap-2">
      <Icon name="text" size={18} />
      <h2 id="image-alt-dialog-title" class="text-base font-semibold" style="color: var(--text)">
        {t('editor.imageAlt')}
      </h2>
    </div>
    <IconButton icon="x" label={t('common.close')} onclick={onClose} />
  </div>

  <div class="p-4">
    <label for="image-alt-input" class="mb-1 block text-sm font-medium">
      {t('editor.imageAlt')}
    </label>
    <input
      id="image-alt-input"
      bind:this={input}
      type="text"
      bind:value={draft}
      placeholder={t('editor.imageAltPlaceholder')}
      class="input"
      onkeydown={(event) => {
        if (event.key === 'Enter') {
          event.preventDefault();
          apply();
        }
      }}
    />
    <p class="mt-2 text-xs" style="color: var(--text-muted)">{t('editor.imageAltHint')}</p>
  </div>

  <div
    class="flex justify-end gap-2 border-t p-4"
    style="border-color: var(--border); background: var(--bg-subtle)"
  >
    <Button variant="secondary" onclick={onClose}>{t('common.cancel')}</Button>
    <Button variant="primary" onclick={apply}>{t('common.save')}</Button>
  </div>
</Modal>
