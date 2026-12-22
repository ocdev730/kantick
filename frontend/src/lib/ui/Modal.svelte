<script lang="ts">
  import { tick } from 'svelte';
  import type { Snippet } from 'svelte';
  import { registerModal } from './modalStack';
  import { portal } from './portal';

  const ESCAPE_IGNORE_SELECTOR =
    'select, input[type="date"], input[type="time"], [data-datepicker-root], [data-datepicker-popover]';

  let {
    open = false,
    onClose = () => {},
    onEscape,
    size = 'md',
    closeOnBackdrop = true,
    ariaLabelledBy,
    autofocusSelector = 'input:not([type="hidden"]), select, textarea, button',
    children,
  }: {
    open?: boolean;
    onClose?: () => void;
    onEscape?: () => void;
    size?: 'sm' | 'md' | 'lg' | 'xl';
    closeOnBackdrop?: boolean;
    ariaLabelledBy?: string;
    autofocusSelector?: string;
    children?: Snippet;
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
  // All modals share the same 92vh height cap: the compact TaskModal (lg) needs
  // the extra room so its last field and footer are fully visible.
  const maxHeightClass = 'max-h-[92vh]';

  let panel = $state<HTMLDivElement | undefined>();

  $effect(() => {
    if (!open) return;
    const cleanup = registerModal({
      getPanel: () => panel ?? null,
      onEscape: () => (onEscape ? onEscape() : onClose()),
      ignoreSelector: ESCAPE_IGNORE_SELECTOR,
    });
    tick().then(() => {
      if (!panel) return;
      const candidate =
        panel.querySelector<HTMLElement>('[data-autofocus]') ??
        panel.querySelector<HTMLElement>(autofocusSelector);
      // Never autofocus a readonly/disabled field: browsers still show a
      // text caret in readonly inputs, which looks editable when it is not.
      const tag = candidate?.tagName.toLowerCase();
      const nonEditable =
        !!candidate &&
        (candidate.matches('[disabled]') ||
          ((tag === 'input' || tag === 'textarea') && (candidate as HTMLInputElement).readOnly));
      const target = candidate && !nonEditable ? candidate : panel;
      target.focus();
    });
    return cleanup;
  });
</script>

{#if open}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div
    use:portal
    class="fixed inset-0 z-50 flex items-center justify-center overflow-y-auto bg-black/45 p-4 backdrop-blur-[2px]"
    onclick={(e) => {
      if (closeOnBackdrop && e.target === e.currentTarget) onClose();
    }}
    role="presentation"
  >
    <div
      bind:this={panel}
      class={[
        'card flex w-full flex-col overflow-hidden border-[var(--border)] shadow-2xl',
        sizeClass,
        maxHeightClass,
      ].join(' ')}
      role="dialog"
      aria-modal="true"
      aria-labelledby={ariaLabelledBy}
      tabindex="-1"
      style="color: var(--text)"
      onclick={(e) => e.stopPropagation()}
    >
      {@render children?.()}
    </div>
  </div>
{/if}
