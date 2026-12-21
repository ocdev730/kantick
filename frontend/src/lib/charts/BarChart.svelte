<script lang="ts">
  import { untrack } from 'svelte';
  import {
    Chart,
    BarController,
    BarElement,
    CategoryScale,
    LinearScale,
    Tooltip,
    Legend,
    type ChartOptions,
  } from 'chart.js';
  import { getTheme, getThemeRevision } from '../stores/theme.svelte.ts';
  import { getChartThemeColors, withAlpha } from './chartTheme';
  import { t } from '../i18n/index.svelte.ts';

  Chart.register(BarController, BarElement, CategoryScale, LinearScale, Tooltip, Legend);

  let {
    data,
    height = 200,
    format = '',
    formatValue = (value: number) => `${value.toFixed(1)}h`,
  }: {
    data: { labels: string[]; values: number[] };
    height?: number;
    /** Selected duration format; a change recreates the chart with fresh callbacks. */
    format?: string;
    formatValue?: (value: number) => string;
  } = $props();

  let canvasEl: HTMLCanvasElement;
  let chartInstance: Chart | null = null;

  // Create/destroy the chart instance once the canvas is mounted.
  $effect(() => {
    if (!canvasEl) return;
    // Tooltip/axis callbacks close over formatValue, so recreate the chart when
    // the selected format changes instead of keeping the old closures.
    void format;
    const initial = untrack(() => ({
      labels: data.labels,
      values: data.values,
      colors: getChartThemeColors(),
    }));
    chartInstance = new Chart(canvasEl, {
      type: 'bar',
      data: {
        labels: initial.labels,
        datasets: [
          {
            label: t('chart.hours'),
            data: initial.values,
            backgroundColor: withAlpha(initial.colors.accent, 0.6),
            borderColor: initial.colors.accent,
            borderWidth: 1,
            borderRadius: 3,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { display: false },
          tooltip: {
            callbacks: {
              label: (ctx) => formatValue(ctx.parsed.y ?? 0),
            },
          },
        },
        scales: {
          x: {
            ticks: {
              maxRotation: 45,
              autoSkip: true,
              maxTicksLimit: 10,
              font: { size: 10 },
              color: initial.colors.text,
            },
            grid: { display: false },
          },
          y: {
            beginAtZero: true,
            ticks: {
              callback: (v) =>
                Number(v) === 0 && format !== '1:30:45' ? '0' : formatValue(Number(v)),
              font: { size: 10 },
              color: initial.colors.text,
            },
            grid: { color: initial.colors.grid },
          },
        },
      },
    });
    return () => {
      chartInstance?.destroy();
      chartInstance = null;
    };
  });

  // Update data and theme colors without recreating the canvas.
  $effect(() => {
    const labels = data.labels;
    const values = data.values;
    // Reading the theme store makes the effect rerun on theme changes.
    getTheme();
    getThemeRevision();
    if (!chartInstance) return;
    const colors = getChartThemeColors();
    const options = chartInstance.options as ChartOptions<'bar'>;
    if (options.scales?.x?.ticks) options.scales.x.ticks.color = colors.text;
    if (options.scales?.y?.ticks) options.scales.y.ticks.color = colors.text;
    if (options.scales?.y?.grid) options.scales.y.grid.color = colors.grid;

    chartInstance.data.labels = labels;
    chartInstance.data.datasets[0].data = values;
    chartInstance.data.datasets[0].backgroundColor = withAlpha(colors.accent, 0.6);
    chartInstance.data.datasets[0].borderColor = colors.accent;
    chartInstance.update('none');
  });
</script>

<div class="w-full" style="height: {height}px">
  <canvas bind:this={canvasEl}></canvas>
</div>
