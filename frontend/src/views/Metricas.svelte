<script lang="ts">
  import { onMount } from 'svelte';
  import * as App from '../../bindings/task-todo/app';
  import type * as models from '../../bindings/task-todo/internal/models';
  import { getSettingValue, getSettings } from '../lib/stores/settings.svelte.ts';
  import { updateSetting } from '../lib/services/settings';
  import { getRefreshRevision } from '../lib/stores/refresh.svelte.ts';
  import { jsonEqual } from '../lib/utils/equal';
  import { toastError } from '../lib/stores/toasts.svelte.ts';
  import BarChart from '../lib/charts/BarChart.svelte';
  import PieChart from '../lib/charts/PieChart.svelte';
  import Top5Chart from '../lib/charts/Top5Chart.svelte';
  import ExcesosPanel from '../lib/components/ExcesosPanel.svelte';
  import Icon from '../lib/ui/Icon.svelte';
  import DatePicker from '../lib/ui/DatePicker.svelte';
  import Button from '../lib/ui/Button.svelte';
  import Skeleton from '../lib/ui/Skeleton.svelte';
  import EmptyState from '../lib/ui/EmptyState.svelte';
  import { errorMessage } from '../lib/utils/errors';
  import { formatDate as formatDateValue, getDateRangeForPreset } from '../lib/utils/dates';
  import { formatHours } from '../lib/utils/duration';
  import { t } from '../lib/i18n/index.svelte.ts';

  let datePreset = $state('this_month');
  let includeBacklog = $state(false);
  let dateFrom = $state('');
  let dateTo = $state('');
  let showDatePicker = $state(false);
  let loading = $state(true);
  // Show the skeleton only when loading is slow; fast loads reveal content
  // directly with a simple fade instead of flashing a skeleton.
  let showSkeleton = $state(false);
  $effect(() => {
    if (!loading) {
      showSkeleton = false;
      return;
    }
    const timer = setTimeout(() => {
      showSkeleton = true;
    }, 160);
    return () => clearTimeout(timer);
  });
  let metrics: models.MetricsResponse | null = $state(null);
  let loadRevision = 0;

  const dateError = $derived(
    dateFrom && dateTo && dateTo < dateFrom ? t('filters.invalidRange') : '',
  );

  const settings = getSettings();
  const METRICS_FORMATS = [
    { value: 'default', key: 'metrics.formatDefault' as const },
    { value: '1h 30min', label: '1h 30min' },
    { value: '1:30', label: '1:30' },
    { value: '1:30:45', label: '1:30:45' },
    { value: '1.5h', label: '1.5h' },
    { value: '90min', label: '90min' },
  ];

  const hoursPerDay = $derived(() => {
    const val = getSettingValue(settings, 'hours_per_day', '8');
    return parseFloat(val) || 8;
  });

  const effectiveFormat = $derived.by(() => {
    const selected = getSettingValue(settings, 'metrics_format', 'default');
    return selected === 'default'
      ? getSettingValue(settings, 'duration_format', '1h 30min')
      : selected;
  });

  function formatHoursValue(hours: number): string {
    return formatHours(hours, effectiveFormat);
  }

  function applyPreset(preset: string) {
    if (preset === 'custom') {
      showDatePicker = true;
      return;
    }
    const range = getDateRangeForPreset(preset);
    if (range) {
      dateFrom = range.from;
      dateTo = range.to;
    }
    showDatePicker = false;
  }

  async function loadMetrics(showSkeleton = true) {
    if (!dateFrom || !dateTo || dateError) return;
    const revision = ++loadRevision;
    if (showSkeleton) loading = true;
    try {
      const result = await App.GetMetrics(dateFrom, dateTo, includeBacklog);
      if (revision !== loadRevision) return;
      // Avoid redrawing the charts when the metrics did not change.
      if (!jsonEqual(metrics, result)) metrics = result;
    } catch (e) {
      if (revision !== loadRevision) return;
      console.error('Error loading metrics:', e);
      toastError(t('toast.loadMetricsError', { message: errorMessage(e) }));
      metrics = null;
    } finally {
      if (revision === loadRevision) loading = false;
    }
  }

  function handlePresetChange(e: Event) {
    const val = (e.target as HTMLSelectElement).value;
    datePreset = val;
    applyPreset(val);
  }

  // Load metrics when dates or the backlog toggle change
  $effect(() => {
    if (dateFrom && dateTo && !dateError) {
      void loadMetrics();
    } else if (dateError) {
      loadRevision += 1;
      loading = false;
      metrics = null;
    }
  });

  // External refresh (`kantick refresh`): reload metrics in place without
  // replacing the page with the skeleton (keeps the date range and scroll).
  let seenRefreshRevision = getRefreshRevision();
  $effect(() => {
    const revision = getRefreshRevision();
    if (revision === seenRefreshRevision) return;
    seenRefreshRevision = revision;
    void loadMetrics(false);
  });

  // Set initial preset on mount
  onMount(() => {
    applyPreset(datePreset);
  });

  // Derived chart data
  const barChartData = $derived(() => {
    if (!metrics?.daily_breakdown) return { labels: [], values: [] };
    return {
      labels: metrics.daily_breakdown.map((d: models.DayHour) => d.date?.slice(5, 10) || ''),
      values: metrics.daily_breakdown.map((d: models.DayHour) => d.hours),
    };
  });

  const pieChartData = $derived(() => {
    if (!metrics?.category_distribution) return { labels: [], values: [], colors: [] };
    return {
      labels: metrics.category_distribution.map(
        (c: models.CategoryDist) => c.name || t('task.noCategory'),
      ),
      values: metrics.category_distribution.map((c: models.CategoryDist) => c.hours),
      colors: metrics.category_distribution.map((c: models.CategoryDist) => c.color || '#ccc'),
    };
  });

  const top5Data = $derived(() => {
    if (!metrics?.top_5) return { labels: [], values: [] };
    return {
      labels: metrics.top_5.map((t: models.TopTask) => t.title || 'Sin título'),
      values: metrics.top_5.map((t: models.TopTask) => t.hours),
    };
  });

  function formatDate(dateStr: string): string {
    return formatDateValue(dateStr);
  }
</script>

<div class="scroll-area page h-full space-y-5">
  <!-- Header -->
  <div class="page-header">
    <div>
      <h1 class="page-title"><Icon name="chart" size={22} /> {t('metrics.title')}</h1>
      <p class="page-subtitle">{t('metrics.subtitle')}</p>
    </div>

    <!-- Date range selector -->
    <div class="flex flex-wrap items-center gap-3">
      <label class="flex items-center gap-2 text-sm" style="color: var(--text-secondary)">
        <input type="checkbox" bind:checked={includeBacklog} style="accent-color: var(--accent)" />
        {t('metrics.includeBacklog')}
      </label>
      <label class="flex items-center gap-2 text-sm" style="color: var(--text-secondary)">
        {t('metrics.format')}
        <select
          aria-label={t('metrics.format')}
          class="select w-auto"
          value={getSettingValue(settings, 'metrics_format', 'default')}
          onchange={(e) =>
            void updateSetting('metrics_format', (e.target as HTMLSelectElement).value)}
        >
          {#each METRICS_FORMATS as fmt (fmt.value)}
            <option value={fmt.value}>{fmt.label ?? t(fmt.key)}</option>
          {/each}
        </select>
      </label>
      <select
        aria-label={t('filters.period')}
        value={datePreset}
        onchange={handlePresetChange}
        class="select w-auto"
      >
        <option value="today">{t('filters.today')}</option>
        <option value="this_week">{t('filters.thisWeek')}</option>
        <option value="this_month">{t('filters.thisMonth')}</option>
        <option value="last_month">{t('filters.lastMonth')}</option>
        <option value="custom">{t('filters.custom')}</option>
      </select>

      {#if showDatePicker}
        <div class="w-40">
          <DatePicker
            ariaLabel={t('filters.from')}
            bind:value={dateFrom}
            invalid={Boolean(dateError)}
          />
        </div>
        <span class="text-sm" style="color: var(--text-muted)">→</span>
        <div class="w-40">
          <DatePicker
            ariaLabel={t('filters.to')}
            bind:value={dateTo}
            min={dateFrom}
            invalid={Boolean(dateError)}
            align="right"
          />
        </div>
      {/if}
    </div>
  </div>
  {#if dateError}
    <p class="text-sm" role="alert" style="color: var(--danger)">{dateError}</p>
  {/if}

  {#if loading}
    {#if showSkeleton}
      <div class="view-reveal space-y-5">
        <div class="card flex items-center gap-4 p-6">
          <Skeleton width="2.75rem" height="2.75rem" />
          <div class="flex-1 space-y-2">
            <Skeleton width="7rem" height="0.8rem" />
            <Skeleton width="4rem" height="2rem" />
          </div>
        </div>
        <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
          <div class="card p-5"><Skeleton height="14rem" /></div>
          <div class="card p-5"><Skeleton height="14rem" /></div>
        </div>
      </div>
    {/if}
  {:else if !metrics}
    <EmptyState icon="chart" title={t('metrics.noData')} description={t('metrics.noDataHint')}>
      {#snippet action()}
        <Button variant="primary" icon="refresh" onclick={() => loadMetrics()}>
          {t('common.retry')}
        </Button>
      {/snippet}
    </EmptyState>
  {:else}
    <div class="view-reveal space-y-5">
      <!-- Total general -->
      <div class="card flex flex-col justify-between gap-4 p-6 sm:flex-row sm:items-center">
        <div class="flex items-center gap-4">
          <div
            class="flex h-12 w-12 items-center justify-center rounded-xl"
            style="background: var(--accent-soft); color: var(--accent)"
          >
            <Icon name="clock" size={24} />
          </div>
          <div>
            <p
              class="text-xs font-semibold tracking-wide uppercase"
              style="color: var(--text-muted)"
            >
              {t('metrics.totalHours')}
            </p>
            <p
              class="mt-0.5 text-4xl font-bold tracking-tight tabular-nums"
              style="color: var(--text)"
            >
              {formatHoursValue(metrics.total_hours)}
            </p>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <span class="badge">
            {includeBacklog ? t('metrics.boardAndBacklog') : t('metrics.onlyBoard')}
          </span>
          <span class="badge">
            <Icon name="calendar" size={13} />
            {dateFrom ? formatDate(dateFrom) : ''} — {dateTo ? formatDate(dateTo) : ''}
          </span>
        </div>
      </div>

      <!-- Charts grid -->
      <div class="grid grid-cols-1 gap-5 lg:grid-cols-2">
        <!-- Hours per day bar chart -->
        <div class="card p-4">
          <h3 class="mb-3 text-sm font-semibold" style="color: var(--text)">
            {t('metrics.hoursPerDay')}
          </h3>
          {#if barChartData().labels.length > 0}
            <BarChart
              data={barChartData()}
              height={220}
              format={effectiveFormat}
              formatValue={formatHoursValue}
            />
          {:else}
            <p class="py-12 text-center text-sm" style="color: var(--text-muted)">
              {t('metrics.noDataPeriod')}
            </p>
          {/if}
        </div>

        <!-- Category distribution pie chart -->
        <div class="card p-4">
          <h3 class="mb-3 text-sm font-semibold" style="color: var(--text)">
            {t('metrics.categoryDistribution')}
          </h3>
          {#if pieChartData().labels.length > 0}
            <PieChart
              data={pieChartData()}
              format={effectiveFormat}
              formatValue={formatHoursValue}
            />
          {:else}
            <p class="py-16 text-center text-sm" style="color: var(--text-muted)">
              {t('metrics.noDataPeriod')}
            </p>
          {/if}
        </div>
      </div>

      <!-- Top 5 tasks -->
      <div class="card p-4">
        <h3 class="mb-3 text-sm font-semibold" style="color: var(--text)">
          {t('metrics.topTasks')}
        </h3>
        {#if top5Data().labels.length > 0}
          <Top5Chart data={top5Data()} format={effectiveFormat} formatValue={formatHoursValue} />
        {:else}
          <p class="py-12 text-center text-sm" style="color: var(--text-muted)">
            {t('metrics.noDataPeriod')}
          </p>
        {/if}
      </div>

      <!-- ExcesosPanel -->
      <div class="card p-4">
        <h3 class="mb-3 text-sm font-semibold" style="color: var(--text)">{t('metrics.excess')}</h3>
        <ExcesosPanel
          excessTasks={metrics.excess_tasks || []}
          excessDays={metrics.excess_days || []}
          hoursPerDay={hoursPerDay()}
          formatValue={formatHoursValue}
        />
      </div>
    </div>
  {/if}
</div>
