<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue';
import { useMonitorStore } from '../stores/monitor';
import { usePolling } from '../composables/usePolling';
import ContainerTable from '../components/ContainerTable.vue';

const monitorStore = useMonitorStore();

const loadData = async () => {
  await monitorStore.fetchContainers();
};

const { isPolling } = usePolling(loadData, 5000);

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
        <h1 class="text-2xl font-bold text-white">容器列表</h1>
        <p class="text-slate-400 mt-1">查看所有被监控的容器信息</p>
      </div>
      <div class="flex items-center gap-4 text-sm text-slate-400">
        <span>{{ monitorStore.containers.length }} 个容器</span>
        <span 
          class="w-2 h-2 rounded-full animate-pulse"
          :class="isPolling ? 'bg-emerald-400' : 'bg-slate-500'"
        />
      </div>
    </div>

    <ContainerTable :containers="monitorStore.containers" />
  </div>
</template>
