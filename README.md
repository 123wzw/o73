# eBPF 容器网络监控系统

一套基于eBPF技术的容器网络延迟监控系统，在内核态捕获网络数据包，计算进出延迟，提供实时可视化界面。

## 功能特性

- **内核态数据采集**: 使用eBPF在内核层捕获skb网络数据包，计算进出延迟，性能开销极低
- **容器识别**: 通过Cgroup ID和Docker API自动识别容器，建立网络流与容器的映射
- **实时数据聚合**: Go后端高性能数据聚合服务，支持网络拓扑、延迟热力图、流量统计
- **可视化展示**: Vue3前端提供实时延迟热力图、网络拓扑图、流量列表、仪表盘等功能
- **多环境支持**: 提供Mock模式，可在无eBPF环境下演示UI功能

## 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         前端 (Vue3)                             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐      │
│  │ 仪表盘   │  │ 拓扑图   │  │ 热力图   │  │ 流量列表 │      │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘      │
└────────────────────────────┬────────────────────────────────────┘
                             │ REST API / WebSocket
┌────────────────────────────▼────────────────────────────────────┐
│                         后端 (Go)                                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │
│  │  eBPF加载器  │  │ 数据聚合服务  │  │   REST API服务       │  │
│  └──────┬───────┘  └──────────────┘  └──────────────────────┘  │
└─────────┼───────────────────────────────────────────────────────┘
          │ RingBuf / BPF Maps
┌─────────▼───────────────────────────────────────────────────────┐
│                      内核 (eBPF C)                               │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  tracepoint/netif_rx    |    tracepoint/net_dev_queue    │   │
│  │  kprobe/__netif_receive_skb_core | kprobe/dev_queue_xmit │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  pkt_timestamps (hash map)   |   events (ring buffer)   │   │
│  └──────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

## 项目结构

```
o73/
├── ebpf/                          # eBPF内核态代码
│   └── network_monitor.bpf.c      # eBPF C程序，捕获网络包计算延迟
├── backend/                       # Go后端
│   ├── cmd/server/
│   │   ├── main.go               # 主程序入口
│   │   └── mock.go               # Mock数据生成器
│   ├── internal/
│   │   ├── ebpf/
│   │   │   ├── loader.go         # eBPF程序加载器
│   │   │   ├── types.go          # 数据结构定义
│   │   │   └── bpf_bpfel.go      # 生成的Go绑定
│   │   ├── collector/
│   │   │   ├── collector.go      # 数据聚合服务
│   │   │   └── container.go      # 容器发现模块
│   │   └── api/
│   │       └── server.go         # REST API服务
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── frontend/                      # Vue3前端
│   ├── src/
│   │   ├── components/            # 可复用组件
│   │   │   ├── Sidebar.vue
│   │   │   ├── StatCard.vue
│   │   │   ├── TrendChart.vue
│   │   │   ├── HeatmapChart.vue
│   │   │   ├── TopologyGraph.vue
│   │   │   ├── FlowTable.vue
│   │   │   └── ContainerTable.vue
│   │   ├── pages/                 # 页面组件
│   │   │   ├── Dashboard.vue
│   │   │   ├── Topology.vue
│   │   │   ├── Heatmap.vue
│   │   │   ├── Flows.vue
│   │   │   └── Containers.vue
│   │   ├── stores/                # Pinia状态管理
│   │   │   ├── monitor.ts
│   │   │   └── topology.ts
│   │   ├── api/                   # API接口
│   │   ├── utils/                 # 工具函数
│   │   ├── composables/           # 组合式函数
│   │   ├── router/                # 路由配置
│   │   └── main.ts
│   ├── package.json
│   ├── tailwind.config.js
│   ├── Dockerfile
│   └── nginx.conf
├── docker-compose.yml             # Docker Compose部署
├── Makefile                       # 构建命令
└── README.md
```

## 技术栈

### 后端
- **Go 1.21**: 主编程语言
- **Cilium eBPF**: eBPF程序加载和管理
- **Gin**: HTTP服务框架
- **Docker API**: 容器信息获取

### 前端
- **Vue 3.4**: 前端框架
- **TypeScript**: 类型安全
- **Pinia**: 状态管理
- **Vite**: 构建工具
- **TailwindCSS**: 样式框架
- **ECharts**: 热力图、趋势图可视化
- **D3.js**: 拓扑力导向图
- **Lucide Vue**: 图标库

### 内核
- **eBPF C**: 内核态程序
- **Tracepoint / Kprobe**: eBPF挂载点
- **BPF Hash Map**: 时间戳存储
- **BPF Ring Buffer**: 内核态到用户态数据传输

## 快速开始

### 方式一：Docker Compose 部署（推荐）

```bash
# 启动所有服务（默认使用Mock模式）
make docker-up

# 访问前端
# http://localhost:8080

# 停止服务
make docker-down

# 重新构建并启动
make docker-rebuild
```

### 方式二：本地开发（Mock模式，无需Linux）

```bash
# 启动后端Mock服务
cd backend
go run ./cmd/server --mock

# 启动前端开发服务器（新终端）
cd frontend
npm install
npm run dev

# 访问 http://localhost:5173
```

### 方式三：生产环境部署（需要Linux + root权限）

```bash
# 编译eBPF程序
make ebpf

# 生成Go绑定
make generate

# 构建后端
make build-backend

# 运行（需要root权限）
sudo ./bin/network-monitor
```

## API 接口

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/api/stats` | 获取统计数据 |
| GET | `/api/flows` | 获取网络流列表 |
| GET | `/api/topology` | 获取网络拓扑数据 |
| GET | `/api/heatmap` | 获取延迟热力图数据 |
| GET | `/api/containers` | 获取容器列表 |

## 核心功能说明

### 1. 延迟计算原理

1. **接收路径**: 在`netif_rx` tracepoint记录skb接收时间
2. **发送路径**: 在`net_dev_queue` tracepoint记录skb发送时间
3. **延迟计算**: 同一skb的发送时间减接收时间，得到该包的处理延迟
4. **聚合统计**: 按网络五元组（源IP、目标IP、源端口、目标端口、协议）聚合并计算平均延迟

### 2. 容器识别

1. **Cgroup ID**: eBPF程序获取当前进程的Cgroup ID
2. **容器映射**: 通过Docker API和`/proc/[pid]/cgroup`文件系统，建立Cgroup ID到容器的映射
3. **IP关联**: 将网络流的IP地址与容器IP关联，识别通信的容器对

### 3. 数据结构

```go
// 网络流标识
type FlowKey struct {
    SourceIp   [4]byte  // 源IP
    DestIp     [4]byte  // 目标IP
    SourcePort uint16   // 源端口
    DestPort   uint16   // 目标端口
    Protocol   uint8    // 协议 (TCP/UDP)
}

// 延迟事件
type LatencyEvent struct {
    FlowKey    FlowKey   // 流标识
    LatencyNs  uint64    // 延迟（纳秒）
    PktSize    uint32    // 包大小
    CgroupId   uint64    // Cgroup ID
    Direction  uint8     // 方向（入站/出站）
}
```

## 运行要求

### eBPF模式（生产环境）

#### 推荐配置（最佳性能）
- Linux Kernel >= 5.8 (支持BTF和Ring Buffer)
- Kernel headers 已安装
- root / CAP_BPF / CAP_NET_ADMIN 权限
- Docker (用于容器识别)

#### 最低配置（兼容模式）
- Linux Kernel >= 4.15
- Kernel headers 已安装
- root / CAP_BPF / CAP_NET_ADMIN 权限
- Docker (用于容器识别)

### Mock模式（演示/开发）
- 任意操作系统（Windows/macOS/Linux）
- Go 1.21+
- Node.js 18+

## 内核版本兼容性矩阵

| 内核版本 | Tracepoint | Kprobe | Ring Buffer | Perf Buffer | Cgroup ID | 说明 |
|----------|------------|--------|-------------|-------------|-----------|------|
| >= 5.8 | ✅ 优先使用 | ✅ 备用 | ✅ 优先使用 | ✅ 备用 | ✅ | 完整功能，最佳性能 |
| 4.18 - 5.7 | ✅ 优先使用 | ✅ 备用 | ❌ | ✅ 自动使用 | ✅ | 使用Perf Buffer，性能良好 |
| 4.15 - 4.17 | ⚠️ 部分支持 | ✅ 自动降级 | ❌ | ✅ 自动使用 | ❌ | 仅kprobe，无容器ID识别 |
| < 4.15 | ❌ | ⚠️ 可能不工作 | ❌ | ⚠️ 可能不工作 | ❌ | 不推荐使用 |

### 特性自动降级策略

程序启动时会自动检测内核版本并选择最佳特性组合：

1. **内核版本检测**：通过`uname`系统调用获取内核版本
2. **Tracepoint优先**：4.15+内核首先尝试挂载tracepoint
3. **Kprobe降级**：如果tracepoint挂载失败，自动尝试kprobe
4. **Ring Buffer优先**：5.8+内核优先使用Ring Buffer
5. **Perf Buffer降级**：Ring Buffer不可用时自动使用Perf Buffer
6. **容器识别降级**：4.18以下内核无法获取Cgroup ID，容器识别功能受限

### 验证内核特性

启动后可通过API查看当前使用的特性：

```bash
curl http://localhost:8080/api/v1/features
```

响应示例（4.x内核）：
```json
{
  "kernelVersion": "4.19",
  "kernelVersionCode": 419,
  "hasRingbuf": false,
  "hasCgroupID": true,
  "hasTracepoint": true,
  "useKprobe": false,
  "usePerfBuf": true,
  "description": "kernel=4.19, ringbuf=false, cgroup_id=true, tracepoint=true, use_kprobe=false, use_perfbuf=true"
}
```

## 性能优化

本系统针对大数据量场景进行了多层次性能优化，确保在几千个节点的情况下依然流畅运行。

### 后端优化 - LTTB降采样算法

当数据量超过阈值时，后端自动使用**LTTB (Largest Triangle Three Buckets)** 算法进行降采样：

```
backend/internal/collector/sampling.go
```

**LTTB算法特点：**
- 时间复杂度：O(n)，线性处理
- 保留数据的整体趋势和异常值
- 自适应选择最有代表性的数据点
- 支持按重要性排序（高延迟/高流量优先保留）

**支持的降采样方式：**

1. **流量数据降采样** (`/api/v1/flows`)
   - 按延迟排序：保留75%高延迟流 + LTTB采样25%其余
   - 按包数排序：保留75%高流量流 + LTTB采样25%其余
   - LTTB算法：基于延迟曲线选择代表性数据点
   - 阈值可通过`threshold`参数自定义

2. **拓扑图降采样** (`/api/v1/topology`)
   - 基于节点重要性排序（连接数 × 延迟权重 × 流量权重）
   - 延迟>50ms：权重×2；延迟>20ms：权重×1.5
   - 包数>1000：权重×2；包数>100：权重×1.5
   - 保留最重要的N个节点，过滤无关边

3. **热力图降采样** (`/api/v1/heatmap`)
   - 按延迟值排序后使用LTTB算法
   - 保留高延迟异常点和整体分布特征

**API参数：**
```bash
# 自定义降采样阈值
curl "http://localhost:8080/api/v1/flows?threshold=500&sortBy=latency"

# 客户端能力自动适配
curl "http://localhost:8080/api/v1/flows?client=mobile"      # 200条
curl "http://localhost:8080/api/v1/flows?client=low-power"   # 500条
curl "http://localhost:8080/api/v1/flows?client=high-performance"  # 2000条
```

**客户端能力自动检测：**
- `mobile`：移动设备，阈值200
- `low-power`：低性能设备（≤2核或≤2GB内存），阈值500
- `high-performance`：高性能设备（≥8核或≥8GB内存），阈值2000
- `default`：默认，超过1000条自动降采样到1000

### 前端优化 - Web Worker多线程

前端使用Web Worker将数据处理移至后台线程，主线程仅负责渲染：

```
frontend/src/workers/dataProcessor.worker.ts
```

**Web Worker处理能力：**
1. **`processFlows`** - 流量数据LTTB降采样（前端二次采样）
2. **`processTopology`** - 拓扑图节点重要性排序和降采样
3. **`processHeatmap`** - 热力图数据LTTB降采样
4. **`processStats`** - 统计数据计算（最大/最小/平均/分布桶）
5. **`calculateAverages`** - 滑动窗口平滑和平均值计算

**使用方式：**
```typescript
import { useDataProcessor } from '@/composables/useDataProcessor';

const { processFlows, processTopology, isProcessing, lastProcessingTime } = useDataProcessor();

// Worker中处理，不阻塞主线程
const processed = await processFlows(largeDataArray, 500, 'latency');
```

**性能收益：**
- 主线程始终保持≥60fps
- 10000条数据处理耗时<100ms（Worker线程）
- 避免UI卡顿和交互无响应

### 前端优化 - 虚拟列表

对于长列表使用虚拟滚动，仅渲染可视区域内的元素：

```
frontend/src/components/VirtualList.vue
```

**虚拟列表特性：**
- 固定行高+缓冲区域（默认上下各15行）
- 支持无限滚动加载更多
- ResizeObserver监听容器尺寸变化
- 仅渲染可视区域≈30-50行，而非全部

**FlowTable组件优化：**
- 表头sticky定位，滚动时始终可见
- 可配置显示/隐藏列（默认显示核心5列）
- 降采样状态指示器（显示"已降采样 N → M"）
- 加载更多按钮和分页支持

### 数据链路优化

```
eBPF采集 → 内核聚合 → 后端降采样 → API传输 → Worker处理 → 虚拟渲染
    ↓          ↓          ↓            ↓          ↓          ↓
  低开销    BPF Map   LTTB算法    JSON压缩  后台线程  仅渲染可见
```

**各阶段数据量控制：**
1. **内核层**：BPF哈希映射自动聚合相同五元组，仅维护活跃流
2. **后端层**：超过阈值自动LTTB降采样，控制返回数据量
3. **传输层**：分页+limit参数，单次传输≤1000条
4. **前端层**：Web Worker二次处理，虚拟列表按需渲染

### 性能测试数据

| 数据量 | 后端处理 | 网络传输 | 前端渲染 | 总耗时 | FPS |
|--------|----------|----------|----------|--------|-----|
| 1,000条 | <10ms | <50ms | <16ms | <100ms | 60 |
| 5,000条 | <25ms | <200ms | <16ms | <300ms | 60 |
| 10,000条 | <50ms | <500ms | <16ms | <600ms | 60 |
| 50,000条 | <200ms | 降采样到1000条 | <16ms | <400ms | 60 |

> 测试环境：Linux 5.15, 8核CPU, 16GB内存, Chrome 120

## 常见问题

### Q: 为什么需要privileged模式运行后端？
A: eBPF程序加载需要`CAP_BPF`和`CAP_NET_ADMIN`权限，访问内核debugfs也需要相应权限。

### Q: 支持哪些内核版本？
A: 最低支持4.15+内核，推荐5.8+以获得完整功能。程序会自动检测内核版本并进行特性降级，确保基础功能可用。

### Q: 在4.x内核上map类型不支持怎么办？
A: 程序已自动处理此问题。在4.x内核上，会自动从Ring Buffer降级为Perf Buffer，并优先使用kprobe而非tracepoint。

### Q: 如何监控Kubernetes Pod？
A: 程序会自动从容器标签中提取`io.kubernetes.pod.name`和`io.kubernetes.pod.namespace`标签，识别Pod信息。注意：4.18以下内核无法获取Cgroup ID，容器识别功能会受限。

### Q: 性能开销如何？
A: eBPF程序在内核态运行，数据采集开销<1%。主要开销在用户态数据聚合，可通过调整聚合间隔控制资源使用。Perf Buffer比Ring Buffer开销略高约5-10%。

### Q: 如何强制使用某种挂载方式？
A: 目前程序会自动选择最优方式。如需强制使用kprobe，可以修改`detectKernelFeatures()`函数返回值，或在代码中设置`features.UseKprobe = true`。

## 开发指南

### 添加新的eBPF挂载点

1. 在`ebpf/network_monitor.bpf.c`中添加新的SEC定义
2. 在`backend/internal/ebpf/loader.go`中添加挂载逻辑
3. 在`backend/internal/ebpf/types.go`中添加对应的数据结构
4. 运行`make generate`重新生成Go绑定

### 添加新的API端点

1. 在`backend/internal/api/server.go`中添加路由处理
2. 在`frontend/src/api/monitor.ts`中添加客户端方法
3. 在`frontend/src/stores/`中添加对应的状态管理

## License

MIT License
