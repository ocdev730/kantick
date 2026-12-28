<script lang="ts">
  import { formatDate } from '../utils/dates';
  import TaskTimeControls from './TaskTimeControls.svelte';
  import WarningBadge from './WarningBadge.svelte';
  import Icon from '../ui/Icon.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import { dismissable } from '../ui/dismissable';
  import { portal } from '../ui/portal';
  import { anchored } from '../ui/anchored';
  import { t } from '../i18n/index.svelte.ts';

  interface TaskCardData {
    id: number;
    title: string;
    category_id: number;
    category_name: string;
    category_color: string;
    assignee?: string;
    start_date: string;
    end_date: string;
    total_seconds: number;
    daily_avg: number;
    column_id?: number | null;
    archived?: boolean;
  }

  let {
    task,
    durationFormat = '1h 30min',
    hoursPerDay = 8,
    onClick = () => {},
    onMoveToBoard,
    onMoveToBacklog,
    columns = [],
    onArchive,
    onRestore,
    onDuplicate,
    onDelete,
    onEdit,
    onTimeChanged,
  }: {
    task: TaskCardData;
    durationFormat?: string;
    hoursPerDay?: number;
    onClick?: () => void;
    onMoveToBoard?: (columnId: number) => void;
    onMoveToBacklog?: () => void;
    columns?: { id: number; name: string; color: string }[];
    onArchive?: () => void;
    onRestore?: () => void;
    onDuplicate?: () => void;
    onDelete?: () => void;
    onEdit?: () => void;
    onTimeChanged?: () => void;
  } = $props();

  let showMenu = $state(false);
  let showMoveDropdown = $state(false);
  let menuButton = $state<HTMLElement | null>(null);
  let menuEl = $state<HTMLDivElement | null>(null);
  let moveButton = $state<HTMLButtonElement | null>(null);
  let moveEl = $state<HTMLDivElement | null>(null);

  const exceedsLimit = $derived(task.daily_avg > hoursPerDay);

  const MAX_TITLE_CHARS = 40;

  function truncateTitle(title: string): string {
    const chars = Array.from(title);
    if (chars.length <= MAX_TITLE_CHARS) return title;
    const clipped = chars.slice(0, MAX_TITLE_CHARS).join('');
    const trimmed = clipped.trimEnd();
    return `${trimmed || clipped}...`;
  }

  const dateLabel = $derived(() => {
    const start = formatDate(task.start_date);
    const end = formatDate(task.end_date);
    if (!start && !end) return '';
    if (start === end) return start;
    return `${start} → ${end}`;
  });

  function handleMenuToggle(e: Event) {
    e.stopPropagation();
    showMenu = !showMenu;
    showMoveDropdown = false;
  }

  function handleMoveClick(e: Event) {
    e.stopPropagation();
    showMoveDropdown = !showMoveDropdown;
    showMenu = false;
  }

  function handleMoveToBoard(columnId: number) {
    showMoveDropdown = false;
    onMoveToBoard?.(columnId);
  }

  function handleRestore(e: Event) {
    e.stopPropagation();
    showMenu = false;
    onRestore?.();
  }

  function handleMoveToBacklog(e: Event) {
    e.stopPropagation();
    showMenu = false;
    onMoveToBacklog?.();
  }

  function handleArchive(e: Event) {
    e.stopPropagation();
    showMenu = false;
    onArchive?.();
  }

  function handleDuplicate(e: Event) {
    e.stopPropagation();
    showMenu = false;
    onDuplicate?.();
  }

  function handleDelete(e: Event) {
    e.stopPropagation();
    showMenu = false;
    onDelete?.();
  }

  function handleEdit(e: Event) {
    e.stopPropagation();
    showMenu = false;
    onEdit?.();
  }
</script>

<div class="card card-hover relative flex h-full flex-col p-3">
  <!-- Header: title + menu -->
  <div class="flex items-start justify-between gap-2">
    <button
      type="button"
      class="min-w-0 flex-1 rounded-sm text-left"
      aria-label={t('card.open', { title: task.title })}
      onclick={onClick}
    >
      <h3 class="break-words text-sm font-medium leading-snug" style="color: var(--text)">
        {truncateTitle(task.title)}
      </h3>
    </button>
    <div
      bind:this={menuButton}
      class="relative -mr-1 -mt-1 flex flex-shrink-0 items-center gap-0.5"
      use:dismissable={{
        enabled: showMenu,
        onDismiss: () => (showMenu = false),
        extra: () => menuEl,
      }}
    >
      {#if onEdit}
        <IconButton
          icon="pencil"
          label={t('card.edit', { title: task.title })}
          title={t('common.edit')}
          small
          onclick={handleEdit}
        />
      {/if}
      <IconButton
        icon="more"
        label={t('common.menu')}
        title={t('common.moreActions')}
        small
        onclick={handleMenuToggle}
      />

      {#if showMenu}
        <div
          bind:this={menuEl}
          class="menu-surface fixed z-20 w-40 max-w-[calc(100vw-1rem)]"
          use:portal
          use:anchored={{ anchor: menuButton, align: 'right', offset: 4 }}
        >
          {#if onMoveToBacklog}
            <button class="menu-item" onclick={handleMoveToBacklog}>
              <Icon name="inbox" size={15} />
              {t('card.moveToBacklog')}
            </button>
          {/if}
          {#if onRestore}
            <button class="menu-item" onclick={handleRestore}>
              <Icon name="refresh" size={15} />
              {t('common.restore')}
            </button>
          {/if}
          {#if onArchive}
            <button class="menu-item" onclick={handleArchive}>
              <Icon name="archive" size={15} />
              {t('common.archive')}
            </button>
          {/if}
          {#if onDuplicate}
            <button class="menu-item" onclick={handleDuplicate}>
              <Icon name="copy" size={15} />
              {t('common.duplicate')}
            </button>
          {/if}
          {#if onDelete}
            <button class="menu-item danger" onclick={handleDelete}>
              <Icon name="trash" size={15} />
              {t('common.delete')}
            </button>
          {/if}
        </div>
      {/if}
    </div>
  </div>

  <!-- Category + metadata + hours (clickable area) -->
  <button type="button" class="mt-2 block w-full text-left" onclick={onClick} tabindex="-1">
    <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs">
      {#if task.category_name}
        <span class="inline-flex items-center gap-1.5" style="color: var(--text-secondary)">
          <span
            class="inline-block h-2 w-2 flex-shrink-0 rounded-full"
            style="background-color: {task.category_color || '#9ca3af'}"
          ></span>
          {task.category_name}
        </span>
      {/if}
      {#if task.assignee}
        <span
          class="inline-flex items-center gap-1"
          style="color: var(--text-secondary)"
          title={t('task.assignee')}
        >
          <Icon name="tag" size={12} />
          {task.assignee}
        </span>
      {/if}
      {#if dateLabel()}
        <span class="inline-flex items-center gap-1" style="color: var(--text-muted)">
          <Icon name="calendar" size={13} />
          {dateLabel()}
        </span>
      {/if}
    </div>
  </button>

  <div class="mt-2 flex items-center justify-between gap-2">
    <TaskTimeControls
      taskId={task.id}
      title={task.title}
      baseSeconds={task.total_seconds}
      {durationFormat}
      onChanged={onTimeChanged}
    />
    <WarningBadge show={exceedsLimit} text="" />
  </div>

  <!-- Move to board button (for backlog tasks without column_id) -->
  {#if !task.column_id && !task.archived && onMoveToBoard && columns.length > 0}
    <div
      class="relative mt-3"
      use:dismissable={{
        enabled: showMoveDropdown,
        onDismiss: () => (showMoveDropdown = false),
        extra: () => moveEl,
      }}
    >
      <button
        bind:this={moveButton}
        class="btn btn-secondary btn-sm w-full border-dashed"
        style="color: var(--accent); border-color: var(--accent-border)"
        aria-expanded={showMoveDropdown}
        onclick={handleMoveClick}
      >
        {t('card.moveToBoard')}
      </button>

      {#if showMoveDropdown}
        <div
          bind:this={moveEl}
          class="menu-surface fixed z-20 w-44 max-w-[calc(100vw-1rem)]"
          use:portal
          use:anchored={{ anchor: moveButton, align: 'left', offset: 4 }}
        >
          {#each columns as col (col.id)}
            <button class="menu-item" onclick={() => handleMoveToBoard(col.id)}>
              <span
                class="inline-block h-2.5 w-2.5 flex-shrink-0 rounded-full"
                style="background-color: {col.color}"
              ></span>
              {col.name}
            </button>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>
