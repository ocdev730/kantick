<script lang="ts">
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import Icon from '../ui/Icon.svelte';

  let {
    open = false,
    title = 'Confirmar',
    message = '',
    confirmText = 'Aceptar',
    cancelText = 'Cancelar',
    danger = false,
    onConfirm = () => {},
    onCancel = () => {},
  }: {
    open?: boolean;
    title?: string;
    message?: string;
    confirmText?: string;
    cancelText?: string;
    danger?: boolean;
    onConfirm?: () => void;
    onCancel?: () => void;
  } = $props();
</script>

<Modal {open} onClose={onCancel} size="sm" ariaLabelledBy="confirm-title">
  <div class="p-6">
    <div class="flex items-start gap-3">
      <div
        class="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full"
        style={danger
          ? 'background: var(--danger-soft); color: var(--danger)'
          : 'background: var(--accent-soft); color: var(--accent)'}
      >
        <Icon name={danger ? 'alert' : 'info'} size={18} />
      </div>
      <div class="min-w-0">
        <h2 id="confirm-title" class="text-base font-semibold" style="color: var(--text)">
          {title}
        </h2>
        <p class="mt-1.5 text-sm" style="color: var(--text-secondary)">{message}</p>
      </div>
    </div>
    <div class="mt-6 flex justify-end gap-2">
      <Button variant="secondary" onclick={onCancel}>{cancelText}</Button>
      <Button variant={danger ? 'danger' : 'primary'} onclick={onConfirm}>{confirmText}</Button>
    </div>
  </div>
</Modal>
