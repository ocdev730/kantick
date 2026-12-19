<script lang="ts">
  import { untrack } from 'svelte';
  import {
    Chart,
    DoughnutController,
    ArcElement,
    Tooltip,
    Legend,
    type ChartOptions,
  } from 'chart.js';
  import { getTheme, getThemeRevision } from '../stores/theme.svelte.ts';
  import { getChartThemeColors } from './chartTheme';

  Chart.register(DoughnutController, ArcElement, Tooltip, Legend);

  let {
    data,
    formatValue = (value: number) => `${value.toFixed(1)}h`,
  }: {
    data: { labels: string[]; values: number[]; colors: string[] };
    formatValue?: (value: number) => string;
  } = $props();

  let canvasEl: HTMLCanvasElement;
  let chartInstance: Chart | null = null;

  const defaultColors = [
    '#3B82F6',
    '#10B981',
    '#F59E0B',
    '#EF4444',
    '#8B5CF6',
    '#EC4899',
    '#06B6D4',
    '#84CC16',
    '#F97316',
    '#6366F1',
  ];

  function resolveColors(labels: string[], colors: string[]): string[] {
    return colors.length > 0 ? colors : defaultColors.slice(0, labels.length);
  }

  $effect(() => {
    if (!canvasEl) return;
    const initial = untrack(() => ({
      labels: data.labels,
      values: data.values,
      colors: resolveColors(data.labels, data.colors),
      theme: getChartThemeColors(),
    }));
    chartInstance = new Chart(canvasEl, {
      type: 'doughnut',
      data: {
        labels: initial.labels,
        datasets: [
          {
            data: initial.values,
            backgroundColor: initial.colors,
            borderWidth: 2,
            borderColor: initial.theme.surface,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        cutout: '55%',
        plugins: {
          legend: {
            position: 'right',
            labels: {
              boxWidth: 12,
              padding: 12,
              font: { size: 11 },
              color: initial.theme.text,
            },
          },
          tooltip: {
            callbacks: {
              label: (ctx) => {
                const total = (ctx.dataset.data as number[]).reduce((a, b) => a + b, 0);
                const pct = total > 0 ? ((ctx.parsed / total) * 100).toFixed(1) : '0';
                return `${ctx.label}: ${formatValue(ctx.parsed)} (${pct}%)`;
              },
            },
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
    const colors = resolveColors(data.labels, data.colors);
    getTheme();
    getThemeRevision();
    if (!chartInstance) return;
    const theme = getChartThemeColors();
    const options = chartInstance.options as ChartOptions<'doughnut'>;
    if (options.plugins?.legend?.labels) {
      options.plugins.legend.labels.color = theme.text;
    }
    chartInstance.data.labels = labels;
    chartInstance.data.datasets[0].data = values;
    chartInstance.data.datasets[0].backgroundColor = colors;
    chartInstance.data.datasets[0].borderColor = theme.surface;
    chartInstance.update('none');
  });
</script>

<div class="w-full h-64">
  <canvas bind:this={canvasEl}></canvas>
</div>
