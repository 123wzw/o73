import { defineStore } from 'pinia';
import { ref, shallowRef } from 'vue';
import type { TopologyNode, TopologyEdge } from '../types';
import { getTopology, getClientCapability, type GetTopologyParams } from '../api/monitor';
import { useDataProcessor } from '../composables/useDataProcessor';

export const useTopologyStore = defineStore('topology', () => {
  const nodes = ref<TopologyNode[]>([]);
  const edges = ref<TopologyEdge[]>([]);
  const selectedNode = ref<TopologyNode | null>(null);
  const loading = ref(false);

  const meta = shallowRef({
    totalNodeCount: 0,
    totalEdgeCount: 0,
    nodeCount: 0,
    edgeCount: 0,
    isSampled: false,
    maxNodes: 500,
  });

  const dataProcessor = useDataProcessor();

  const fetchTopology = async (params: Partial<GetTopologyParams> = {}) => {
    try {
      loading.value = true;
      
      const fullParams: GetTopologyParams = {
        maxNodes: meta.value.maxNodes,
        client: getClientCapability(),
        ...params,
      };

      const result = await getTopology(fullParams);
      
      meta.value = {
        totalNodeCount: result.totalNodeCount,
        totalEdgeCount: result.totalEdgeCount,
        nodeCount: result.nodeCount,
        edgeCount: result.edgeCount,
        isSampled: result.isSampled,
        maxNodes: result.maxNodes,
      };

      if (result.isSampled || result.nodes.length > 200) {
        const processed = await dataProcessor.processTopology(
          result.nodes,
          result.edges,
          Math.min(200, result.nodes.length)
        );
        
        nodes.value = processed.nodes;
        edges.value = processed.edges;
      } else {
        nodes.value = result.nodes;
        edges.value = result.edges;
      }
      
    } finally {
      loading.value = false;
    }
  };

  const selectNode = (node: TopologyNode | null) => {
    selectedNode.value = node;
  };

  const getNodeIncomingEdges = (nodeId: string) => {
    return edges.value.filter(e => e.target === nodeId);
  };

  const getNodeOutgoingEdges = (nodeId: string) => {
    return edges.value.filter(e => e.source === nodeId);
  };

  return {
    nodes,
    edges,
    selectedNode,
    loading,
    meta,
    fetchTopology,
    selectNode,
    getNodeIncomingEdges,
    getNodeOutgoingEdges,
  };
});
