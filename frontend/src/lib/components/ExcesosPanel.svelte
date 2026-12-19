<script lang="ts">
  import { formatDate } from '../utils/dates';
  import { t } from '../i18n/index.svelte.ts';

  interface ExcessTask {
    id: number;
    title: string;
    start_date: string;
    end_date: string;
    total_hours: number;
    daily_avg: number;
    excess_hours: number;
  }

  interface ExcessDay {
    date: string;
    total_hours: number;
    excess_hours: number;
  }

  let {
    excessTasks = [],
    excessDays = [],
    hoursPerDay = 8,
    formatValue = (hours: number) => `${hours.toFixed(1)}h`,
  }: {
    excessTasks?: ExcessTask[];
    excessDays?: ExcessDay[];
    hoursPerDay?: number;
    formatValue?: (hours: number) => string;
  } = $props();

  const totalExcessTasks = $derived(excessTasks.reduce((sum, t) => sum + t.excess_hours, 0));
  const totalExcessDays = $derived(excessDays.reduce((sum, d) => sum + d.excess_hours, 0));
</script>

<div class="space-y-6">
  <!-- Total accumulated excess -->
  <div
    class="rounded-lg border p-4"
    style="background: var(--danger-soft); border-color: color-mix(in srgb, var(--danger) 30%, transparent)"
  >
    <div class="flex items-center justify-between">
      <span class="text-sm font-medium" style="color: var(--danger)">{t('excess.daysTotal')}</span>
      <span class="text-xl font-bold tabular-nums" style="color: var(--danger)">
        {formatValue(totalExcessDays)}
      </span>
    </div>
    <p class="mt-1 text-xs" style="color: var(--text-secondary)">
      {t('excess.limit', { hours: formatValue(hoursPerDay) })}
    </p>
  </div>

  <!-- Excess tasks section -->
  {#if excessTasks.length > 0}
    <div>
      <h3 class="mb-2 text-sm font-semibold" style="color: var(--text)">
        {t('excess.tasksTitle', { count: excessTasks.length })}
      </h3>
      <div class="overflow-x-auto">
        <table class="w-full border-collapse text-xs">
          <thead>
            <tr style="background: var(--bg-subtle); color: var(--text-muted)">
              <th class="px-2 py-1.5 text-left font-medium">{t('excess.name')}</th>
              <th class="px-2 py-1.5 text-left font-medium">{t('excess.range')}</th>
              <th class="px-2 py-1.5 text-right font-medium">{t('excess.totalHours')}</th>
              <th class="px-2 py-1.5 text-right font-medium">{t('excess.dailyAvg')}</th>
              <th class="px-2 py-1.5 text-right font-medium">{t('excess.excess')}</th>
            </tr>
          </thead>
          <tbody>
            {#each excessTasks as task (task.id)}
              <tr class="border-t" style="border-color: var(--border)">
                <td
                  class="max-w-40 truncate px-2 py-1.5"
                  style="color: var(--text)"
                  title={task.title}
                >
                  {task.title}
                </td>
                <td class="px-2 py-1.5 whitespace-nowrap" style="color: var(--text-muted)">
                  {formatDate(task.start_date)} → {formatDate(task.end_date)}
                </td>
                <td class="px-2 py-1.5 text-right tabular-nums" style="color: var(--text)">
                  {formatValue(task.total_hours)}
                </td>
                <td class="px-2 py-1.5 text-right tabular-nums" style="color: var(--text)">
                  {formatValue(task.daily_avg)}
                </td>
                <td
                  class="px-2 py-1.5 text-right font-medium tabular-nums"
                  style="color: var(--danger)"
                >
                  +{formatValue(task.excess_hours)}
                </td>
              </tr>
            {/each}
          </tbody>
          <tfoot>
            <tr style="background: var(--danger-soft)">
              <td
                colspan="4"
                class="px-2 py-1.5 text-right text-xs font-medium"
                style="color: var(--danger)"
              >
                {t('excess.tasksTotal')}
              </td>
              <td
                class="px-2 py-1.5 text-right font-medium tabular-nums"
                style="color: var(--danger)"
              >
                +{formatValue(totalExcessTasks)}
              </td>
            </tr>
          </tfoot>
        </table>
      </div>
    </div>
  {/if}

  <!-- Excess days section -->
  {#if excessDays.length > 0}
    <div>
      <h3 class="mb-2 text-sm font-semibold" style="color: var(--text)">
        {t('excess.daysTitle', { count: excessDays.length })}
      </h3>
      <div class="overflow-x-auto">
        <table class="w-full border-collapse text-xs">
          <thead>
            <tr style="background: var(--bg-subtle); color: var(--text-muted)">
              <th class="px-2 py-1.5 text-left font-medium">{t('excess.date')}</th>
              <th class="px-2 py-1.5 text-right font-medium">{t('excess.totalHours')}</th>
              <th class="px-2 py-1.5 text-right font-medium">{t('excess.excess')}</th>
            </tr>
          </thead>
          <tbody>
            {#each excessDays as day (day.date)}
              <tr class="border-t" style="border-color: var(--border)">
                <td class="px-2 py-1.5" style="color: var(--text)">{formatDate(day.date)}</td>
                <td class="px-2 py-1.5 text-right tabular-nums" style="color: var(--text)">
                  {formatValue(day.total_hours)}
                </td>
                <td
                  class="px-2 py-1.5 text-right font-medium tabular-nums"
                  style="color: var(--danger)"
                >
                  +{formatValue(day.excess_hours)}
                </td>
              </tr>
            {/each}
          </tbody>
          <tfoot>
            <tr style="background: var(--danger-soft)">
              <td class="px-2 py-1.5 text-right text-xs font-medium" style="color: var(--danger)">
                {t('excess.daysTotalRow')}
              </td>
              <td></td>
              <td
                class="px-2 py-1.5 text-right font-medium tabular-nums"
                style="color: var(--danger)"
              >
                +{formatValue(totalExcessDays)}
              </td>
            </tr>
          </tfoot>
        </table>
      </div>
    </div>
  {/if}

  {#if excessTasks.length === 0 && excessDays.length === 0}
    <p class="text-sm" style="color: var(--text-muted)">{t('excess.none')}</p>
  {/if}
</div>
