<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import type { IconName } from './icons';

  let {
    icon = 'inbox',
    title,
    description = '',
    action,
  }: {
    icon?: IconName;
    title: string;
    description?: string;
    action?: Snippet;
  } = $props();
</script>

<div class="flex flex-col items-center justify-center px-6 py-14 text-center">
  <div
    class="mb-4 flex h-12 w-12 items-center justify-center rounded-full"
    style="background: var(--bg-hover); color: var(--text-muted)"
  >
    <Icon name={icon} size={24} />
  </div>
  <p class="text-base font-medium" style="color: var(--text)">{title}</p>
  {#if description}
    <p class="mt-1 max-w-sm text-sm" style="color: var(--text-muted)">{description}</p>
  {/if}
  {#if action}
    <div class="mt-4">{@render action()}</div>
  {/if}
</div>
