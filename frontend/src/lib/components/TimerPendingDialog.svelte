<script lang="ts">
  import ConfirmDialog from './ConfirmDialog.svelte';
  import {
    cancelPendingTimer,
    commitPendingTimer,
    getPendingTimer,
  } from '../stores/timer.svelte.ts';
  import { formatClock } from '../utils/duration';
  import { t } from '../i18n/index.svelte.ts';

  // Global confirmation for a stopped timer: it lives outside the card so
  // unmounting the card (filters, pagination, modal close) cannot lose it.
  let busy = $state(false);
  const pending = $derived(getPendingTimer());

  async function confirm(): Promise<void> {
    if (!pending || busy) return;
    busy = true;
    try {
      // A failed save keeps the pending session, so the dialog stays open.
      await commitPendingTimer(pending);
    } finally {
      busy = false;
    }
  }
</script>

<ConfirmDialog
  open={pending !== null}
  title={t('timer.confirmTitle')}
  message={t('timer.confirmMessage', { time: formatClock(pending?.preview.totalSeconds ?? 0) })}
  confirmText={t('timer.confirmTitle')}
  cancelText={t('common.cancel')}
  onConfirm={() => void confirm()}
  onCancel={cancelPendingTimer}
/>
