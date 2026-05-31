<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import Sidebar from './components/Sidebar.vue';
import { useMonitorStore } from './stores/monitor';

const route = useRoute();
const monitorStore = useMonitorStore();

const pageTitle = computed(() => route.meta.title || '监控系统');
</script>

<template>
  <div class="flex h-full w-full bg-gradient-to-br from-slate-950 via-slate-900 to-slate-850">
    <Sidebar :is-connected="monitorStore.isConnected" />
    
    <main class="flex-1 flex flex-col overflow-hidden">
      <header class="flex items-center justify-between px-8 py-4 border-b border-slate-700/50 bg-slate-900/50 backdrop-blur-sm">
        <div>
          <h1 class="text-xl font-semibold text-white">{{ pageTitle }}</h1>
          <p class="text-xs text-slate-400 mt-0.5">eBPF 容器网络监控系统</p>
        </div>
        
        <div class="flex items-center gap-4">
          <div class="text-right">
            <p class="text-sm text-white font-medium">
              {{ new Date().toLocaleDateString('zh-CN') }}
            </p>
            <p class="text-xs text-slate-400">
              {{ new Date().toLocaleTimeString('zh-CN') }}
            </p>
          </div>
          
          <div class="flex items-center gap-2 px-3 py-1.5 rounded-full bg-slate-800/50 border border-slate-700">
            <span 
              class="w-2 h-2 rounded-full"
              :class="monitorStore.isConnected ? 'bg-emerald-400 animate-pulse' : 'bg-slate-500'"
            />
            <span class="text-xs text-slate-400">
              {{ monitorStore.isConnected ? '已连接' : '未连接' }}
            </span>
          </div>
        </div>
      </header>
      
      <div class="flex-1 overflow-y-auto p-8">
        <router-view />
      </div>
    </main>
  </div>
</template>
