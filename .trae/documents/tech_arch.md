## 1. 架构设计

```mermaid
graph TD
    subgraph "前端层"
        A["Vue3 SPA"]
        B["Vue Router"]
        C["Pinia状态管理"]
        D["ECharts/D3可视化"]
    end

    subgraph "API网关"
        E["RESTful API"]
        F["WebSocket (可选)"]
    end

    subgraph "Go后端"
        G["Gin HTTP服务"]
        H["eBPF加载器"]
        I["数据聚合服务"]
        J["容器发现"]
    end

    subgraph "内核层"
        K["eBPF程序"]
        L["Tracepoint/Kprobe"]
        M["BPF Maps/RingBuf"]
    end

    A --> E
    A --> F
    E --> G
    G --> I
    I --> H
    H --> K
    K --> L
    K --> M
    M --> H
    H --> I
    I --> J
    D --> A
```

## 2. 技术描述

- **前端**：Vue@3.4 + TypeScript + Vite@5 + Pinia + Vue Router@4
- **UI框架**：TailwindCSS@3.4 + Lucide Icons
- **可视化**：ECharts@5.5 (热力图、趋势图) + D3.js@7.8 (拓扑力导向图)
- **HTTP客户端**：Axios@1.6
- **后端**：Go 1.21 + Gin + Cilium eBPF
- **数据格式**：JSON
- **数据刷新**：前端轮询 (2秒间隔)

## 3. 路由定义

| 路由 | 页面 | 功能描述 |
|-------|---------|-------------|
| / | 概览仪表盘 | 展示总体监控指标和趋势图表 |
| /topology | 拓扑视图 | 容器网络拓扑力导向图 |
| /heatmap | 热力图 | 容器间延迟热力图矩阵 |
| /flows | 流量列表 | 网络流量明细列表和筛选 |
| /containers | 容器列表 | 监控容器管理视图 |

## 4. API 定义

### 4.1 类型定义

```typescript
interface FlowKey {
  saddr: string;
  daddr: string;
  sport: number;
  dport: number;
  protocol: string;
}

interface FlowData {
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

interface TopologyNode {
  id: string;
  name: string;
  type: 'container' | 'external';
  ip: string;
  namespace: string;
}

interface TopologyEdge {
  source: string;
  target: string;
  latencyMs: number;
  packetCount: number;
  protocol: string;
}

interface HeatmapData {
  x: string;
  y: string;
  value: number;
  count: number;
}

interface ContainerInfo {
  id: string;
  name: string;
  podName: string;
  namespace: string;
  cgroupId: number;
  ips: string[];
}

interface Stats {
  eventCount: number;
  flowCount: number;
  containerCount: number;
  nodeCount: number;
  edgeCount: number;
  totalPackets: number;
  totalBytes: number;
  avgLatencyMs: number;
  timestamp: number;
}
```

### 4.2 API 端点

| 方法 | 路径 | 描述 | 返回类型 |
|------|------|------|----------|
| GET | /api/v1/health | 健康检查 | { status: string } |
| GET | /api/v1/stats | 获取总体统计 | Stats |
| GET | /api/v1/flows | 获取流量列表 | { flows: FlowData[], count: number } |
| GET | /api/v1/topology | 获取拓扑数据 | { nodes: TopologyNode[], edges: TopologyEdge[] } |
| GET | /api/v1/heatmap | 获取热力图数据 | { data: HeatmapData[] } |
| GET | /api/v1/containers | 获取容器列表 | { containers: ContainerInfo[], count: number } |

## 5. 前端架构

```mermaid
graph TD
    subgraph "应用层"
        A["main.ts 入口"]
        B["App.vue 根组件"]
    end

    subgraph "路由层"
        C["Vue Router"]
        D["路由守卫"]
    end

    subgraph "状态层"
        E["Pinia Stores"]
        E1["monitor.ts (监控数据)"]
        E2["topology.ts (拓扑数据)"]
    end

    subgraph "页面层"
        F["Dashboard.vue"]
        G["Topology.vue"]
        H["Heatmap.vue"]
        I["Flows.vue"]
        J["Containers.vue"]
    end

    subgraph "组件层"
        K["StatCard.vue"]
        L["TrendChart.vue"]
        M["TopologyGraph.vue"]
        N["HeatmapChart.vue"]
        O["FlowTable.vue"]
        P["ContainerTable.vue"]
        Q["Sidebar.vue"]
    end

    subgraph "服务层"
        R["api/client.ts"]
        S["api/monitor.ts"]
    end

    subgraph "工具层"
        T["utils/format.ts"]
        U["utils/color.ts"]
    end

    A --> B
    B --> C
    C --> D
    C --> F
    C --> G
    C --> H
    C --> I
    C --> J
    F --> K
    F --> L
    G --> M
    H --> N
    I --> O
    J --> P
    B --> Q
    E1 --> F
    E1 --> G
    E1 --> H
    E1 --> I
    E2 --> G
    E2 --> M
    S --> E1
    S --> E2
    R --> S
    T --> K
    T --> L
    U --> M
    U --> N
```

## 6. 目录结构

```
frontend/
├── src/
│   ├── api/
│   │   ├── client.ts      # Axios 实例配置
│   │   └── monitor.ts     # API 接口定义
│   ├── components/
│   │   ├── StatCard.vue   # 统计卡片
│   │   ├── TrendChart.vue # 趋势图表
│   │   ├── TopologyGraph.vue # 拓扑图
│   │   ├── HeatmapChart.vue  # 热力图
│   │   ├── FlowTable.vue     # 流量表格
│   │   ├── ContainerTable.vue # 容器表格
│   │   └── Sidebar.vue       # 侧边栏导航
│   ├── composables/
│   │   ├── useMonitor.ts     # 监控数据hook
│   │   └── usePolling.ts     # 轮询hook
│   ├── pages/
│   │   ├── Dashboard.vue     # 仪表盘
│   │   ├── Topology.vue      # 拓扑视图
│   │   ├── Heatmap.vue       # 热力图
│   │   ├── Flows.vue         # 流量列表
│   │   └── Containers.vue    # 容器列表
│   ├── router/
│   │   └── index.ts          # 路由配置
│   ├── stores/
│   │   ├── monitor.ts        # 监控状态
│   │   └── topology.ts       # 拓扑状态
│   ├── types/
│   │   └── index.ts          # TypeScript类型定义
│   ├── utils/
│   │   ├── format.ts         # 格式化工具
│   │   └── color.ts          # 颜色工具
│   ├── App.vue
│   ├── main.ts
│   └── style.css
├── public/
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
├── tailwind.config.js
└── postcss.config.js
```

## 7. 数据模型

### 7.1 Pinia Store - monitor

```typescript
interface MonitorState {
  stats: Stats | null;
  flows: FlowData[];
  containers: ContainerInfo[];
  heatmap: HeatmapData[];
  loading: boolean;
  error: string | null;
  lastUpdate: number;
}

interface MonitorActions {
  fetchStats(): Promise<void>;
  fetchFlows(): Promise<void>;
  fetchContainers(): Promise<void>;
  fetchHeatmap(): Promise<void>;
  fetchAll(): Promise<void>;
  startPolling(interval: number): void;
  stopPolling(): void;
}
```

### 7.2 Pinia Store - topology

```typescript
interface TopologyState {
  nodes: TopologyNode[];
  edges: TopologyEdge[];
  selectedNode: TopologyNode | null;
  loading: boolean;
}

interface TopologyActions {
  fetchTopology(): Promise<void>;
  selectNode(node: TopologyNode | null): void;
}
```
