<script lang="ts">
  import { tick } from 'svelte';
  import type { Snippet } from 'svelte';
  import { registerModal } from '../ui/modalStack';
  import { portal } from '../ui/portal';

  let {
    open = false,
    onClose = () => {},
    onEscape,
    ariaLabelledBy,
    children,
  }: {
    open?: boolean;
    onClose?: () => void;
    onEscape?: () => void;
    ariaLabelledBy?: string;
    children?: Snippet;
  } = $props();

  let panel = $state<HTMLDivElement | undefined>();

  $effect(() => {
    if (!open) return;
    const cleanup = registerModal({
      getPanel: () => panel ?? null,
      onEscape: () => (onEscape ? onEscape() : onClose()),
    });
    tick().then(() => {
      panel?.focus();
    });
    return cleanup;
  });
</script>

{#if open}
  <div use:portal class="fixed inset-0 z-50 flex bg-black/50" role="presentation">
    <div
      bind:this={panel}
      class="flex h-full w-full flex-col overflow-hidden bg-[var(--bg-surface)]"
      role="dialog"
      aria-modal="true"
      aria-labelledby={ariaLabelledBy}
      tabindex="-1"
      style="color: var(--text)"
    >
      {@render children?.()}
    </div>
  </div>
{/if}
