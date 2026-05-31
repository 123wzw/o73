<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue';
import { useMonitorStore } from '../stores/monitor';
import { usePolling } from '../composables/usePolling';
import HeatmapChart from '../components/HeatmapChart.vue';
import { Database, TrendingDown } from 'lucide-vue-next';

const monitorStore = useMonitorStore();

const loadData = async () => {
  await monitorStore.fetchHeatmap();
};

const { isPolling } = usePolling(loadData, 3000);

onMounted(() => {
  loadData();
});

onUnmounted(() => {
  monitorStore.stopPolling();
});
</script>

<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-2xl font-bold text-white">延迟热力图</h1>
        <p class="text-slate-400 mt-1">分析容器间的延迟分布</p>
      </div>
      <div class="flex items-center gap-4 text-sm text-slate-400">
        <span v-if="monitorStore.heatmapMeta.isSampled" class="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-amber-500/10 border border-amber-500/30 text-amber-400 text-xs">
          <Database class="w-3.5 h-3.5" />
          已降采样 ({{ monitorStore.heatmapMeta.totalCount }} → {{ monitorStore.heatmap.length }})
        </span>
        <span>{{ monitorStore.heatmap.length }} / {{ monitorStore.heatmapMeta.totalCount }} 条数据</span>
        <span 
          class="w-2 h-2 rounded-full animate-pulse"
          :class="isPolling ? 'bg-emerald-400' : 'bg-slate-500'"
        />
      </div>
    </div>

    <div v-if="monitorStore.heatmapMeta.isSampled" class="p-4 bg-amber-500/5 border border-amber-500/20 rounded-lg">
      <div class="flex items-start gap-3">
        <TrendingDown class="w-5 h-5 text-amber-400 flex-shrink-0 mt-0.5" />
        <div>
          <p class="text-sm text-amber-200 font-medium">热力图已自动降采样</p>
          <p class="text-xs text-amber-400/70 mt-1">
            数据点数量较多，已使用LTTB算法保留具有代表性的数据点。
            当前显示 <span class="font-medium">{{ monitorStore.heatmap.length }}</span> 个点，
            共 <span class="font-medium">{{ monitorStore.heatmapMeta.totalCount }}</span> 个。
          </p>
        </div>
      </div>
    </div>

    <HeatmapChart :data="monitorStore.heatmap" />

    <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
      <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-4">
        <div class="flex items-center gap-2 mb-2">
          <div class="w-3 h-3 rounded-full bg-emerald-500" />
          <span class="text-sm text-slate-400">低延迟</span>
        </div>
        <p class="text-xs text-slate-500">0 - 1 ms</p>
      </div>
      <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-4">
        <div class="flex items-center gap-2 mb-2">
          <div class="w-3 h-3 rounded-full bg-amber-500" />
          <span class="text-sm text-slate-400">中延迟</span>
        </div>
        <p class="text-xs text-slate-500">1 - 25 ms</p>
      </div>
      <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-4">
        <div class="flex items-center gap-2 mb-2">
          <div class="w-3 h-3 rounded-full bg-orange-500" />
          <span class="text-sm text-slate-400">较高延迟</span>
        </div>
        <p class="text-xs text-slate-500">25 - 100 ms</p>
      </div>
      <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-4">
        <div class="flex items-center gap-2 mb-2">
          <div class="w-3 h-3 rounded-full bg-red-500" />
          <span class="text-sm text-slate-400">高延迟</span>
        </div>
        <p class="text-xs text-slate-500">{' > '} 100 ms</p>
      </div>
    </div>
  </div>
</template>
