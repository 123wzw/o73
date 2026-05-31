import { defineStore } from 'pinia';
import { ref, computed, shallowRef } from 'vue';
import type { Stats, FlowData, ContainerInfo, HeatmapData } from '../types';
import {
  getStats,
  getFlows,
  getContainers,
  getHeatmap,
  getClientCapability,
  type GetFlowsParams,
} from '../api/monitor';
import { useDataProcessor } from '../composables/useDataProcessor';

export const useMonitorStore = defineStore('monitor', () => {
  const stats = ref<Stats | null>(null);
  const flows = ref<FlowData[]>([]);
  const containers = ref<ContainerInfo[]>([]);
  const heatmap = ref<HeatmapData[]>([]);
  const loading = ref(false);
  const error = ref<string | null>(null);
  const lastUpdate = ref<number>(0);
  const clientCapability = ref<GetFlowsParams['client']>('default');

  const flowsPagination = ref({
    totalCount: 0,
    count: 0,
    limit: 100,
    offset: 0,
    hasMore: false,
    isSampled: false,
  });

  const topologyMeta = shallowRef({
    totalNodeCount: 0,
    totalEdgeCount: 0,
    isSampled: false,
  });

  const heatmapMeta = shallowRef({
    totalCount: 0,
    isSampled: false,
    threshold: 500,
  });

  const dataProcessor = useDataProcessor();

  let pollingInterval: number | null = null;

  const initClientCapability = () => {
    clientCapability.value = getClientCapability();
  };

  const fetchStats = async () => {
    try {
      loading.value = true;
      const rawStats = await getStats();
      
      if (flows.value.length > 0) {
        const processedStats = await dataProcessor.processStats(flows.value);
        stats.value = {
          ...processedStats,
          eventCount: rawStats.eventCount,
          containerCount: rawStats.containerCount,
          nodeCount: rawStats.nodeCount,
          edgeCount: rawStats.edgeCount,
        };
      } else {
        stats.value = rawStats;
      }
      
      lastUpdate.value = Date.now();
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch stats';
    } finally {
      loading.value = false;
    }
  };

  const fetchFlows = async (params: Partial<GetFlowsParams> = {}) => {
    try {
      const fullParams: GetFlowsParams = {
        limit: flowsPagination.value.limit,
        offset: flowsPagination.value.offset,
        client: clientCapability.value,
        ...params,
      };

      const result = await getFlows(fullParams);
      flows.value = result.flows;
      
      flowsPagination.value = {
        totalCount: result.totalCount,
        count: result.count,
        limit: result.limit,
        offset: result.offset,
        hasMore: result.hasMore,
        isSampled: result.isSampled || false,
      };
      
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch flows';
    }
  };

  const fetchMoreFlows = async () => {
    if (!flowsPagination.value.hasMore || loading.value) return;
    
    try {
      loading.value = true;
      const result = await getFlows({
        limit: flowsPagination.value.limit,
        offset: flowsPagination.value.offset + flowsPagination.value.limit,
        client: clientCapability.value,
      });
      
      flows.value = [...flows.value, ...result.flows];
      
      flowsPagination.value = {
        ...flowsPagination.value,
        offset: result.offset,
        hasMore: result.hasMore,
        count: flows.value.length,
      };
      
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch more flows';
    } finally {
      loading.value = false;
    }
  };

  const fetchContainers = async () => {
    try {
      const result = await getContainers();
      containers.value = result.containers;
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch containers';
    }
  };

  const fetchHeatmap = async (params: { threshold?: number } = {}) => {
    try {
      const result = await getHeatmap({
        threshold: params.threshold,
        client: clientCapability.value,
      });
      
      heatmap.value = result.data;
      heatmapMeta.value = {
        totalCount: result.totalCount,
        isSampled: result.isSampled,
        threshold: result.threshold,
      };
      
      error.value = null;
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch heatmap';
    }
  };

  const fetchAll = async () => {
    await Promise.all([
      fetchStats(),
      fetchFlows(),
      fetchContainers(),
      fetchHeatmap(),
    ]);
  };

  const startPolling = (interval: number = 2000) => {
    if (pollingInterval) {
      clearInterval(pollingInterval);
    }
    pollingInterval = window.setInterval(() => {
      fetchAll();
    }, interval);
  };

  const stopPolling = () => {
    if (pollingInterval) {
      clearInterval(pollingInterval);
      pollingInterval = null;
    }
  };

  const setFlowsPagination = (pagination: Partial<typeof flowsPagination.value>) => {
    flowsPagination.value = { ...flowsPagination.value, ...pagination };
  };

  const isConnected = computed(() => stats.value !== null && error.value === null);
  const isDataSampled = computed(() => 
    flowsPagination.value.isSampled || 
    topologyMeta.value.isSampled || 
    heatmapMeta.value.isSampled
  );

  initClientCapability();

  return {
    stats,
    flows,
    containers,
    heatmap,
    loading,
    error,
    lastUpdate,
    clientCapability,
    flowsPagination,
    topologyMeta,
    heatmapMeta,
    isConnected,
    isDataSampled,
    dataProcessor,
    fetchStats,
    fetchFlows,
    fetchMoreFlows,
    fetchContainers,
    fetchHeatmap,
    fetchAll,
    startPolling,
    stopPolling,
    setFlowsPagination,
  };
});
