<script setup lang="ts">
import { computed } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { 
  LayoutDashboard, 
  Network, 
  Grid3X3, 
  ListOrdered, 
  Boxes,
  Activity,
  Wifi
} from 'lucide-vue-next';
import { useMonitorStore } from '../stores/monitor';

const route = useRoute();
const router = useRouter();
const monitorStore = useMonitorStore();

const menuItems = [
  { path: '/', label: '仪表盘', icon: LayoutDashboard },
  { path: '/topology', label: '拓扑图', icon: Network },
  { path: '/heatmap', label: '热力图', icon: Grid3X3 },
  { path: '/flows', label: '流量列表', icon: ListOrdered },
  { path: '/containers', label: '容器列表', icon: Boxes },
];

const currentPath = computed(() => route.path);

const connectionStatus = computed(() => {
  return monitorStore.isConnected ? 'connected' : 'disconnected';
});

const navigate = (path: string) => {
  router.push(path);
};
</script>

<template>
  <aside class="fixed left-0 top-0 h-screen w-64 bg-slate-900 border-r border-slate-700 flex flex-col z-50">
    <div class="p-6 border-b border-slate-700">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-lg bg-gradient-to-br from-cyan-500 to-purple-600 flex items-center justify-center">
          <Activity class="w-6 h-6 text-white" />
        </div>
        <div>
          <h1 class="text-lg font-bold text-white">eBPF Monitor</h1>
          <p class="text-xs text-slate-400">网络延迟监控</p>
        </div>
      </div>
    </div>

    <div class="flex-1 py-4 overflow-y-auto">
      <nav class="space-y-1 px-3">
        <button
          v-for="item in menuItems"
          :key="item.path"
          @click="navigate(item.path)"
          class="w-full flex items-center gap-3 px-4 py-3 rounded-lg transition-all duration-200"
          :class="[
            currentPath === item.path
              ? 'bg-gradient-to-r from-cyan-500/20 to-purple-500/20 text-cyan-400 border-l-2 border-cyan-400'
              : 'text-slate-400 hover:text-white hover:bg-slate-800/50'
          ]"
        >
          <component :is="item.icon" class="w-5 h-5" />
          <span class="font-medium text-sm">{{ item.label }}</span>
        </button>
      </nav>
    </div>

    <div class="p-4 border-t border-slate-700">
      <div class="flex items-center gap-3 px-4 py-3 bg-slate-800/50 rounded-lg">
        <div class="relative">
          <Wifi 
            class="w-5 h-5" 
            :class="connectionStatus === 'connected' ? 'text-emerald-400' : 'text-red-400'"
          />
          <span 
            class="absolute -top-1 -right-1 w-2.5 h-2.5 rounded-full animate-pulse"
            :class="connectionStatus === 'connected' ? 'bg-emerald-400' : 'bg-red-400'"
          />
        </div>
        <div class="flex-1 min-w-0">
          <p class="text-sm font-medium text-white truncate">
            {{ connectionStatus === 'connected' ? '已连接' : '未连接' }}
          </p>
          <p v-if="monitorStore.lastUpdate" class="text-xs text-slate-400">
            最后更新: {{ new Date(monitorStore.lastUpdate).toLocaleTimeString() }}
          </p>
        </div>
      </div>
    </div>
  </aside>
</template>
