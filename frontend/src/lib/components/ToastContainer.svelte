<script lang="ts">
  import { getToasts, removeToast, type ToastType } from '../stores/toasts.svelte.ts';
  import { getSettings } from '../stores/settings.svelte.ts';
  import { t } from '../i18n/index.svelte.ts';

  const toasts = getToasts();
  const settings = getSettings();

  type ToastPosition =
    'bottom-right' | 'bottom-left' | 'bottom-center' | 'top-right' | 'top-left' | 'top-center';

  const positionClasses: Record<ToastPosition, string> = {
    'bottom-right': 'bottom-[5rem] right-6 items-end',
    'bottom-left': 'bottom-[5rem] left-6 items-start',
    'bottom-center': 'bottom-[5rem] left-1/2 -translate-x-1/2 items-center',
    'top-right': 'top-[5.5rem] right-6 items-end',
    'top-left': 'top-[5.5rem] left-6 items-start',
    'top-center': 'top-[5.5rem] left-1/2 -translate-x-1/2 items-center',
  };

  function resolveToastPosition(value: string | undefined): ToastPosition {
    return value && value in positionClasses ? (value as ToastPosition) : 'bottom-right';
  }

  const toastPosition = $derived(resolveToastPosition(settings.toast_position));
  const entersFromTop = $derived(toastPosition.startsWith('top'));

  const typeStyles: Record<ToastType, string> = {
    success:
      'background: var(--success-soft); color: var(--success); border-color: color-mix(in srgb, var(--success) 35%, transparent)',
    error:
      'background: var(--danger-soft); color: var(--danger); border-color: color-mix(in srgb, var(--danger) 35%, transparent)',
    warning:
      'background: var(--warning-soft); color: var(--warning); border-color: color-mix(in srgb, var(--warning) 35%, transparent)',
    info: 'background: var(--accent-soft); color: var(--accent); border-color: color-mix(in srgb, var(--accent) 35%, transparent)',
  };

  const typeIcons: Record<ToastType, string> = {
    success: 'M5 13l4 4L19 7',
    error: 'M6 18L18 6M6 6l12 12',
    warning:
      'M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L4.082 16.5c-.77.833.192 2.5 1.732 2.5z',
    info: 'M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z',
  };
</script>

<!-- Toast container (position configurable via toast_position setting) -->
{#if toasts.length > 0}
  <div
    class="fixed z-[100] flex max-w-[calc(100vw-3rem)] flex-col gap-2 pointer-events-none {positionClasses[
      toastPosition
    ]}"
  >
    {#each toasts as toast (toast.id)}
      <div
        class="pointer-events-auto flex items-center gap-2.5 px-4 py-2.5 rounded-lg border shadow-lg text-sm font-medium transition-all {entersFromTop
          ? 'animate-toast-in-top'
          : 'animate-toast-in'}"
        style={typeStyles[toast.type] || typeStyles.info}
        role="alert"
      >
        <svg class="w-4 h-4 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path
            stroke-linecap="round"
            stroke-linejoin="round"
            stroke-width="2"
            d={typeIcons[toast.type] || typeIcons.info}
          />
        </svg>
        <span>{toast.message}</span>
        <button
          class="toast-close ml-2 p-0.5 rounded transition-colors flex-shrink-0"
          onclick={() => removeToast(toast.id)}
          aria-label={t('common.close')}
        >
          <svg class="w-3.5 h-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M6 18L18 6M6 6l12 12"
            />
          </svg>
        </button>
      </div>
    {/each}
  </div>
{/if}

<style>
  @keyframes toast-in {
    from {
      opacity: 0;
      transform: translateY(1rem);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
  @keyframes toast-in-top {
    from {
      opacity: 0;
      transform: translateY(-1rem);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
  .animate-toast-in {
    animation: toast-in 0.25s ease-out;
  }
  .animate-toast-in-top {
    animation: toast-in-top 0.25s ease-out;
  }
  .toast-close:hover {
    background: color-mix(in srgb, currentColor 18%, transparent);
  }
</style>
