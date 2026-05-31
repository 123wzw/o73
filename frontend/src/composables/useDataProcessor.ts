import { ref, shallowRef, onUnmounted } from 'vue';
import type { FlowData, TopologyNode, TopologyEdge, HeatmapData, Stats } from '../types';
import type { WorkerMessage, WorkerResponse } from '../workers/dataProcessor.worker';

type WorkerTask = {
  id: number;
  type: string;
  resolve: (result: any) => void;
  reject: (error: Error) => void;
  startTime: number;
};

export function useDataProcessor() {
  const worker = shallowRef<Worker | null>(null);
  const isProcessing = ref(false);
  const lastProcessingTime = ref(0);
  const taskQueue = ref<WorkerTask[]>([]);
  const taskIdCounter = ref(0);

  const initWorker = () => {
    if (worker.value) return;
    
    try {
      worker.value = new Worker(
        new URL('../workers/dataProcessor.worker.ts', import.meta.url),
        { type: 'module' }
      );

      worker.value.onmessage = (e: MessageEvent<WorkerResponse>) => {
        const { type, result, error, processingTime } = e.data;
        
        lastProcessingTime.value = processingTime;
        isProcessing.value = false;

        const taskType = type.replace('Result', '');
        const task = taskQueue.value.find(t => t.type === taskType);
        
        if (task) {
          taskQueue.value = taskQueue.value.filter(t => t.id !== task.id);
          
          if (error) {
            task.reject(new Error(error));
          } else {
            task.resolve(result);
          }
        }
      };

      worker.value.onerror = (error) => {
        console.error('Worker error:', error);
        isProcessing.value = false;
        
        taskQueue.value.forEach(task => {
          task.reject(new Error(error.message));
        });
        taskQueue.value = [];
      };
    } catch (error) {
      console.error('Failed to create Web Worker:', error);
      throw error;
    }
  };

  const postMessage = (message: WorkerMessage): Promise<any> => {
    return new Promise((resolve, reject) => {
      if (!worker.value) {
        initWorker();
        if (!worker.value) {
          reject(new Error('Failed to initialize Web Worker'));
          return;
        }
      }

      isProcessing.value = true;
      const taskId = ++taskIdCounter.value;
      
      taskQueue.value.push({
        id: taskId,
        type: message.type,
        resolve,
        reject,
        startTime: performance.now()
      });

      worker.value.postMessage(message);
    });
  };

  const processFlows = async (
    flows: FlowData[],
    threshold: number = 500,
    sortBy: string = ''
  ): Promise<FlowData[]> => {
    return postMessage({
      type: 'processFlows',
      payload: { flows, threshold, sortBy }
    });
  };

  const processTopology = async (
    nodes: TopologyNode[],
    edges: TopologyEdge[],
    maxNodes: number = 200
  ): Promise<{
    nodes: TopologyNode[];
    edges: TopologyEdge[];
    totalNodes: number;
    totalEdges: number;
    isSampled: boolean;
  }> => {
    return postMessage({
      type: 'processTopology',
      payload: { nodes, edges, maxNodes }
    });
  };

  const processHeatmap = async (
    data: HeatmapData[],
    threshold: number = 500
  ): Promise<HeatmapData[]> => {
    return postMessage({
      type: 'processHeatmap',
      payload: { data, threshold }
    });
  };

  const processStats = async (flows: FlowData[]): Promise<Stats> => {
    return postMessage({
      type: 'processStats',
      payload: { flows }
    });
  };

  const calculateAverages = async (
    data: number[],
    windowSize: number = 10
  ): Promise<{
    values: number[];
    avg: number;
    smoothed: number[];
  }> => {
    return postMessage({
      type: 'calculateAverages',
      payload: { data, windowSize }
    });
  };

  const terminate = () => {
    if (worker.value) {
      worker.value.terminate();
      worker.value = null;
    }
    taskQueue.value = [];
    isProcessing.value = false;
  };

  onUnmounted(() => {
    terminate();
  });

  return {
    isProcessing,
    lastProcessingTime,
    initWorker,
    processFlows,
    processTopology,
    processHeatmap,
    processStats,
    calculateAverages,
    terminate
  };
}
