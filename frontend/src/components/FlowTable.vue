<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import type { FlowData } from '../types';
import { formatLatency, formatBytes, formatPackets } from '../utils/format';
import { getLatencyColorClass, getProtocolColor } from '../utils/color';
import {
  ArrowUpRight,
  ArrowDownRight,
  Search,
  Filter,
  Database,
  TrendingDown,
  Loader2,
  ChevronDown,
} from 'lucide-vue-next';
import VirtualList from './VirtualList.vue';

interface Props {
  flows: FlowData[];
  totalCount?: number;
  isSampled?: boolean;
  isLoading?: boolean;
  hasMore?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  totalCount: 0,
  isSampled: false,
  isLoading: false,
  hasMore: false,
});

const emit = defineEmits<{
  (e: 'loadMore'): void;
  (e: 'sort', field: keyof FlowData, direction: 'asc' | 'desc'): void;
}>();

const searchQuery = ref('');
const filterProtocol = ref('all');
const sortField = ref<keyof FlowData>('latencyMs');
const sortDirection = ref<'asc' | 'desc'>('desc');
const showAllColumns = ref(true);

const protocols = computed(() => {
  const protos = new Set(props.flows.map(f => f.protocol));
  return ['all', ...Array.from(protos)];
});

const filteredFlows = computed(() => {
  let result = [...props.flows];

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase();
    result = result.filter(f =>
      f.sourceIp.toLowerCase().includes(query) ||
      f.destIp.toLowerCase().includes(query) ||
      f.sourcePort.toString().includes(query) ||
      f.destPort.toString().includes(query)
    );
  }

  if (filterProtocol.value !== 'all') {
    result = result.filter(f => f.protocol === filterProtocol.value);
  }

  result.sort((a, b) => {
    const aVal = a[sortField.value];
    const bVal = b[sortField.value];
    
    if (typeof aVal === 'number' && typeof bVal === 'number') {
      return sortDirection.value === 'asc' ? aVal - bVal : bVal - aVal;
    }
    
    const aStr = String(aVal).toLowerCase();
    const bStr = String(bVal).toLowerCase();
    return sortDirection.value === 'asc' 
      ? aStr.localeCompare(bStr) 
      : bStr.localeCompare(aStr);
  });

  return result;
});

const toggleSort = (field: keyof FlowData) => {
  if (sortField.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc';
  } else {
    sortField.value = field;
    sortDirection.value = 'desc';
  }
  emit('sort', sortField.value, sortDirection.value);
};

const SortIcon = ({ field }: { field: keyof FlowData }) => {
  if (sortField.value !== field) return null;
  return sortDirection.value === 'asc' ? '↑' : '↓';
};

const flowKey = (flow: FlowData) => {
  return `${flow.sourceIp}:${flow.sourcePort}-${flow.destIp}:${flow.destPort}-${flow.protocol}`;
};

const handleLoadMore = () => {
  if (!props.isLoading && props.hasMore) {
    emit('loadMore');
  }
};

watch(() => props.flows, () => {
}, { deep: true });
</script>

<template>
  <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-6">
    <div class="flex flex-wrap items-center justify-between gap-4 mb-6">
      <div class="flex items-center gap-3">
        <h3 class="text-sm font-semibold text-slate-200">网络流量明细</h3>
        
        <div
          v-if="isSampled"
          class="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-amber-500/10 border border-amber-500/30 text-amber-400 text-xs"
        >
          <Database class="w-3.5 h-3.5" />
          <span>数据已降采样 ({{ totalCount.toLocaleString() }} → {{ flows.length.toLocaleString() }})</span>
        </div>

        <div
          v-if="isLoading"
          class="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-cyan-500/10 border border-cyan-500/30 text-cyan-400 text-xs"
        >
          <Loader2 class="w-3.5 h-3.5 animate-spin" />
          <span>加载中...</span>
        </div>
      </div>

      <div class="flex items-center gap-2 text-xs text-slate-400">
        <span v-if="totalCount > 0">
          显示 <span class="text-white font-medium">{{ filteredFlows.length.toLocaleString() }}</span>
          / <span class="text-white font-medium">{{ totalCount.toLocaleString() }}</span> 条
        </span>
        <span v-else>
          {{ filteredFlows.length.toLocaleString() }} 条记录
        </span>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-4 mb-4">
      <div class="relative flex-1 max-w-md min-w-[200px]">
        <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="搜索IP或端口..."
          class="w-full pl-10 pr-4 py-2 bg-slate-700/50 border border-slate-600 rounded-lg text-sm text-white placeholder-slate-400 focus:outline-none focus:border-cyan-500 transition-colors"
        />
      </div>
      
      <div class="relative">
        <Filter class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
        <select
          v-model="filterProtocol"
          class="pl-10 pr-8 py-2 bg-slate-700/50 border border-slate-600 rounded-lg text-sm text-white focus:outline-none focus:border-cyan-500 transition-colors appearance-none cursor-pointer"
        >
          <option v-for="proto in protocols" :key="proto" :value="proto">
            {{ proto === 'all' ? '全部协议' : proto }}
          </option>
        </select>
      </div>

      <button
        @click="showAllColumns = !showAllColumns"
        class="flex items-center gap-2 px-3 py-2 bg-slate-700/50 border border-slate-600 rounded-lg text-sm text-slate-300 hover:bg-slate-700 hover:text-white transition-colors"
      >
        <span>列</span>
        <ChevronDown class="w-4 h-4" :class="{ 'rotate-180': showAllColumns }" />
      </button>
    </div>

    <div v-if="isSampled" class="mb-4 p-3 bg-amber-500/5 border border-amber-500/20 rounded-lg">
      <div class="flex items-start gap-3">
        <TrendingDown class="w-5 h-5 text-amber-400 flex-shrink-0 mt-0.5" />
        <div>
          <p class="text-sm text-amber-200 font-medium">数据已自动降采样</p>
          <p class="text-xs text-amber-400/70 mt-1">
            由于数据量较大，系统已使用LTTB算法保留最有价值的数据点。
            如需查看完整数据，请使用API获取或调整查询参数。
          </p>
        </div>
      </div>
    </div>

    <div class="overflow-x-auto">
      <table class="w-full">
        <thead class="sticky top-0 bg-slate-800 z-10">
          <tr class="border-b border-slate-700">
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('sourceIp')"
            >
              源地址 <SortIcon field="sourceIp" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('destIp')"
            >
              目标地址 <SortIcon field="destIp" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('protocol')"
            >
              协议 <SortIcon field="protocol" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('latencyMs')"
            >
              延迟 <SortIcon field="latencyMs" />
            </th>
            <th 
              v-if="showAllColumns"
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('packetCount')"
            >
              数据包 <SortIcon field="packetCount" />
            </th>
            <th 
              v-if="showAllColumns"
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('byteCount')"
            >
              字节数 <SortIcon field="byteCount" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('direction')"
            >
              方向 <SortIcon field="direction" />
            </th>
          </tr>
        </thead>
      </table>

      <VirtualList
        v-if="filteredFlows.length > 0"
        :items="filteredFlows"
        :item-height="56"
        :container-height="500"
        :buffer-size="15"
        :key-field="'sourceIp'"
        @load-more="handleLoadMore"
      >
        <template #default="{ item: flow }">
          <table class="w-full table-fixed">
            <tbody>
              <tr class="border-b border-slate-700/50 hover:bg-slate-700/30 transition-colors" style="height: 56px;">
                <td class="py-3 px-4">
                  <div class="flex items-center gap-2">
                    <span class="font-mono text-sm text-white">{{ flow.sourceIp }}</span>
                    <span class="text-slate-500">:</span>
                    <span class="font-mono text-sm text-cyan-400">{{ flow.sourcePort }}</span>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <div class="flex items-center gap-2">
                    <span class="font-mono text-sm text-white">{{ flow.destIp }}</span>
                    <span class="text-slate-500">:</span>
                    <span class="font-mono text-sm text-cyan-400">{{ flow.destPort }}</span>
                  </div>
                </td>
                <td class="py-3 px-4">
                  <span 
                    class="text-xs font-semibold px-2 py-1 rounded whitespace-nowrap"
                    :style="{ backgroundColor: getProtocolColor(flow.protocol) + '20', color: getProtocolColor(flow.protocol) }"
                  >
                    {{ flow.protocol }}
                  </span>
                </td>
                <td class="py-3 px-4">
                  <span 
                    class="font-mono text-sm font-semibold whitespace-nowrap"
                    :class="getLatencyColorClass(flow.latencyMs)"
                  >
                    {{ formatLatency(flow.latencyMs) }}
                  </span>
                </td>
                <td v-if="showAllColumns" class="py-3 px-4">
                  <span class="font-mono text-sm text-white">{{ formatPackets(flow.packetCount) }}</span>
                </td>
                <td v-if="showAllColumns" class="py-3 px-4">
                  <span class="font-mono text-sm text-white">{{ formatBytes(flow.byteCount) }}</span>
                </td>
                <td class="py-3 px-4">
                  <div 
                    class="flex items-center gap-1 text-xs font-medium whitespace-nowrap"
                    :class="flow.direction === 'ingress' ? 'text-emerald-400' : 'text-orange-400'"
                  >
                    <component :is="flow.direction === 'ingress' ? ArrowDownRight : ArrowUpRight" class="w-4 h-4" />
                    {{ flow.direction === 'ingress' ? '入站' : '出站' }}
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </template>
      </VirtualList>

      <div v-else class="py-16 text-center">
        <div class="w-16 h-16 mx-auto mb-4 rounded-full bg-slate-700/50 flex items-center justify-center">
          <Database class="w-8 h-8 text-slate-500" />
        </div>
        <p class="text-slate-400">暂无流量数据</p>
        <p class="text-xs text-slate-500 mt-1">等待网络数据包捕获...</p>
      </div>
    </div>

    <div v-if="hasMore" class="mt-4 pt-4 border-t border-slate-700">
      <button
        @click="handleLoadMore"
        :disabled="isLoading"
        class="w-full py-2.5 px-4 bg-slate-700/50 hover:bg-slate-700 disabled:opacity-50 disabled:cursor-not-allowed border border-slate-600 rounded-lg text-sm text-slate-300 hover:text-white transition-colors flex items-center justify-center gap-2"
      >
        <Loader2 v-if="isLoading" class="w-4 h-4 animate-spin" />
        <span>{{ isLoading ? '加载中...' : '加载更多' }}</span>
      </button>
    </div>
  </div>
</template>
