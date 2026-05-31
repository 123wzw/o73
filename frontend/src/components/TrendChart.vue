<script setup lang="ts">
import { ref, onMounted, watch, onUnmounted } from 'vue';
import * as echarts from 'echarts';

interface Props {
  title: string;
  data: { time: string; value: number }[];
  color?: string;
  unit?: string;
}

const props = withDefaults(defineProps<Props>(), {
  color: '#06B6D4',
  unit: 'ms',
});

const chartRef = ref<HTMLDivElement | null>(null);
let chartInstance: echarts.ECharts | null = null;

const initChart = () => {
  if (!chartRef.value) return;

  chartInstance = echarts.init(chartRef.value);

  const option: echarts.EChartsOption = {
    backgroundColor: 'transparent',
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      top: '10%',
      containLabel: true,
    },
    tooltip: {
      trigger: 'axis',
      backgroundColor: 'rgba(15, 23, 42, 0.9)',
      borderColor: 'rgba(6, 182, 212, 0.5)',
      textStyle: {
        color: '#fff',
        fontSize: 12,
      },
      formatter: (params: any) => {
        const data = params[0];
        return `<div style="padding: 8px;">
          <div style="color: #94a3b8; font-size: 11px; margin-bottom: 4px;">${data.axisValue}</div>
          <div style="display: flex; align-items: center; gap: 8px;">
            <span style="display: inline-block; width: 10px; height: 10px; border-radius: 50%; background: ${props.color};"></span>
            <span style="color: #fff; font-weight: 600;">${data.value} ${props.unit}</span>
          </div>
        </div>`;
      },
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: props.data.map(d => d.time),
      axisLine: {
        lineStyle: {
          color: '#334155',
        },
      },
      axisLabel: {
        color: '#94a3b8',
        fontSize: 10,
      },
      splitLine: {
        show: false,
      },
    },
    yAxis: {
      type: 'value',
      axisLine: {
        show: false,
      },
      axisLabel: {
        color: '#94a3b8',
        fontSize: 10,
        formatter: `{value} ${props.unit}`,
      },
      splitLine: {
        lineStyle: {
          color: '#1e293b',
          type: 'dashed',
        },
      },
    },
    series: [
      {
        name: props.title,
        type: 'line',
        smooth: true,
        symbol: 'circle',
        symbolSize: 6,
        showSymbol: false,
        data: props.data.map(d => d.value),
        lineStyle: {
          width: 2,
          color: props.color,
          shadowColor: props.color,
          shadowBlur: 10,
        },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: props.color + '40' },
            { offset: 1, color: props.color + '05' },
          ]),
        },
        emphasis: {
          focus: 'series',
          itemStyle: {
            borderColor: props.color,
            borderWidth: 2,
            shadowColor: props.color,
            shadowBlur: 10,
          },
        },
      },
    ],
  };

  chartInstance.setOption(option);
};

const updateChart = () => {
  if (!chartInstance) return;

  chartInstance.setOption({
    xAxis: {
      data: props.data.map(d => d.time),
    },
    series: [
      {
        data: props.data.map(d => d.value),
      },
    ],
  });
};

watch(() => props.data, () => {
  updateChart();
}, { deep: true });

onMounted(() => {
  initChart();
  window.addEventListener('resize', () => chartInstance?.resize());
});

onUnmounted(() => {
  chartInstance?.dispose();
  window.removeEventListener('resize', () => chartInstance?.resize());
});
</script>

<template>
  <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-4">
    <h3 class="text-sm font-semibold text-slate-200 mb-4">{{ title }}</h3>
    <div ref="chartRef" class="w-full h-64" />
  </div>
</template>
