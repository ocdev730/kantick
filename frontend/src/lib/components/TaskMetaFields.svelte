<script lang="ts">
  import DatePicker from '../ui/DatePicker.svelte';
  import { formatDuration } from '../utils/duration';
  import { t } from '../i18n/index.svelte.ts';

  let {
    columns = [],
    categories = [],
    columnId = $bindable<number | undefined>(undefined),
    categoryId = $bindable<number>(1),
    startDate = $bindable(''),
    endDate = $bindable(''),
    totalSeconds = 0,
    durationFormat = '1h 30min',
    layout = 'grid',
    disabled = false,
    dateError = '',
    assignee = '',
  }: {
    columns?: { id: number; name: string; color: string }[];
    categories?: { id: number; name: string; color: string; icon: string }[];
    columnId?: number | undefined;
    categoryId?: number;
    startDate?: string;
    endDate?: string;
    totalSeconds?: number;
    durationFormat?: string;
    layout?: 'grid' | 'sidebar';
    disabled?: boolean;
    dateError?: string;
    assignee?: string;
  } = $props();

  const labelClass = 'mb-1 block text-xs font-medium';
</script>

<div class="space-y-4">
  <div class={layout === 'sidebar' ? 'space-y-4' : 'grid grid-cols-2 gap-4'}>
    <div>
      <label for="task-column" class={labelClass} style="color: var(--text-secondary)">
        {t('task.column')}
      </label>
      <select id="task-column" bind:value={columnId} class="select" {disabled}>
        <option value={undefined}>{t('task.backlogOption')}</option>
        {#each columns as col (col.id)}
          <option value={col.id}>{col.name}</option>
        {/each}
      </select>
    </div>
    <div>
      <label for="task-category" class={labelClass} style="color: var(--text-secondary)">
        {t('task.category')}
      </label>
      <select id="task-category" bind:value={categoryId} class="select" {disabled}>
        {#each categories as cat (cat.id)}
          <option value={cat.id}>{cat.icon} {cat.name}</option>
        {/each}
      </select>
    </div>
  </div>

  <div class={layout === 'sidebar' ? 'space-y-4' : 'grid grid-cols-2 gap-4'}>
    <div>
      <label for="task-start" class={labelClass} style="color: var(--text-secondary)">
        {t('task.startDate')}
      </label>
      <DatePicker
        id="task-start"
        bind:value={startDate}
        ariaLabel={t('task.startDate')}
        {disabled}
      />
    </div>
    <div>
      <label for="task-end" class={labelClass} style="color: var(--text-secondary)">
        {t('task.endDate')}
      </label>
      <DatePicker
        id="task-end"
        bind:value={endDate}
        ariaLabel={t('task.endDate')}
        min={startDate}
        invalid={Boolean(dateError)}
        {disabled}
      />
    </div>
  </div>
  {#if dateError}
    <p class="text-xs" role="alert" style="color: var(--danger)">{dateError}</p>
  {/if}

  {#if assignee}
    <div>
      <span id="task-assignee-label" class={labelClass} style="color: var(--text-secondary)">
        {t('task.assignee')}
      </span>
      <p
        id="task-assignee"
        class="input flex items-center"
        aria-labelledby="task-assignee-label"
        style="color: var(--text)"
      >
        {assignee}
      </p>
    </div>
  {/if}

  <div>
    <span id="task-duration-label" class={labelClass} style="color: var(--text-secondary)">
      {t('task.duration')}
    </span>
    <p
      id="task-duration"
      class="input flex items-center tabular-nums"
      aria-labelledby="task-duration-label"
      style="color: var(--text)"
    >
      {formatDuration(totalSeconds, durationFormat)}
    </p>
    <p class="mt-1 text-xs" style="color: var(--text-muted)">
      {t('task.durationReadOnlyHint')}
    </p>
  </div>
</div>
