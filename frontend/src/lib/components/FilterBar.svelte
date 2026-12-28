<script lang="ts">
  import { onDestroy } from 'svelte';
  import {
    getFilters,
    setSearch,
    setDateFrom,
    setDateTo,
    setDatePreset,
    setCategoryIds,
    toggleCategoryId,
    setAssignee,
    ASSIGNEE_UNASSIGNED,
  } from '../stores/filters.svelte.ts';
  import Icon from '../ui/Icon.svelte';
  import DatePicker from '../ui/DatePicker.svelte';
  import { dismissable } from '../ui/dismissable';
  import { t } from '../i18n/index.svelte.ts';

  let {
    categories = [],
    assignees = [],
    onFilterChange = () => {},
  }: {
    categories?: { id: number; name: string; color: string; icon: string }[];
    assignees?: string[];
    onFilterChange?: () => void;
  } = $props();

  const filters = getFilters();
  let searchTimeout: ReturnType<typeof setTimeout> | undefined;
  let dateTimeout: ReturnType<typeof setTimeout> | undefined;
  let showDatePicker = $state(filters.date_preset === 'custom');
  let showCategoryDropdown = $state(false);

  function handlePresetChange(e: Event) {
    const val = (e.target as HTMLSelectElement).value;
    setDatePreset(val);
    showDatePicker = val === 'custom';
    clearTimeout(dateTimeout);
    dateTimeout = setTimeout(() => onFilterChange(), 300);
  }

  function handleSearch(e: Event) {
    const val = (e.target as HTMLInputElement).value;
    setSearch(val);
    clearTimeout(searchTimeout);
    searchTimeout = setTimeout(() => onFilterChange(), 300);
  }

  function handleDateChange() {
    clearTimeout(dateTimeout);
    dateTimeout = setTimeout(() => onFilterChange(), 500);
  }

  function handleCategoryToggle(id: number) {
    toggleCategoryId(id);
    onFilterChange();
  }

  function handleAssigneeChange(e: Event) {
    setAssignee((e.target as HTMLSelectElement).value);
    onFilterChange();
  }

  function handleClearSearch() {
    setSearch('');
    onFilterChange();
  }

  function clearAllFilters() {
    setSearch('');
    setDatePreset('');
    setCategoryIds([]);
    setAssignee('');
    showDatePicker = false;
    onFilterChange();
  }

  onDestroy(() => {
    clearTimeout(searchTimeout);
    clearTimeout(dateTimeout);
  });
</script>

<div class="card flex flex-wrap items-center gap-2.5 p-2.5" style="background: var(--bg-surface)">
  <!-- Search input -->
  <div class="relative min-w-[200px] flex-1">
    <span
      class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2"
      style="color: var(--text-muted)"
    >
      <Icon name="search" size={16} />
    </span>
    <input
      type="text"
      aria-label={t('filters.search')}
      data-search-input
      placeholder={t('filters.searchPlaceholder')}
      value={filters.search}
      oninput={handleSearch}
      class="input pr-8 pl-9"
    />
    {#if filters.search}
      <button
        type="button"
        class="icon-btn icon-btn-sm absolute top-1/2 right-1.5 -translate-y-1/2"
        onclick={handleClearSearch}
        aria-label={t('filters.clearSearch')}
      >
        <Icon name="x" size={14} />
      </button>
    {/if}
  </div>

  <!-- Date preset -->
  <select
    aria-label={t('filters.period')}
    value={filters.date_preset}
    onchange={handlePresetChange}
    class="select w-auto"
  >
    <option value="">{t('filters.allDates')}</option>
    <option value="today">{t('filters.today')}</option>
    <option value="this_week">{t('filters.thisWeek')}</option>
    <option value="this_month">{t('filters.thisMonth')}</option>
    <option value="last_month">{t('filters.lastMonth')}</option>
    <option value="custom">{t('filters.custom')}</option>
  </select>

  <!-- Custom date range -->
  {#if showDatePicker}
    <div class="w-40">
      <DatePicker
        value={filters.date_from}
        ariaLabel={t('filters.from')}
        onChange={(next) => {
          setDatePreset('custom');
          setDateFrom(next);
          handleDateChange();
        }}
      />
    </div>
    <span class="text-sm" style="color: var(--text-muted)">→</span>
    <div class="w-40">
      <DatePicker
        value={filters.date_to}
        ariaLabel={t('filters.to')}
        min={filters.date_from}
        align="right"
        onChange={(next) => {
          setDatePreset('custom');
          setDateTo(next);
          handleDateChange();
        }}
      />
    </div>
  {/if}

  <!-- Category multi-select -->
  <div
    class="relative"
    use:dismissable={{
      enabled: showCategoryDropdown,
      onDismiss: () => (showCategoryDropdown = false),
    }}
  >
    <button
      type="button"
      class="btn btn-secondary"
      aria-expanded={showCategoryDropdown}
      onclick={() => (showCategoryDropdown = !showCategoryDropdown)}
    >
      <Icon name="tag" size={15} />
      {t('filters.categories')}
      {#if filters.category_ids.length > 0}
        <span class="badge badge-accent">{filters.category_ids.length}</span>
      {/if}
    </button>

    {#if showCategoryDropdown}
      <div
        class="menu-surface absolute top-full right-0 z-20 mt-1 max-h-64 w-60 overflow-y-auto p-1.5"
      >
        {#if categories.length === 0}
          <p class="p-2 text-sm" style="color: var(--text-muted)">{t('task.noCategory')}</p>
        {:else}
          {#each categories as cat (cat.id)}
            <label class="menu-item cursor-pointer">
              <input
                type="checkbox"
                checked={filters.category_ids.includes(cat.id)}
                onchange={() => handleCategoryToggle(cat.id)}
                class="rounded"
              />
              <span
                class="inline-block h-2.5 w-2.5 flex-shrink-0 rounded-full"
                style="background-color: {cat.color}"
              ></span>
              <span>{cat.icon}</span>
              <span class="truncate">{cat.name}</span>
            </label>
          {/each}
        {/if}
      </div>
    {/if}
  </div>

  <!-- Assignee filter (free-form names derived from tasks; no assignees table) -->
  <select
    aria-label={t('filters.assignee')}
    value={filters.assignee}
    onchange={handleAssigneeChange}
    class="select w-auto"
  >
    <option value="">{t('filters.allAssignees')}</option>
    <option value={ASSIGNEE_UNASSIGNED}>{t('filters.unassigned')}</option>
    {#each assignees as name (name)}
      <option value={name}>{name}</option>
    {/each}
  </select>

  <!-- Active filters indicator -->
  {#if filters.search || filters.category_ids.length > 0 || filters.date_from || filters.date_to || filters.assignee}
    <button
      type="button"
      class="btn btn-ghost btn-sm"
      style="color: var(--danger)"
      onclick={clearAllFilters}
    >
      <Icon name="x" size={14} />
      {t('filters.clear')}
    </button>
  {/if}
</div>
