<script lang="ts">
  import RichEditor from './RichEditor.svelte';
  import TaskMetaFields from './TaskMetaFields.svelte';
  import Icon from '../ui/Icon.svelte';
  import { t } from '../i18n/index.svelte.ts';

  let {
    documentMode = false,
    readOnly = false,
    title = $bindable(''),
    description = $bindable(''),
    columnId = $bindable<number | undefined>(undefined),
    categoryId = $bindable(1),
    startDate = $bindable(''),
    endDate = $bindable(''),
    columns = [],
    categories = [],
    totalSeconds = 0,
    durationFormat = '1h 30min',
    showWarning = false,
    dailyAverage = 0,
    hoursPerDay = 8,
    dateError = '',
    assignee = '',
  }: {
    documentMode?: boolean;
    readOnly?: boolean;
    title?: string;
    description?: string;
    columnId?: number | undefined;
    categoryId?: number;
    startDate?: string;
    endDate?: string;
    columns?: { id: number; name: string; color: string }[];
    categories?: { id: number; name: string; color: string; icon: string }[];
    totalSeconds?: number;
    durationFormat?: string;
    showWarning?: boolean;
    dailyAverage?: number;
    hoursPerDay?: number;
    dateError?: string;
    assignee?: string;
  } = $props();

  let toolbarHost = $state<HTMLDivElement | null>(null);
  let titleTextarea = $state<HTMLTextAreaElement | null>(null);

  $effect(() => {
    void title;
    if (!documentMode || !titleTextarea) return;
    titleTextarea.style.height = 'auto';
    titleTextarea.style.height = `${titleTextarea.scrollHeight}px`;
  });
</script>

<div
  class={documentMode ? 'scroll-area min-w-0 flex-1' : 'min-w-0'}
  style={documentMode ? 'background: var(--bg-subtle)' : ''}
>
  {#if documentMode && !readOnly}
    <div
      bind:this={toolbarHost}
      data-doc-toolbar
      class="sticky top-0 z-20 w-full"
      style="background: var(--bg-subtle)"
    ></div>
  {/if}
  <div
    class={documentMode
      ? 'card mx-auto my-6 min-h-[calc(100%-3rem)] max-w-[52rem] px-8 py-8 md:px-12 md:py-10'
      : ''}
    style={documentMode ? 'background: #f3f4f6; color: #111827' : ''}
  >
    <div class={documentMode ? 'mb-4' : ''}>
      <label
        for="task-title"
        class={documentMode ? 'sr-only' : 'mb-1 block text-xs font-medium'}
        style={documentMode ? '' : 'color: var(--text-secondary)'}
      >
        {t('task.title')}
      </label>
      {#if documentMode}
        <textarea
          id="task-title"
          rows="1"
          bind:value={title}
          bind:this={titleTextarea}
          readonly={readOnly}
          placeholder={t('task.titlePlaceholder')}
          class="w-full resize-none overflow-hidden border-0 border-b bg-transparent px-0 pb-2 text-3xl leading-tight font-bold tracking-tight break-words focus:border-[var(--accent)] focus:outline-none focus:ring-0"
          style={`color: #111827; border-color: #d1d5db${readOnly ? '; caret-color: transparent' : ''}`}
        ></textarea>
      {:else}
        <input
          id="task-title"
          type="text"
          bind:value={title}
          readonly={readOnly}
          placeholder={t('task.titlePlaceholder')}
          class="input"
        />
      {/if}
    </div>

    <div>
      {#if !documentMode}
        <label
          for="task-description"
          class="mb-1 block text-xs font-medium"
          style="color: var(--text-secondary)"
        >
          {t('task.description')}
        </label>
      {/if}
      <RichEditor
        bind:value={description}
        id="task-description"
        ariaLabel={t('task.description')}
        placeholder={t('editor.placeholder')}
        variant={documentMode ? 'document' : 'compact'}
        readonly={readOnly}
        toolbarTarget={documentMode && !readOnly ? toolbarHost : undefined}
      />
    </div>
  </div>
</div>

<aside
  class={documentMode ? 'scroll-area w-72 flex-shrink-0 border-l p-4' : ''}
  style={documentMode ? 'border-color: var(--border); background: var(--bg-subtle)' : ''}
>
  {#if documentMode}
    <h3
      class="mb-3 flex items-center gap-1.5 text-xs font-semibold tracking-wide uppercase"
      style="color: var(--text-muted)"
    >
      <Icon name="info" size={14} />
      {t('task.details')}
    </h3>
  {/if}
  {#if showWarning}
    <div
      class="mb-4 flex items-start gap-2 rounded-lg border p-3 text-sm"
      style="border-color: color-mix(in srgb, var(--warning) 35%, transparent); background: var(--warning-soft); color: var(--warning)"
    >
      <Icon name="alert" size={16} class="mt-0.5" />
      <span>{t('task.overLimit', { avg: dailyAverage.toFixed(1), hours: hoursPerDay })}</span>
    </div>
  {/if}
  <TaskMetaFields
    bind:columnId
    bind:categoryId
    bind:startDate
    bind:endDate
    {totalSeconds}
    {columns}
    {categories}
    {assignee}
    {durationFormat}
    layout={documentMode ? 'sidebar' : 'grid'}
    disabled={readOnly}
    dateError={readOnly ? '' : dateError}
  />
</aside>
