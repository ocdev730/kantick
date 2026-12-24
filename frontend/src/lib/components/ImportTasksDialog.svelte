<script lang="ts">
  import * as AppBindings from '../../../bindings/task-todo/app';
  import type * as transfer from '../../../bindings/task-todo/internal/transfer';
  import { Dialogs } from '@wailsio/runtime';
  import Modal from '../ui/Modal.svelte';
  import Button from '../ui/Button.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';
  import { toastSuccess } from '../stores/toasts.svelte.ts';
  import { errorMessage } from '../utils/errors';

  let {
    open = false,
    onClose = () => {},
    onImported = () => {},
  }: {
    open?: boolean;
    onClose?: () => void;
    onImported?: () => void;
  } = $props();

  let filePath = $state('');
  let busy = $state(false);
  let previewing = $state(false);
  let error = $state('');
  let preview = $state<transfer.ImportSummary | null>(null);
  let result = $state<transfer.ImportSummary | null>(null);
  let previewSeq = 0;

  // Reset the dialog each time it opens.
  $effect(() => {
    if (open) {
      previewSeq += 1;
      filePath = '';
      busy = false;
      previewing = false;
      error = '';
      preview = null;
      result = null;
    }
  });

  // Auto-preview whenever a file is selected.
  $effect(() => {
    if (!open) return;
    const path = filePath;
    if (!path || result) return;
    const seq = ++previewSeq;
    previewing = true;
    error = '';
    preview = null;
    void AppBindings.ImportTasksZip(path, true)
      .then((summary) => {
        if (seq !== previewSeq) return;
        preview = summary;
        previewing = false;
      })
      .catch((e) => {
        if (seq !== previewSeq) return;
        error = errorMessage(e);
        preview = null;
        previewing = false;
      });
  });

  const fileName = $derived.by(() => {
    if (!filePath) return '';
    const parts = filePath.split(/[\\/]/);
    return parts[parts.length - 1] || filePath;
  });

  async function chooseFile() {
    error = '';
    try {
      const picked = await Dialogs.OpenFile({
        Title: t('transfer.importTitle'),
        CanChooseFiles: true,
        CanChooseDirectories: false,
        AllowsMultipleSelection: false,
        Filters: [{ DisplayName: 'KanTick tasks (*.zip)', Pattern: '*.zip' }],
        ButtonText: t('transfer.chooseFile'),
      });
      if (typeof picked === 'string' && picked && picked !== filePath) {
        result = null;
        filePath = picked;
      }
    } catch (e) {
      error = errorMessage(e);
    }
  }

  async function importNow() {
    if (!filePath || busy || !preview) return;
    busy = true;
    error = '';
    try {
      const summary = await AppBindings.ImportTasksZip(filePath, false);
      result = summary;
      toastSuccess(t('transfer.importDone', { tasks: summary.tasks_created }));
      onImported();
    } catch (e) {
      error = errorMessage(e);
    } finally {
      busy = false;
    }
  }
</script>

{#snippet statCard(label: string, value: string | number, hint?: string)}
  <div class="rounded-lg border p-3" style="border-color: var(--border)">
    <p class="text-[11px] font-medium tracking-wide uppercase" style="color: var(--text-muted)">
      {label}
    </p>
    <p class="mt-1 text-xl font-semibold tabular-nums" style="color: var(--text)">{value}</p>
    {#if hint}
      <p class="mt-0.5 text-[11px]" style="color: var(--text-muted)">{hint}</p>
    {/if}
  </div>
{/snippet}

<Modal {open} {onClose} size="md" ariaLabelledBy="import-tasks-title">
  <div class="flex max-h-[84vh] flex-col">
    <div class="flex items-start gap-3 px-6 pt-6">
      <div
        class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-xl"
        style="background: var(--accent-soft); color: var(--accent)"
      >
        <Icon name="upload" size={20} />
      </div>
      <div class="min-w-0 flex-1">
        <h2 id="import-tasks-title" class="text-base font-semibold" style="color: var(--text)">
          {t('transfer.importTitle')}
        </h2>
        <p class="mt-1 text-sm" style="color: var(--text-secondary)">
          {t('transfer.importHint')}
        </p>
      </div>
    </div>

    <div class="px-6">
      {#if result}
        <div
          class="mt-5 flex flex-col items-center rounded-xl border p-5 text-center"
          style="border-color: var(--border); background: var(--bg-subtle)"
        >
          <div
            class="flex h-11 w-11 items-center justify-center rounded-full"
            style="background: var(--accent-soft); color: var(--accent)"
          >
            <Icon name="check-circle" size={24} />
          </div>
          <h3 class="mt-3 text-base font-semibold" style="color: var(--text)">
            {t('transfer.importSuccess')}
          </h3>
          <p class="mt-1 text-sm" style="color: var(--text-secondary)">
            {t('transfer.importSuccessHint')}
          </p>
          <div class="mt-4 grid w-full grid-cols-2 gap-2">
            {@render statCard(t('transfer.summaryTasks'), result.tasks_created)}
            {@render statCard(
              t('transfer.summaryAttachments'),
              result.attachments_copied + result.attachments_skipped,
              result.attachments_skipped > 0
                ? t('transfer.reusedCount', { count: result.attachments_skipped })
                : undefined,
            )}
          </div>
          {#if result.missing_attachments?.length}
            <p class="mt-3 text-xs" style="color: var(--text-muted)">
              {t('transfer.summaryMissing')}: {result.missing_attachments.join(', ')}
            </p>
          {/if}
        </div>
      {:else}
        <button
          type="button"
          class="mt-5 flex w-full items-center gap-3 rounded-xl border border-dashed p-4 text-left transition-colors"
          style="border-color: var(--border-strong); background: var(--bg-subtle)"
          disabled={busy}
          onclick={chooseFile}
          data-autofocus
        >
          <span
            class="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-lg"
            style="background: var(--bg-surface); color: var(--text-secondary); border: 1px solid var(--border)"
          >
            <Icon name={filePath ? 'archive' : 'upload'} size={18} />
          </span>
          <span class="min-w-0 flex-1">
            <span class="block text-sm font-medium" style="color: var(--text)">
              {filePath ? fileName : t('transfer.chooseFile')}
            </span>
            <span class="mt-0.5 block truncate text-xs" style="color: var(--text-muted)">
              {filePath ? filePath : '.zip'}
            </span>
          </span>
          {#if filePath}
            <span class="badge flex-shrink-0">{t('transfer.changeFile')}</span>
          {/if}
        </button>

        {#if error}
          <div
            class="mt-3 flex items-start gap-2 rounded-lg px-3 py-2 text-sm"
            role="alert"
            style="background: var(--danger-soft); color: var(--danger)"
          >
            <Icon name="alert" size={15} />
            <span class="min-w-0 break-words">{error}</span>
          </div>
        {/if}

        {#if previewing}
          <div
            class="mt-4 flex items-center justify-center gap-2 text-sm"
            style="color: var(--text-muted)"
          >
            <span
              class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"
            ></span>
            {t('transfer.analyzing')}
          </div>
        {:else if preview}
          <div
            class="mt-4 rounded-xl border p-3"
            style="border-color: var(--border); background: var(--bg-subtle)"
          >
            <div
              class="flex items-center gap-1.5 text-xs font-medium tracking-wide uppercase"
              style="color: var(--text-muted)"
            >
              <Icon name="info" size={13} />
              {t('transfer.preview')}
            </div>
            <div class="mt-2 grid grid-cols-2 gap-2">
              {@render statCard(t('transfer.summaryTasks'), preview.tasks_created)}
              {@render statCard(
                t('transfer.summaryAttachments'),
                preview.attachments_copied + preview.attachments_skipped,
                preview.attachments_skipped > 0
                  ? t('transfer.reusedCount', { count: preview.attachments_skipped })
                  : undefined,
              )}
            </div>
            {#if preview.missing_attachments?.length}
              <p class="mt-2 text-xs" style="color: var(--text-muted)">
                {t('transfer.summaryMissing')}: {preview.missing_attachments.join(', ')}
              </p>
            {/if}
          </div>
        {/if}
      {/if}
    </div>

    <div
      class="mt-4 flex items-center justify-end gap-2 border-t px-6 py-4"
      style="border-color: var(--border)"
    >
      {#if result}
        <Button variant="primary" onclick={onClose}>{t('common.close')}</Button>
      {:else}
        <Button variant="secondary" onclick={onClose} disabled={busy}>{t('common.cancel')}</Button>
        <Button
          variant="primary"
          icon="upload"
          loading={busy}
          disabled={!filePath || !preview || previewing || busy}
          onclick={importNow}
        >
          {busy
            ? t('transfer.working')
            : (preview?.tasks_created ?? 0) === 1
              ? t('transfer.importButtonOne')
              : t('transfer.importButtonCount', { count: preview?.tasks_created ?? 0 })}
        </Button>
      {/if}
    </div>
  </div>
</Modal>
