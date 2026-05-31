<script setup lang="ts">
import { onMounted, onUnmounted, computed } from 'vue';
import { useMonitorStore } from '../stores/monitor';
import { usePolling } from '../composables/usePolling';
import FlowTable from '../components/FlowTable.vue';
import type { FlowData } from '../types';

const monitorStore = useMonitorStore();

const loadData = async () => {
  await monitorStore.fetchFlows();
};

const { isPolling } = usePolling(loadData, 5000);

const handleLoadMore = () => {
  monitorStore.fetchMoreFlows();
};

const handleSort = (field: keyof FlowData, direction: 'asc' | 'desc') => {
  monitorStore.fetchFlows({ sortBy: field as any });
};

const totalCount = computed(() => monitorStore.flowsPagination.totalCount);
const isSampled = computed(() => monitorStore.flowsPagination.isSampled);
const hasMore = computed(() => monitorStore.flowsPagination.hasMore);
const isLoading = computed(() => monitorStore.loading);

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
        <h1 class="text-2xl font-bold text-white">流量列表</h1>
        <p class="text-slate-400 mt-1">查看所有网络连接流和详细信息</p>
      </div>
      <div class="flex items-center gap-4 text-sm text-slate-400">
        <span v-if="totalCount > 0">
          共 <span class="text-white font-medium">{{ totalCount.toLocaleString() }}</span> 条
        </span>
        <span v-else>
          {{ monitorStore.flows.length.toLocaleString() }} 条连接
        </span>
        <span 
          class="w-2 h-2 rounded-full animate-pulse"
          :class="isPolling ? 'bg-emerald-400' : 'bg-slate-500'"
        />
      </div>
    </div>

    <FlowTable
      :flows="monitorStore.flows"
      :total-count="totalCount"
      :is-sampled="isSampled"
      :has-more="hasMore"
      :is-loading="isLoading"
      @load-more="handleLoadMore"
      @sort="handleSort"
    />
  </div>
</template>
