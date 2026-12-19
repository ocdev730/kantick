<script lang="ts">
  import type { Snippet } from 'svelte';

  let {
    variant = 'neutral',
    class: className = '',
    children,
  }: {
    variant?: 'neutral' | 'accent' | 'success' | 'warning' | 'danger';
    class?: string;
    children?: Snippet;
  } = $props();
</script>

<span class="badge {variant !== 'neutral' ? `badge-${variant}` : ''} {className}">
  {@render children?.()}
</span>
