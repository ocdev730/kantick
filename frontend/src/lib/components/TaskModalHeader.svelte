<script lang="ts">
  import * as models from '../../../bindings/task-todo/internal/models';
  import Badge from '../ui/Badge.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import TaskTimeControls from './TaskTimeControls.svelte';
  import { t } from '../i18n/index.svelte.ts';

  type Tab = 'edit' | 'history' | 'time';

  let {
    task,
    taskTitle = '',
    readOnly = false,
    documentMode = false,
    dirty = false,
    activeTab = 'edit',
    durationFormat = '1h 30min',
    formTotalSeconds = 0,
    onTimeChanged = () => {},
    onTabChange = (_tab: Tab) => {},
    onToggleFullscreen = () => {},
    onRequestClose = () => {},
  }: {
    task?: models.BoardTask | null;
    taskTitle?: string;
    readOnly?: boolean;
    documentMode?: boolean;
    dirty?: boolean;
    activeTab?: Tab;
    durationFormat?: string;
    formTotalSeconds?: number;
    onTimeChanged?: () => void;
    onTabChange?: (tab: Tab) => void;
    onToggleFullscreen?: () => void;
    onRequestClose?: () => void;
  } = $props();

  const tabClass = (tab: Tab) =>
    `border-b-2 px-1 py-2.5 text-sm font-medium transition-colors ${
      activeTab === tab
        ? 'border-[var(--accent)] text-[var(--accent)]'
        : 'border-transparent hover:text-[var(--text)]'
    }`;
</script>

<div
  class="flex flex-shrink-0 items-center justify-between gap-3 border-b px-4 py-3"
  style="border-color: var(--border)"
>
  <div class="flex min-w-0 items-center gap-2">
    <h2
      id="task-modal-title"
      class="{documentMode ? 'break-words' : 'truncate'} text-base font-semibold"
      style="color: var(--text)"
      title={task ? taskTitle || task.title : undefined}
    >
      {!task ? t('task.new') : taskTitle || task.title}
    </h2>
    {#if readOnly}
      <Badge variant="neutral">{t('task.readOnly')}</Badge>
    {:else if task}
      <Badge variant={dirty ? 'warning' : 'success'}>
        {dirty ? t('task.unsaved') : t('task.noChanges')}
      </Badge>
    {/if}
  </div>
  <div class="flex items-center gap-1">
    {#if task && documentMode}
      <TaskTimeControls
        taskId={task.id}
        title={task.title}
        baseSeconds={formTotalSeconds}
        {durationFormat}
        showQuickAdd={false}
        alwaysClock
        onChanged={onTimeChanged}
      />
    {/if}
    {#if task}
      <IconButton
        icon={documentMode ? 'minimize' : 'maximize'}
        label={documentMode ? t('task.exitFullscreen') : t('task.fullscreen')}
        active={documentMode}
        onclick={onToggleFullscreen}
      />
    {/if}
    <IconButton icon="x" label={t('common.close')} onclick={onRequestClose} />
  </div>
</div>

{#if task}
  <div class="flex flex-shrink-0 gap-4 border-b px-4" style="border-color: var(--border)">
    <button
      class={tabClass('edit')}
      style={activeTab === 'edit' ? '' : 'color: var(--text-muted)'}
      onclick={() => onTabChange('edit')}
    >
      {t('task.tabEdit')}
    </button>
    <button
      class={tabClass('history')}
      style={activeTab === 'history' ? '' : 'color: var(--text-muted)'}
      onclick={() => onTabChange('history')}
    >
      {t('task.tabHistory')}
    </button>
    <button
      class={tabClass('time')}
      style={activeTab === 'time' ? '' : 'color: var(--text-muted)'}
      onclick={() => onTabChange('time')}
    >
      {t('task.tabTime')}
    </button>
  </div>
{/if}
