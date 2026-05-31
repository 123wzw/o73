<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue';
import { useTopologyStore } from '../stores/topology';
import { useMonitorStore } from '../stores/monitor';
import { usePolling } from '../composables/usePolling';
import TopologyGraph from '../components/TopologyGraph.vue';
import type { TopologyNode } from '../types';
import { Database, TrendingDown } from 'lucide-vue-next';

const topologyStore = useTopologyStore();
const monitorStore = useMonitorStore();

const loadData = async () => {
  await Promise.all([
    topologyStore.fetchTopology(),
    monitorStore.fetchContainers(),
  ]);
};

const { isPolling } = usePolling(loadData, 3000);

const handleSelectNode = (node: TopologyNode | null) => {
  topologyStore.selectNode(node);
};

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
        <h1 class="text-2xl font-bold text-white">网络拓扑图</h1>
        <p class="text-slate-400 mt-1">可视化容器间的网络连接和延迟</p>
      </div>
      <div class="flex items-center gap-4 text-sm text-slate-400">
        <span v-if="topologyStore.meta.isSampled" class="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-amber-500/10 border border-amber-500/30 text-amber-400 text-xs">
          <Database class="w-3.5 h-3.5" />
          已降采样 ({{ topologyStore.meta.totalNodeCount }} → {{ topologyStore.meta.nodeCount }} 节点)
        </span>
        <span>{{ topologyStore.meta.nodeCount }} / {{ topologyStore.meta.totalNodeCount }} 个节点</span>
        <span>{{ topologyStore.meta.edgeCount }} / {{ topologyStore.meta.totalEdgeCount }} 条连接</span>
        <span 
          class="w-2 h-2 rounded-full animate-pulse"
          :class="isPolling ? 'bg-emerald-400' : 'bg-slate-500'"
        />
      </div>
    </div>

    <div v-if="topologyStore.meta.isSampled" class="p-4 bg-amber-500/5 border border-amber-500/20 rounded-lg">
      <div class="flex items-start gap-3">
        <TrendingDown class="w-5 h-5 text-amber-400 flex-shrink-0 mt-0.5" />
        <div>
          <p class="text-sm text-amber-200 font-medium">拓扑图已自动降采样</p>
          <p class="text-xs text-amber-400/70 mt-1">
            节点数量过多时，系统会根据连接数和延迟自动保留最重要的节点。当前显示
            <span class="font-medium">{{ topologyStore.meta.nodeCount }}</span> 个节点，
            共 <span class="font-medium">{{ topologyStore.meta.totalNodeCount }}</span> 个。
          </p>
        </div>
      </div>
    </div>

    <TopologyGraph
      :nodes="topologyStore.nodes"
      :edges="topologyStore.edges"
      :selected-node="topologyStore.selectedNode"
      @select-node="handleSelectNode"
    />
  </div>
</template>
