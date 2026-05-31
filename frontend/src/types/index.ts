export interface FlowKey {
  saddr: string;
  daddr: string;
  sport: number;
  dport: number;
  protocol: string;
}

export interface FlowData {
  sourceIp: string;
  sourcePort: number;
  destIp: string;
  destPort: number;
  protocol: string;
  latencyMs: number;
  latencyUs: number;
  packetCount: number;
  byteCount: number;
  containerId: string;
  lastUpdate: string;
  direction: 'ingress' | 'egress';
}

export interface TopologyNode {
  id: string;
  name: string;
  type: 'container' | 'external';
  ip: string;
  namespace: string;
}

export interface TopologyEdge {
  source: string;
  target: string;
  latencyMs: number;
  packetCount: number;
  protocol: string;
}

export interface HeatmapData {
  x: string;
  y: string;
  value: number;
  count: number;
}

export interface ContainerInfo {
  id: string;
  name: string;
  podName: string;
  namespace: string;
  cgroupId: number;
  ips: string[];
}

export interface Stats {
  eventCount: number;
  flowCount: number;
  containerCount: number;
  nodeCount: number;
  edgeCount: number;
  totalPackets: number;
  totalBytes: number;
  avgLatencyMs: number;
  minLatencyMs?: number;
  maxLatencyMs?: number;
  latencyBuckets?: Record<string, number>;
  timestamp: number;
}

export interface PaginatedResponse<T> {
  items: T[];
  totalCount: number;
  count: number;
  limit: number;
  offset: number;
  hasMore: boolean;
  isSampled?: boolean;
  sampledCount?: number;
  processingTime?: number;
}

export interface FlowsApiResponse {
  flows: FlowData[];
  totalCount: number;
  count: number;
  limit: number;
  offset: number;
  hasMore: boolean;
  isSampled?: boolean;
  sampledCount?: number;
}

export interface TopologyApiResponse {
  nodes: TopologyNode[];
  edges: TopologyEdge[];
  nodeCount: number;
  edgeCount: number;
  totalNodeCount: number;
  totalEdgeCount: number;
  isSampled: boolean;
  maxNodes: number;
}

export interface HeatmapApiResponse {
  data: HeatmapData[];
  totalCount: number;
  count: number;
  isSampled: boolean;
  threshold: number;
}

export interface ApiResponse<T> {
  data?: T;
  flows?: FlowData[];
  count?: number;
  nodes?: TopologyNode[];
  edges?: TopologyEdge[];
  containers?: ContainerInfo[];
  status?: string;
  message?: string;
}
