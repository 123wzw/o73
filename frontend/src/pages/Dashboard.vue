<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue';
import { useMonitorStore } from '../stores/monitor';
import { useTopologyStore } from '../stores/topology';
import { usePolling } from '../composables/usePolling';
import StatCard from '../components/StatCard.vue';
import TrendChart from '../components/TrendChart.vue';
import { Activity, Boxes, Network, Clock, HardDrive, Zap } from 'lucide-vue-next';
import { formatLatency, formatBytes, formatPackets } from '../utils/format';

const monitorStore = useMonitorStore();
const topologyStore = useTopologyStore();

const latencyHistory = ref<{ time: string; value: number }[]>([]);
const trafficHistory = ref<{ time: string; value: number }[]>([]);

const updateCharts = () => {
  const now = new Date();
  const timeStr = now.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' });

  if (monitorStore.stats) {
    latencyHistory.value.push({
      time: timeStr,
      value: Math.round(monitorStore.stats.avgLatencyMs * 100) / 100,
    });

    const bytesPerSec = monitorStore.stats.totalBytes / Math.max(1, (Date.now() - monitorStore.lastUpdate) / 1000);
    trafficHistory.value.push({
      time: timeStr,
      value: Math.round(bytesPerSec),
    });
  }

  if (latencyHistory.value.length > 30) {
    latencyHistory.value.shift();
  }
  if (trafficHistory.value.length > 30) {
    trafficHistory.value.shift();
  }
};

const loadData = async () => {
  await Promise.all([
    monitorStore.fetchAll(),
    topologyStore.fetchTopology(),
  ]);
  updateCharts();
};

const { isPolling } = usePolling(loadData, 2000);

const avgLatency = computed(() => monitorStore.stats?.avgLatencyMs || 0);
const totalPackets = computed(() => monitorStore.stats?.totalPackets || 0);
const totalBytes = computed(() => monitorStore.stats?.totalBytes || 0);
const containerCount = computed(() => monitorStore.stats?.containerCount || 0);
const flowCount = computed(() => monitorStore.stats?.flowCount || 0);
const eventCount = computed(() => monitorStore.stats?.eventCount || 0);

const latencyColor = computed(() => {
  const ms = avgLatency.value;
  if (ms < 5) return 'emerald';
  if (ms < 25) return 'amber';
  return 'rose';
});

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
        <h1 class="text-2xl font-bold text-white">监控仪表盘</h1>
        <p class="text-slate-400 mt-1">实时监控容器网络延迟和流量</p>
      </div>
      <div class="flex items-center gap-2">
        <span 
          class="w-2 h-2 rounded-full animate-pulse"
          :class="isPolling ? 'bg-emerald-400' : 'bg-slate-500'"
        />
        <span class="text-sm text-slate-400">
          {{ isPolling ? '实时更新中' : '已暂停' }}
        </span>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6 gap-4">
      <StatCard
        title="平均延迟"
        :value="avgLatency"
        :formatter="formatLatency"
        :icon="Clock"
        :color="latencyColor"
      />
      <StatCard
        title="数据包总数"
        :value="totalPackets"
        :formatter="formatPackets"
        :icon="Activity"
        color="cyan"
      />
      <StatCard
        title="总流量"
        :value="totalBytes"
        :formatter="formatBytes"
        :icon="HardDrive"
        color="purple"
      />
      <StatCard
        title="容器数量"
        :value="containerCount"
        :icon="Boxes"
        color="emerald"
      />
      <StatCard
        title="活跃连接"
        :value="flowCount"
        :icon="Network"
        color="amber"
      />
      <StatCard
        title="事件数"
        :value="eventCount"
        :icon="Zap"
        color="rose"
      />
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <TrendChart
        title="平均延迟趋势"
        :data="latencyHistory"
        color="#06B6D4"
        unit="ms"
      />
      <TrendChart
        title="流量速率趋势"
        :data="trafficHistory"
        color="#8B5CF6"
        unit="B/s"
      />
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-6">
        <h3 class="text-sm font-semibold text-slate-200 mb-4">最近延迟最高的连接</h3>
        <div class="space-y-3">
          <div 
            v-for="(flow, index) in monitorStore.flows.slice(0, 5).sort((a, b) => b.latencyMs - a.latencyMs)"
            :key="index"
            class="flex items-center justify-between p-3 bg-slate-700/30 rounded-lg hover:bg-slate-700/50 transition-colors"
          >
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium text-white truncate">
                {{ flow.sourceIp }} → {{ flow.destIp }}
              </p>
              <p class="text-xs text-slate-400">
                {{ flow.protocol }} · {{ flow.sourcePort }} → {{ flow.destPort }}
              </p>
            </div>
            <div class="text-right">
              <p 
                class="font-mono text-sm font-semibold"
                :class="flow.latencyMs < 10 ? 'text-emerald-400' : flow.latencyMs < 50 ? 'text-amber-400' : 'text-red-400'"
              >
                {{ formatLatency(flow.latencyMs) }}
              </p>
              <p class="text-xs text-slate-400">{{ formatPackets(flow.packetCount) }}</p>
            </div>
          </div>
          <div 
            v-if="monitorStore.flows.length === 0"
            class="py-8 text-center text-slate-500 text-sm"
          >
            暂无流量数据
          </div>
        </div>
      </div>

      <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-6">
        <h3 class="text-sm font-semibold text-slate-200 mb-4">监控的容器</h3>
        <div class="space-y-2">
          <div 
            v-for="container in monitorStore.containers.slice(0, 6)"
            :key="container.id"
            class="flex items-center gap-3 p-3 bg-slate-700/30 rounded-lg"
          >
            <div class="w-8 h-8 rounded-lg bg-cyan-500/20 flex items-center justify-center">
              <Boxes class="w-4 h-4 text-cyan-400" />
            </div>
            <div class="flex-1 min-w-0">
              <p class="text-sm font-medium text-white truncate">{{ container.name }}</p>
              <p class="text-xs text-slate-400 truncate">{{ container.ips[0] || '无IP' }}</p>
            </div>
            <span 
              v-if="container.namespace"
              class="text-xs px-2 py-1 rounded bg-purple-500/20 text-purple-400"
            >
              {{ container.namespace }}
            </span>
          </div>
          <div 
            v-if="monitorStore.containers.length === 0"
            class="py-8 text-center text-slate-500 text-sm"
          >
            暂无容器数据
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
