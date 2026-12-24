<script lang="ts" generics="T">
  import type { Snippet } from 'svelte';
  import Icon from '../ui/Icon.svelte';
  import type { IconName } from '../ui/icons';

  let {
    items,
    itemHeight,
    overscan = 6,
    resetKey = '',
    emptyIcon = 'inbox',
    emptyText = '',
    children,
  }: {
    items: T[];
    itemHeight: number;
    overscan?: number;
    resetKey?: string;
    emptyIcon?: IconName;
    emptyText?: string;
    children: Snippet<[T, number]>;
  } = $props();

  let viewport = $state<HTMLDivElement | null>(null);
  let scrollTop = $state(0);
  let viewportHeight = $state(352);

  const totalHeight = $derived(items.length * itemHeight);
  const maxScroll = $derived(Math.max(0, totalHeight - viewportHeight));
  const effectiveTop = $derived(Math.min(scrollTop, maxScroll));
  const start = $derived(Math.max(0, Math.floor(effectiveTop / itemHeight) - overscan));
  const end = $derived(
    Math.min(items.length, Math.ceil((effectiveTop + viewportHeight) / itemHeight) + overscan),
  );
  const visible = $derived(items.slice(start, end));

  // Reset the scroll position only when the caller changes resetKey (e.g. the
  // search query), never when items are moved/removed by selecting rows.
  let lastResetKey: string | undefined;
  $effect(() => {
    const key = resetKey;
    if (lastResetKey !== undefined && key !== lastResetKey) {
      scrollTop = 0;
      if (viewport) viewport.scrollTop = 0;
    }
    lastResetKey = key;
  });

  $effect(() => {
    if (!viewport) return;
    const update = () => {
      if (viewport) viewportHeight = viewport.clientHeight || 352;
    };
    update();
    if (typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(update);
    observer.observe(viewport);
    return () => observer.disconnect();
  });

  function handleScroll(event: Event) {
    scrollTop = (event.currentTarget as HTMLElement).scrollTop;
  }
</script>

<div
  bind:this={viewport}
  class="scroll-area min-h-0 flex-1 overflow-y-auto"
  onscroll={handleScroll}
>
  {#if items.length === 0}
    <div
      class="flex h-full flex-col items-center justify-center gap-2 p-8 text-center text-sm"
      style="color: var(--text-muted)"
    >
      <Icon name={emptyIcon} size={20} />
      <span>{emptyText}</span>
    </div>
  {:else}
    <div class="relative" style="height: {totalHeight}px">
      {#each visible as item, index (start + index)}
        <div
          class="absolute right-0 left-0"
          style="top: {(start + index) * itemHeight}px; height: {itemHeight}px"
        >
          {@render children(item, start + index)}
        </div>
      {/each}
    </div>
  {/if}
</div>
