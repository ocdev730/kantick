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
    formatValue = (value: number) => `${value.toFixed(1)}h`,
  }: {
    data: { labels: string[]; values: number[] };
    formatValue?: (value: number) => string;
  } = $props();

  let canvasEl: HTMLCanvasElement;
  let chartInstance: Chart | null = null;

  $effect(() => {
    if (!canvasEl) return;
    const initial = untrack(() => ({
      labels: data.labels,
      values: data.values,
      theme: getChartThemeColors(),
    }));
    chartInstance = new Chart(canvasEl, {
      type: 'bar',
      data: {
        labels: initial.labels,
        datasets: [
          {
            label: t('chart.hours'),
            data: initial.values,
            backgroundColor: withAlpha(initial.theme.accent, 0.6),
            borderColor: initial.theme.accent,
            borderWidth: 1,
            borderRadius: 3,
          },
        ],
      },
      options: {
        indexAxis: 'y',
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { display: false },
          tooltip: {
            callbacks: {
              label: (ctx) => formatValue(ctx.parsed.x ?? 0),
            },
          },
        },
        scales: {
          x: {
            beginAtZero: true,
            ticks: {
              callback: (v) => formatValue(Number(v)),
              font: { size: 10 },
              color: initial.theme.text,
            },
            grid: { color: initial.theme.grid },
          },
          y: {
            ticks: { font: { size: 10 }, color: initial.theme.text },
            grid: { display: false },
          },
        },
      },
    });
    return () => {
      chartInstance?.destroy();
      chartInstance = null;
    };
  });

  $effect(() => {
    const labels = data.labels;
    const values = data.values;
    getTheme();
    getThemeRevision();
    if (!chartInstance) return;
    const theme = getChartThemeColors();
    const options = chartInstance.options as ChartOptions<'bar'>;
    if (options.scales?.x?.ticks) options.scales.x.ticks.color = theme.text;
    if (options.scales?.x?.grid) options.scales.x.grid.color = theme.grid;
    if (options.scales?.y?.ticks) options.scales.y.ticks.color = theme.text;

    chartInstance.data.labels = labels;
    chartInstance.data.datasets[0].data = values;
    chartInstance.data.datasets[0].backgroundColor = withAlpha(theme.accent, 0.6);
    chartInstance.data.datasets[0].borderColor = theme.accent;
    chartInstance.update('none');
  });
</script>

<div class="w-full h-52">
  <canvas bind:this={canvasEl}></canvas>
</div>
