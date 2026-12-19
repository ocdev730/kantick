<script lang="ts">
  import { t } from '../i18n/index.svelte.ts';

  let { show = false, text = '' }: { show?: boolean; text?: string } = $props();
</script>

{#if show}
  <span
    class="inline-flex items-center gap-1 rounded-full px-1.5 py-0.5 text-[11px] font-medium"
    style="background: var(--warning-soft); color: var(--warning)"
    role="img"
    aria-label={text || t('card.exceedsLimit')}
    title={text || t('card.exceedsLimit')}
  >
    <svg class="h-3.5 w-3.5 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path
        stroke-linecap="round"
        stroke-linejoin="round"
        stroke-width="2"
        d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.082 16.5c-.77.833.192 2.5 1.732 2.5z"
      />
    </svg>
    {#if text}
      <span>{text}</span>
    {/if}
  </span>
{/if}
