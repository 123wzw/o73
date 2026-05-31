import client from './client';
import type {
  Stats,
  FlowData,
  TopologyNode,
  TopologyEdge,
  HeatmapData,
  ContainerInfo,
  FlowsApiResponse,
  TopologyApiResponse,
  HeatmapApiResponse,
} from '../types';

export interface GetFlowsParams {
  limit?: number;
  offset?: number;
  threshold?: number;
  sortBy?: 'latency' | 'packets' | 'bytes' | '';
  client?: 'default' | 'mobile' | 'low-power' | 'high-performance';
}

export interface GetTopologyParams {
  maxNodes?: number;
  threshold?: number;
  client?: 'default' | 'mobile' | 'low-power' | 'high-performance';
}

export interface GetHeatmapParams {
  threshold?: number;
  client?: 'default' | 'mobile' | 'low-power' | 'high-performance';
}

export const getHealth = async (): Promise<{ status: string }> => {
  const response = await client.get<{ status: string; time: number }>('/api/v1/health');
  return response.data;
};

export const getStats = async (): Promise<Stats> => {
  const response = await client.get<Stats>('/api/v1/stats');
  return response.data;
};

export const getFlows = async (params: GetFlowsParams = {}): Promise<FlowsApiResponse> => {
  const response = await client.get<FlowsApiResponse>('/api/v1/flows', { params });
  return response.data;
};

export const getTopology = async (params: GetTopologyParams = {}): Promise<TopologyApiResponse> => {
  const response = await client.get<TopologyApiResponse>('/api/v1/topology', { params });
  return response.data;
};

export const getHeatmap = async (params: GetHeatmapParams = {}): Promise<HeatmapApiResponse> => {
  const response = await client.get<HeatmapApiResponse>('/api/v1/heatmap', { params });
  return response.data;
};

export const getContainers = async (): Promise<{ containers: ContainerInfo[]; count: number }> => {
  const response = await client.get<{ containers: ContainerInfo[]; count: number }>('/api/v1/containers');
  return response.data;
};

export const getClientCapability = (): GetFlowsParams['client'] => {
  const ua = navigator.userAgent.toLowerCase();
  
  if (/mobile|android|iphone|ipad|phone/.test(ua)) {
    return 'mobile';
  }
  
  const cores = navigator.hardwareConcurrency || 4;
  const memory = (navigator as any).deviceMemory || 4;
  
  if (cores <= 2 || memory <= 2) {
    return 'low-power';
  }
  if (cores >= 8 && memory >= 8) {
    return 'high-performance';
  }
  
  return 'default';
};
