<script setup lang="ts">
import { ref, computed } from 'vue';
import type { ContainerInfo } from '../types';
import { Search, Hash, Globe, Box } from 'lucide-vue-next';

interface Props {
  containers: ContainerInfo[];
}

const props = defineProps<Props>();

const searchQuery = ref('');
const sortField = ref<keyof ContainerInfo>('name');
const sortDirection = ref<'asc' | 'desc'>('asc');

const filteredContainers = computed(() => {
  let result = [...props.containers];

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase();
    result = result.filter(c =>
      c.name.toLowerCase().includes(query) ||
      c.id.toLowerCase().includes(query) ||
      c.namespace?.toLowerCase().includes(query) ||
      c.ips.some(ip => ip.includes(query))
    );
  }

  result.sort((a, b) => {
    const aVal = a[sortField.value];
    const bVal = b[sortField.value];
    
    if (typeof aVal === 'number' && typeof bVal === 'number') {
      return sortDirection.value === 'asc' ? aVal - bVal : bVal - aVal;
    }
    
    const aStr = String(aVal || '').toLowerCase();
    const bStr = String(bVal || '').toLowerCase();
    return sortDirection.value === 'asc' 
      ? aStr.localeCompare(bStr) 
      : bStr.localeCompare(aStr);
  });

  return result;
});

const toggleSort = (field: keyof ContainerInfo) => {
  if (sortField.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc';
  } else {
    sortField.value = field;
    sortDirection.value = 'asc';
  }
};

const SortIcon = ({ field }: { field: keyof ContainerInfo }) => {
  if (sortField.value !== field) return null;
  return sortDirection.value === 'asc' ? '↑' : '↓';
};
</script>

<template>
  <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-6">
    <div class="flex items-center justify-between mb-6">
      <h3 class="text-sm font-semibold text-slate-200">容器列表</h3>
      <span class="text-xs text-slate-400">{{ filteredContainers.length }} 个容器</span>
    </div>

    <div class="relative max-w-md mb-4">
      <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-slate-400" />
      <input
        v-model="searchQuery"
        type="text"
        placeholder="搜索容器名称、ID、命名空间或IP..."
        class="w-full pl-10 pr-4 py-2 bg-slate-700/50 border border-slate-600 rounded-lg text-sm text-white placeholder-slate-400 focus:outline-none focus:border-cyan-500 transition-colors"
      />
    </div>

    <div class="overflow-x-auto">
      <table class="w-full">
        <thead>
          <tr class="border-b border-slate-700">
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('name')"
            >
              容器名称 <SortIcon field="name" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('id')"
            >
              容器ID <SortIcon field="id" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('namespace')"
            >
              命名空间 <SortIcon field="namespace" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('podName')"
            >
              Pod名称 <SortIcon field="podName" />
            </th>
            <th 
              class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider cursor-pointer hover:text-white transition-colors"
              @click="toggleSort('cgroupId')"
            >
              Cgroup ID <SortIcon field="cgroupId" />
            </th>
            <th class="text-left py-3 px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider">
              IP地址
            </th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-700/50">
          <tr 
            v-for="container in filteredContainers" 
            :key="container.id"
            class="hover:bg-slate-700/30 transition-colors"
          >
            <td class="py-3 px-4">
              <div class="flex items-center gap-2">
                <div class="w-8 h-8 rounded-lg bg-cyan-500/20 flex items-center justify-center">
                  <Box class="w-4 h-4 text-cyan-400" />
                </div>
                <span class="font-medium text-white">{{ container.name }}</span>
              </div>
            </td>
            <td class="py-3 px-4">
              <div class="flex items-center gap-1">
                <Hash class="w-3 h-3 text-slate-500" />
                <span class="font-mono text-sm text-slate-300">{{ container.id }}</span>
              </div>
            </td>
            <td class="py-3 px-4">
              <span 
                v-if="container.namespace"
                class="text-xs font-medium px-2 py-1 rounded bg-purple-500/20 text-purple-400"
              >
                {{ container.namespace }}
              </span>
              <span v-else class="text-slate-500 text-xs">-</span>
            </td>
            <td class="py-3 px-4">
              <span v-if="container.podName" class="text-sm text-slate-300">{{ container.podName }}</span>
              <span v-else class="text-slate-500 text-xs">-</span>
            </td>
            <td class="py-3 px-4">
              <span class="font-mono text-sm text-amber-400">{{ container.cgroupId }}</span>
            </td>
            <td class="py-3 px-4">
              <div class="flex flex-wrap gap-1">
                <div 
                  v-for="(ip, index) in container.ips" 
                  :key="index"
                  class="flex items-center gap-1 text-xs bg-slate-700/50 px-2 py-1 rounded"
                >
                  <Globe class="w-3 h-3 text-cyan-400" />
                  <span class="font-mono text-slate-300">{{ ip }}</span>
                </div>
              </div>
              <span v-if="container.ips.length === 0" class="text-slate-500 text-xs">-</span>
            </td>
          </tr>
          <tr v-if="filteredContainers.length === 0">
            <td colspan="6" class="py-8 text-center text-slate-500">
              暂无容器数据
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
