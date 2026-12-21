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
  import { truncateText } from '../utils/text';

  Chart.register(DoughnutController, ArcElement, Tooltip, Legend);

  // Longest category name that still fits the legend next to the doughnut.
  const MAX_LEGEND_CHARS = 28;

  let {
    data,
    format = '',
    formatValue = (value: number) => `${value.toFixed(1)}h`,
  }: {
    data: { labels: string[]; values: number[]; colors: string[] };
    /** Selected duration format; a change recreates the chart with fresh callbacks. */
    format?: string;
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
    // The tooltip callback closes over formatValue: recreate the chart when the
    // selected format changes so it stops using the old closure.
    void format;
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
              // Shorten the legend text only: data.labels stays complete so the
              // tooltip still shows the full category name.
              generateLabels: (chart) => {
                const labels = chart.data.labels ?? [];
                if (labels.length === 0 || chart.data.datasets.length === 0) return [];
                const meta = chart.getDatasetMeta(0);
                const fontColor = chart.legend?.options.labels.color ?? initial.theme.text;
                return labels.map((label, i) => {
                  const style = meta.controller.getStyle(i, false);
                  return {
                    text: truncateText(String(label), MAX_LEGEND_CHARS),
                    fillStyle: style.backgroundColor,
                    strokeStyle: style.borderColor,
                    fontColor,
                    lineWidth: style.borderWidth,
                    hidden: !chart.getDataVisibility(i),
                    index: i,
                  };
                });
              },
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
