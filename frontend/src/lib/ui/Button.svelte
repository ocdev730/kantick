<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import type { IconName } from './icons';

  let {
    variant = 'secondary',
    size = 'md',
    loading = false,
    disabled = false,
    type = 'button',
    icon,
    class: className = '',
    onclick,
    title,
    ariaLabel,
    children,
  }: {
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
    size?: 'sm' | 'md';
    loading?: boolean;
    disabled?: boolean;
    type?: 'button' | 'submit';
    icon?: IconName;
    class?: string;
    onclick?: (event: MouseEvent) => void;
    title?: string;
    ariaLabel?: string;
    children?: Snippet;
  } = $props();
</script>

<button
  {type}
  class="btn btn-{variant} {size === 'sm' ? 'btn-sm' : ''} {className}"
  disabled={disabled || loading}
  {onclick}
  {title}
  aria-label={ariaLabel}
  aria-busy={loading}
>
  {#if loading}
    <span
      class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
      aria-hidden="true"
    ></span>
  {:else if icon}
    <Icon name={icon} size={size === 'sm' ? 14 : 16} />
  {/if}
  {@render children?.()}
</button>
