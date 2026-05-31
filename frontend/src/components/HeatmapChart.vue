<script setup lang="ts">
import { ref, computed, onMounted, watch, onUnmounted } from 'vue';
import * as echarts from 'echarts';
import type { HeatmapData } from '../types';
import { getHeatmapColor } from '../utils/color';
import { formatLatency } from '../utils/format';

interface Props {
  data: HeatmapData[];
}

const props = defineProps<Props>();

const chartRef = ref<HTMLDivElement | null>(null);
let chartInstance: echarts.ECharts | null = null;

const maxValue = computed(() => {
  if (!props.data.length) return 1;
  return Math.max(...props.data.map(d => d.value));
});

const xAxisData = computed(() => {
  const xs = new Set(props.data.map(d => d.x));
  return Array.from(xs).sort();
});

const yAxisData = computed(() => {
  const ys = new Set(props.data.map(d => d.y));
  return Array.from(ys).sort();
});

const initChart = () => {
  if (!chartRef.value) return;

  chartInstance = echarts.init(chartRef.value);

  const updateOptions = () => {
    const dataMatrix: (number | string)[][] = [];
    
    for (let i = 0; i < xAxisData.value.length; i++) {
      for (let j = 0; j < yAxisData.value.length; j++) {
        const item = props.data.find(
          d => d.x === xAxisData.value[i] && d.y === yAxisData.value[j]
        );
        if (item) {
          dataMatrix.push([i, j, item.value, item.count]);
        }
      }
    }

    const option: echarts.EChartsOption = {
      backgroundColor: 'transparent',
      tooltip: {
        position: 'top',
        backgroundColor: 'rgba(15, 23, 42, 0.95)',
        borderColor: 'rgba(6, 182, 212, 0.5)',
        textStyle: {
          color: '#fff',
          fontSize: 12,
        },
        formatter: (params: any) => {
          const data = params.data;
          return `<div style="padding: 8px;">
            <div style="font-weight: 600; margin-bottom: 4px;">
              ${xAxisData.value[data[0]]} → ${yAxisData.value[data[1]]}
            </div>
            <div style="color: #94a3b8; font-size: 11px;">
              延迟: <span style="color: ${getHeatmapColor(data[2], maxValue.value)}; font-weight: 600;">${formatLatency(data[2])}</span>
            </div>
            <div style="color: #94a3b8; font-size: 11px;">
              流量: <span style="color: #fff; font-weight: 600;">${data[3]} 次</span>
            </div>
          </div>`;
        },
      },
      grid: {
        left: '20%',
        right: '5%',
        top: '5%',
        bottom: '15%',
      },
      xAxis: {
        type: 'category',
        data: xAxisData.value,
        splitArea: {
          show: true,
        },
        axisLabel: {
          color: '#94a3b8',
          fontSize: 10,
          rotate: 45,
          interval: 0,
        },
        axisLine: {
          lineStyle: {
            color: '#334155',
          },
        },
      },
      yAxis: {
        type: 'category',
        data: yAxisData.value,
        splitArea: {
          show: true,
        },
        axisLabel: {
          color: '#94a3b8',
          fontSize: 10,
        },
        axisLine: {
          lineStyle: {
            color: '#334155',
          },
        },
      },
      visualMap: {
        min: 0,
        max: maxValue.value,
        calculable: true,
        orient: 'horizontal',
        left: 'center',
        bottom: '0%',
        textStyle: {
          color: '#94a3b8',
          fontSize: 10,
        },
        inRange: {
          color: [
            '#0F766E',
            '#06B6D4',
            '#3B82F6',
            '#8B5CF6',
            '#EF4444',
          ],
        },
        formatter: (value: number) => formatLatency(value),
      },
      series: [
        {
          name: '延迟',
          type: 'heatmap',
          data: dataMatrix,
          label: {
            show: props.data.length < 50,
            color: '#fff',
            fontSize: 9,
            formatter: (params: any) => formatLatency(params.data[2]),
          },
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowColor: 'rgba(0, 0, 0, 0.5)',
            },
          },
        },
      ],
    };

    chartInstance?.setOption(option, true);
  };

  updateOptions();
};

watch(() => props.data, () => {
  if (chartInstance) {
    initChart();
  }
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
  <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-6">
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-sm font-semibold text-slate-200">容器间延迟热力图</h3>
      <span class="text-xs text-slate-400">{{ data.length }} 条数据</span>
    </div>
    <div 
      v-if="data.length > 0" 
      ref="chartRef" 
      class="w-full min-h-[500px]"
    />
    <div 
      v-else 
      class="w-full h-[500px] flex items-center justify-center text-slate-500"
    >
      暂无数据
    </div>
  </div>
</template>
