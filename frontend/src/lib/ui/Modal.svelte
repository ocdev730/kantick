<script lang="ts">
  import { tick } from 'svelte';
  import type { Snippet } from 'svelte';
  import { registerModal } from './modalStack';

  let {
    open = false,
    onClose = () => {},
    onEscape,
    variant = 'dialog',
    size = 'md',
    closeOnBackdrop = true,
    ariaLabelledBy,
    ignoreEscapeSelector = 'select, input[type="date"], input[type="time"], [data-datepicker-root], [data-datepicker-popover]',
    panelClass = '',
    autofocusSelector = 'input:not([type="hidden"]), select, textarea, button',
    header,
    children,
    footer,
  }: {
    open?: boolean;
    onClose?: () => void;
    onEscape?: () => void;
    variant?: 'dialog' | 'document';
    size?: 'sm' | 'md' | 'lg' | 'xl';
    closeOnBackdrop?: boolean;
    ariaLabelledBy?: string;
    ignoreEscapeSelector?: string;
    panelClass?: string;
    autofocusSelector?: string;
    header?: Snippet;
    children?: Snippet;
    footer?: Snippet;
  } = $props();

  const sizeClass = $derived(
    size === 'sm'
      ? 'max-w-sm'
      : size === 'xl'
        ? 'max-w-4xl'
        : size === 'lg'
          ? 'max-w-2xl'
          : 'max-w-lg',
  );

  let panel = $state<HTMLDivElement | undefined>();

  $effect(() => {
    if (!open) return;
    const cleanup = registerModal({
      getPanel: () => panel ?? null,
      onEscape: () => (onEscape ? onEscape() : onClose()),
      ignoreSelector: ignoreEscapeSelector,
    });
    tick().then(() => {
      if (!panel) return;
      const target =
        panel.querySelector<HTMLElement>('[data-autofocus]') ??
        panel.querySelector<HTMLElement>(autofocusSelector);
      (target ?? panel).focus();
    });
    return cleanup;
  });
</script>

{#if open}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    class={variant === 'document'
      ? 'fixed inset-0 z-50 flex bg-black/50'
      : 'fixed inset-0 z-50 flex items-center justify-center overflow-y-auto bg-black/45 p-4 backdrop-blur-[2px]'}
    onclick={(e) => {
      if (variant === 'dialog' && closeOnBackdrop && e.target === e.currentTarget) onClose();
    }}
    role="presentation"
  >
    <div
      bind:this={panel}
      class={[
        variant === 'document'
          ? 'flex h-full w-full flex-col overflow-hidden bg-[var(--bg-surface)]'
          : 'card flex max-h-[85vh] w-full flex-col overflow-hidden border-[var(--border)] shadow-2xl',
        variant === 'dialog' ? sizeClass : '',
        panelClass,
      ].join(' ')}
      role="dialog"
      aria-modal="true"
      aria-labelledby={ariaLabelledBy}
      tabindex="-1"
      onclick={(e) => e.stopPropagation()}
    >
      {@render header?.()}
      {@render children?.()}
      {@render footer?.()}
    </div>
  </div>
{/if}
