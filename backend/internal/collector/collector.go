package collector

import (
	"context"
	"log"
	"sync"
	"time"

	ebpfmonitor "ebpf-network-monitor/internal/ebpf"
)

type ContainerInfo struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	PodName   string   `json:"podName"`
	Namespace string   `json:"namespace"`
	CgroupID  uint32   `json:"cgroupId"`
	IPs       []string `json:"ips"`
}

type FlowData struct {
	SourceIP     string        `json:"sourceIp"`
	SourcePort   uint16        `json:"sourcePort"`
	DestIP       string        `json:"destIp"`
	DestPort     uint16        `json:"destPort"`
	Protocol     string        `json:"protocol"`
	LatencyMs    float64       `json:"latencyMs"`
	LatencyUs    uint64        `json:"latencyUs"`
	PacketCount  uint64        `json:"packetCount"`
	ByteCount    uint64        `json:"byteCount"`
	ContainerID  string        `json:"containerId"`
	LastUpdate   time.Time     `json:"lastUpdate"`
	Direction    string        `json:"direction"`
}

type TopologyNode struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	IP        string   `json:"ip"`
	Namespace string   `json:"namespace"`
}

type TopologyEdge struct {
	Source      string  `json:"source"`
	Target      string  `json:"target"`
	LatencyMs   float64 `json:"latencyMs"`
	PacketCount uint64  `json:"packetCount"`
	Protocol    string  `json:"protocol"`
}

type HeatmapData struct {
	X         string  `json:"x"`
	Y         string  `json:"y"`
	Value     float64 `json:"value"`
	Count     uint64  `json:"count"`
}

type Collector struct {
	ebpfLoader     *ebpfmonitor.Loader
	mockFeatures   *ebpfmonitor.KernelFeatures
	containers     map[uint32]*ContainerInfo
	flows          map[string]*FlowData
	nodes          map[string]*TopologyNode
	edges          map[string]*TopologyEdge
	heatmap        map[string]*HeatmapData
	mu             sync.RWMutex
	eventCount     uint64
}

func NewCollector(loader *ebpfmonitor.Loader) *Collector {
	return &Collector{
		ebpfLoader: loader,
		containers: make(map[uint32]*ContainerInfo),
		flows:      make(map[string]*FlowData),
		nodes:      make(map[string]*TopologyNode),
		edges:      make(map[string]*TopologyEdge),
		heatmap:    make(map[string]*HeatmapData),
	}
}

func (c *Collector) Start(ctx context.Context) {
	go c.processEvents(ctx)
	go c.updateContainers(ctx)
	go c.cleanupOldFlows(ctx)
}

func (c *Collector) processEvents(ctx context.Context) {
	eventChan := c.ebpfLoader.EventChannel()

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-eventChan:
			if !ok {
				return
			}
			c.processEvent(event)
		}
	}
}

func (c *Collector) processEvent(event ebpfmonitor.LatencyEvent) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.eventCount++

	flowKey := c.getFlowKey(event.Key)

	latencyUs := event.LatencyNs / 1000
	latencyMs := float64(event.LatencyNs) / 1000000.0

	container := c.containers[event.Key.CgroupID]
	containerID := ""
	if container != nil {
		containerID = container.ID
	}

	direction := "egress"
	if event.Direction == 0 {
		direction = "ingress"
	}

	if flow, exists := c.flows[flowKey]; exists {
		flow.LatencyUs = (flow.LatencyUs*7 + latencyUs*3) / 10
		flow.LatencyMs = (flow.LatencyMs*7 + latencyMs*3) / 10
		flow.PacketCount++
		flow.ByteCount += uint64(event.PktSize)
		flow.LastUpdate = time.Now()
	} else {
		c.flows[flowKey] = &FlowData{
			SourceIP:    event.Key.SourceIP(),
			SourcePort:  event.Key.Sport,
			DestIP:      event.Key.DestIP(),
			DestPort:    event.Key.Dport,
			Protocol:    event.Key.ProtocolName(),
			LatencyMs:   latencyMs,
			LatencyUs:   latencyUs,
			PacketCount: 1,
			ByteCount:   uint64(event.PktSize),
			ContainerID: containerID,
			LastUpdate:  time.Now(),
			Direction:   direction,
		}
	}

	c.updateTopology(event)
	c.updateHeatmap(event, latencyMs)
}

func (c *Collector) getFlowKey(key ebpfmonitor.FlowKey) string {
	return key.String()
}

func (c *Collector) updateTopology(event ebpfmonitor.LatencyEvent) {
	srcIP := event.Key.SourceIP()
	dstIP := event.Key.DestIP()

	srcNodeID := srcIP
	if _, exists := c.nodes[srcNodeID]; !exists {
		container := c.findContainerByIP(srcIP)
		name := srcIP
		typ := "external"
		namespace := ""
		if container != nil {
			name = container.Name
			typ = "container"
			namespace = container.Namespace
		}
		c.nodes[srcNodeID] = &TopologyNode{
			ID:        srcNodeID,
			Name:      name,
			Type:      typ,
			IP:        srcIP,
			Namespace: namespace,
		}
	}

	dstNodeID := dstIP
	if _, exists := c.nodes[dstNodeID]; !exists {
		container := c.findContainerByIP(dstIP)
		name := dstIP
		typ := "external"
		namespace := ""
		if container != nil {
			name = container.Name
			typ = "container"
			namespace = container.Namespace
		}
		c.nodes[dstNodeID] = &TopologyNode{
			ID:        dstNodeID,
			Name:      name,
			Type:      typ,
			IP:        dstIP,
			Namespace: namespace,
		}
	}

	edgeKey := srcIP + "->" + dstIP + ":" + event.Key.ProtocolName()
	latencyMs := float64(event.LatencyNs) / 1000000.0

	if edge, exists := c.edges[edgeKey]; exists {
		edge.LatencyMs = (edge.LatencyMs*7 + latencyMs*3) / 10
		edge.PacketCount++
	} else {
		c.edges[edgeKey] = &TopologyEdge{
			Source:      srcNodeID,
			Target:      dstNodeID,
			LatencyMs:   latencyMs,
			PacketCount: 1,
			Protocol:    event.Key.ProtocolName(),
		}
	}
}

func (c *Collector) updateHeatmap(event ebpfmonitor.LatencyEvent, latencyMs float64) {
	srcIP := event.Key.SourceIP()
	dstIP := event.Key.DestIP()

	x := c.findContainerName(srcIP)
	y := c.findContainerName(dstIP)

	if x == "" {
		x = srcIP
	}
	if y == "" {
		y = dstIP
	}

	heatKey := x + "|" + y
	if data, exists := c.heatmap[heatKey]; exists {
		data.Value = (data.Value*7 + latencyMs*3) / 10
		data.Count++
	} else {
		c.heatmap[heatKey] = &HeatmapData{
			X:     x,
			Y:     y,
			Value: latencyMs,
			Count: 1,
		}
	}
}

func (c *Collector) findContainerByIP(ip string) *ContainerInfo {
	for _, container := range c.containers {
		for _, containerIP := range container.IPs {
			if containerIP == ip {
				return container
			}
		}
	}
	return nil
}

func (c *Collector) findContainerName(ip string) string {
	container := c.findContainerByIP(ip)
	if container != nil {
		return container.Name
	}
	return ip
}

func (c *Collector) updateContainers(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.discoverContainers()
		}
	}
}

func (c *Collector) discoverContainers() {
	containers, err := DiscoverContainers()
	if err != nil {
		log.Printf("Error discovering containers: %v", err)
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.containers = make(map[uint32]*ContainerInfo)
	for _, container := range containers {
		c.containers[container.CgroupID] = container
	}
}

func (c *Collector) cleanupOldFlows(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.cleanup()
		}
	}
}

func (c *Collector) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	timeout := time.Now().Add(-5 * time.Minute)

	for key, flow := range c.flows {
		if flow.LastUpdate.Before(timeout) {
			delete(c.flows, key)
		}
	}

	for key, edge := range c.edges {
		if edge.PacketCount == 0 {
			delete(c.edges, key)
		}
	}

	c.eventCount = 0
}

func (c *Collector) GetFlows() []*FlowData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	flows := make([]*FlowData, 0, len(c.flows))
	for _, flow := range c.flows {
		flows = append(flows, flow)
	}
	return flows
}

func (c *Collector) GetTopology() ([]*TopologyNode, []*TopologyEdge) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	nodes := make([]*TopologyNode, 0, len(c.nodes))
	for _, node := range c.nodes {
		nodes = append(nodes, node)
	}

	edges := make([]*TopologyEdge, 0, len(c.edges))
	for _, edge := range c.edges {
		edges = append(edges, edge)
	}

	return nodes, edges
}

func (c *Collector) GetHeatmap() []*HeatmapData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	data := make([]*HeatmapData, 0, len(c.heatmap))
	for _, d := range c.heatmap {
		data = append(data, d)
	}
	return data
}

func (c *Collector) GetContainers() []*ContainerInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()

	containers := make([]*ContainerInfo, 0, len(c.containers))
	for _, container := range c.containers {
		containers = append(containers, container)
	}
	return containers
}

func (c *Collector) GetEventCount() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.eventCount
}

func (c *Collector) GetKernelFeatures() ebpfmonitor.KernelFeatures {
	if c.mockFeatures != nil {
		return *c.mockFeatures
	}
	if c.ebpfLoader != nil {
		return c.ebpfLoader.GetKernelFeatures()
	}
	return ebpfmonitor.KernelFeatures{
		KernelVersion: 500,
		UsePerfBuf:    true,
		UseKprobe:     true,
	}
}

func (c *Collector) SetMockFeatures(features ebpfmonitor.KernelFeatures) {
	c.mockFeatures = &features
}
