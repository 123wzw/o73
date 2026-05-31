import type { FlowData, TopologyNode, TopologyEdge, HeatmapData, Stats } from '../types';

export interface WorkerMessage {
  type: 'processFlows' | 'processTopology' | 'processHeatmap' | 'processStats' | 'calculateAverages';
  payload: any;
}

export interface WorkerResponse {
  type: string;
  result: any;
  error?: string;
  processingTime: number;
}

interface DataPoint {
  x: number;
  y: number;
  index: number;
}

function triangleArea(x1: number, y1: number, x2: number, y2: number, x3: number, y3: number): number {
  return Math.abs((x1 * (y2 - y3) + x2 * (y3 - y1) + x3 * (y1 - y2)) / 2.0);
}

function LTTB(data: DataPoint[], threshold: number): DataPoint[] {
  if (threshold <= 2 || data.length <= threshold) {
    return data;
  }

  const sorted = [...data].sort((a, b) => a.x - b.x);
  const sampled: DataPoint[] = [sorted[0]];
  const bucketSize = (sorted.length - 2) / (threshold - 2);

  for (let i = 0; i < threshold - 2; i++) {
    const startIdx = Math.floor((i + 1) * bucketSize) + 1;
    let endIdx = Math.floor((i + 2) * bucketSize) + 1;
    
    if (endIdx > sorted.length - 1) {
      endIdx = sorted.length - 1;
    }

    let avgX = 0;
    let avgY = 0;
    for (let j = startIdx; j < endIdx; j++) {
      avgX += sorted[j].x;
      avgY += sorted[j].y;
    }
    avgX /= (endIdx - startIdx);
    avgY /= (endIdx - startIdx);

    const prevPoint = sampled[sampled.length - 1];
    const nextPoint = sorted[endIdx];

    let maxArea = -1;
    let nextIdx = startIdx;

    for (let j = startIdx; j < endIdx; j++) {
      const area = triangleArea(
        prevPoint.x, prevPoint.y,
        avgX, avgY,
        sorted[j].x, sorted[j].y
      );
      if (area > maxArea) {
        maxArea = area;
        nextIdx = j;
      }
    }

    sampled.push(sorted[nextIdx]);
  }

  sampled.push(sorted[sorted.length - 1]);
  return sampled;
}

function processFlows(flows: FlowData[], threshold: number = 500, sortBy: string = ''): FlowData[] {
  if (flows.length <= threshold) {
    return flows;
  }

  if (sortBy === 'latency') {
    const sorted = [...flows].sort((a, b) => b.latencyMs - a.latencyMs);
    const topN = Math.floor(threshold * 0.75);
    const top = sorted.slice(0, topN);
    const remaining = sorted.slice(topN);

    const points: DataPoint[] = remaining.map((f, i) => ({
      x: i,
      y: f.latencyMs,
      index: i
    }));

    const sampled = LTTB(points, threshold - topN);
    return [...top, ...sampled.map(p => remaining[p.index])];
  }

  const points: DataPoint[] = flows.map((f, i) => ({
    x: i,
    y: f.latencyMs,
    index: i
  }));

  const sampled = LTTB(points, threshold);
  return sampled.map(p => flows[p.index]);
}

function processTopology(nodes: TopologyNode[], edges: TopologyEdge[], maxNodes: number = 200) {
  if (nodes.length <= maxNodes) {
    return { nodes, edges };
  }

  const nodeImportance: Record<string, number> = {};
  
  for (const edge of edges) {
    let latencyWeight = 1;
    if (edge.latencyMs > 50) latencyWeight = 2;
    else if (edge.latencyMs > 20) latencyWeight = 1.5;

    let packetWeight = 1;
    if (edge.packetCount > 1000) packetWeight = 2;
    else if (edge.packetCount > 100) packetWeight = 1.5;

    const importance = latencyWeight * packetWeight;
    nodeImportance[edge.source] = (nodeImportance[edge.source] || 0) + importance;
    nodeImportance[edge.target] = (nodeImportance[edge.target] || 0) + importance;
  }

  const sortedNodes = [...nodes].sort((a, b) => 
    (nodeImportance[b.id] || 0) - (nodeImportance[a.id] || 0)
  );

  const keptNodes = sortedNodes.slice(0, maxNodes);
  const keptNodeIds = new Set(keptNodes.map(n => n.id));

  const filteredEdges = edges.filter(e => 
    keptNodeIds.has(e.source) && keptNodeIds.has(e.target)
  );

  return {
    nodes: keptNodes,
    edges: filteredEdges,
    totalNodes: nodes.length,
    totalEdges: edges.length,
    isSampled: true
  };
}

function processHeatmap(data: HeatmapData[], threshold: number = 500): HeatmapData[] {
  if (data.length <= threshold) {
    return data;
  }

  const sorted = [...data].sort((a, b) => a.value - b.value);
  
  const points: DataPoint[] = sorted.map((d, i) => ({
    x: i,
    y: d.value,
    index: i
  }));

  const sampled = LTTB(points, threshold);
  return sampled.map(p => sorted[p.index]);
}

function processStats(flows: FlowData[]): Stats {
  let totalPackets = 0;
  let totalBytes = 0;
  let totalLatency = 0;
  let minLatency = Infinity;
  let maxLatency = 0;
  const latencyBuckets: Record<string, number> = {
    '<1ms': 0,
    '1-10ms': 0,
    '10-50ms': 0,
    '50-100ms': 0,
    '>100ms': 0
  };

  for (const flow of flows) {
    totalPackets += flow.packetCount;
    totalBytes += flow.byteCount;
    totalLatency += flow.latencyMs;
    minLatency = Math.min(minLatency, flow.latencyMs);
    maxLatency = Math.max(maxLatency, flow.latencyMs);

    if (flow.latencyMs < 1) latencyBuckets['<1ms']++;
    else if (flow.latencyMs < 10) latencyBuckets['1-10ms']++;
    else if (flow.latencyMs < 50) latencyBuckets['10-50ms']++;
    else if (flow.latencyMs < 100) latencyBuckets['50-100ms']++;
    else latencyBuckets['>100ms']++;
  }

  return {
    eventCount: 0,
    flowCount: flows.length,
    containerCount: 0,
    nodeCount: 0,
    edgeCount: 0,
    totalPackets,
    totalBytes,
    avgLatencyMs: flows.length > 0 ? totalLatency / flows.length : 0,
    minLatencyMs: minLatency === Infinity ? 0 : minLatency,
    maxLatencyMs: maxLatency,
    latencyBuckets,
    timestamp: Date.now()
  };
}

function calculateAverages(data: number[], windowSize: number = 10): { values: number[]; avg: number; smoothed: number[] } {
  if (data.length === 0) {
    return { values: [], avg: 0, smoothed: [] };
  }

  const sum = data.reduce((a, b) => a + b, 0);
  const avg = sum / data.length;

  const smoothed: number[] = [];
  for (let i = 0; i < data.length; i++) {
    const start = Math.max(0, i - Math.floor(windowSize / 2));
    const end = Math.min(data.length, i + Math.ceil(windowSize / 2));
    const window = data.slice(start, end);
    const windowAvg = window.reduce((a, b) => a + b, 0) / window.length;
    smoothed.push(windowAvg);
  }

  return {
    values: data,
    avg,
    smoothed
  };
}

self.onmessage = (e: MessageEvent<WorkerMessage>) => {
  const startTime = performance.now();
  
  try {
    const { type, payload } = e.data;
    let result: any;

    switch (type) {
      case 'processFlows':
        result = processFlows(payload.flows, payload.threshold, payload.sortBy);
        break;
      case 'processTopology':
        result = processTopology(payload.nodes, payload.edges, payload.maxNodes);
        break;
      case 'processHeatmap':
        result = processHeatmap(payload.data, payload.threshold);
        break;
      case 'processStats':
        result = processStats(payload.flows);
        break;
      case 'calculateAverages':
        result = calculateAverages(payload.data, payload.windowSize);
        break;
      default:
        throw new Error(`Unknown message type: ${type}`);
    }

    const processingTime = performance.now() - startTime;
    
    self.postMessage({
      type: `${type}Result`,
      result,
      processingTime
    } as WorkerResponse);
  } catch (error) {
    const processingTime = performance.now() - startTime;
    
    self.postMessage({
      type: 'error',
      result: null,
      error: error instanceof Error ? error.message : 'Unknown error',
      processingTime
    } as WorkerResponse);
  }
};

export {};
