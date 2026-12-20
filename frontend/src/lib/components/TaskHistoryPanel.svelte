<script lang="ts">
  import { models } from '../../lib/wailsjs/wailsjs/go/models';
  import { formatDateTime } from '../utils/dates';
  import { formatClock } from '../utils/duration';
  import Badge from '../ui/Badge.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    history = [],
    loadingHistory = false,
    documentMode = false,
  }: {
    history?: models.TaskChange[];
    loadingHistory?: boolean;
    documentMode?: boolean;
  } = $props();

  function fieldLabel(field: string): string {
    switch (field) {
      case 'title':
        return t('task.title');
      case 'column_id':
        return t('task.column');
      case 'category_id':
        return t('task.category');
      case 'start_date':
        return t('task.startDate');
      case 'end_date':
        return t('task.endDate');
      case 'total_seconds':
      case 'total_minutes':
        return t('task.duration');
      case 'position':
        return t('task.position');
      default:
        return field;
    }
  }

  function formatHistoryValue(field: string | undefined, value: string | undefined): string {
    if (!value) return t('task.emptyValue');
    if (field === 'total_seconds' || field === 'total_minutes') {
      const numeric = Number(value);
      if (Number.isFinite(numeric)) {
        return formatClock(field === 'total_seconds' ? numeric : numeric * 60);
      }
    }
    return value;
  }

  function changeTypeLabel(type: string): string {
    switch (type) {
      case 'create':
        return t('task.change.create');
      case 'update':
        return t('task.change.update');
      case 'move':
        return t('task.change.move');
      case 'reorder':
        return t('task.change.reorder');
      case 'archive':
        return t('task.change.archive');
      case 'unarchive':
      case 'restore':
        return t('task.change.restore');
      case 'duplicate':
        return t('task.change.duplicate');
      default:
        return type;
    }
  }
</script>

<div class="w-full {documentMode ? 'scroll-area p-4' : ''}">
  {#if loadingHistory}
    <div class="flex items-center justify-center py-10">
      <div
        class="h-6 w-6 animate-spin rounded-full border-2 border-[var(--accent)] border-t-transparent"
      ></div>
      <span class="ml-2 text-sm" style="color: var(--text-muted)">
        {t('task.historyLoading')}
      </span>
    </div>
  {:else if history.length === 0}
    <p class="py-10 text-center text-sm" style="color: var(--text-muted)">
      {t('task.historyEmpty')}
    </p>
  {:else}
    <div class="mx-auto max-w-3xl space-y-2">
      {#each history as entry (entry.id)}
        <div class="card p-3 text-sm">
          <div class="flex items-center gap-2">
            <span class="text-xs font-medium" style="color: var(--text-muted)">
              {formatDateTime(entry.changed_at ?? '')}
            </span>
            <Badge variant="neutral">{changeTypeLabel(entry.change_type)}</Badge>
          </div>
          {#if entry.field}
            {#if entry.field === 'description'}
              <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                {t('task.historyDescription')}
              </p>
            {:else}
              <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
                {fieldLabel(entry.field)}: {formatHistoryValue(entry.field, entry.old_value)} →
                {formatHistoryValue(entry.field, entry.new_value)}
              </p>
            {/if}
          {:else if entry.change_type === 'archive'}
            <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
              {t('task.historyArchived')}
            </p>
          {:else if entry.change_type === 'unarchive' || entry.change_type === 'restore'}
            <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
              {t('task.historyRestored')}
            </p>
          {:else if entry.change_type === 'duplicate'}
            <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
              {t('task.historyDuplicated')}
            </p>
          {:else if entry.change_type === 'create'}
            <p class="mt-1.5 text-xs" style="color: var(--text-secondary)">
              {t('task.historyCreated')}{entry.new_value ? `: ${entry.new_value}` : ''}
            </p>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
