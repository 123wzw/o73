package main

import (
	"context"
	"fmt"
	"math/rand"
	"net"
	"time"

	"ebpf-network-monitor/internal/collector"
)

var mockContainers = []*collector.ContainerInfo{
	{
		ID:        "container1",
		Name:      "web-service",
		PodName:   "web-pod-1",
		Namespace: "default",
		CgroupID:  1001,
		IPs:       []string{"10.244.1.10"},
	},
	{
		ID:        "container2",
		Name:      "api-service",
		PodName:   "api-pod-1",
		Namespace: "default",
		CgroupID:  1002,
		IPs:       []string{"10.244.1.11"},
	},
	{
		ID:        "container3",
		Name:      "db-service",
		PodName:   "db-pod-1",
		Namespace: "database",
		CgroupID:  1003,
		IPs:       []string{"10.244.1.12"},
	},
	{
		ID:        "container4",
		Name:      "cache-service",
		PodName:   "cache-pod-1",
		Namespace: "cache",
		CgroupID:  1004,
		IPs:       []string{"10.244.1.13"},
	},
}

var mockIPs = []string{
	"10.244.1.10", "10.244.1.11", "10.244.1.12", "10.244.1.13",
	"10.244.1.14", "10.244.2.10", "10.244.2.11",
	"172.217.160.78", "151.101.1.69", "52.84.124.90",
}

var mockPorts = []uint16{80, 443, 8080, 5432, 6379, 27017, 3306, 9090, 3000, 8000}

var protocols = []string{"TCP", "UDP"}

func generateMockFlows(ctx context.Context, c *collector.Collector) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			generateMockFlow(c)
		}
	}
}

func generateMockFlow(c *collector.Collector) {
	c.mu.Lock()
	defer c.mu.Unlock()

	srcIP := mockIPs[rand.Intn(len(mockIPs))]
	dstIP := mockIPs[rand.Intn(len(mockIPs))]

	for srcIP == dstIP {
		dstIP = mockIPs[rand.Intn(len(mockIPs))]
	}

	srcPort := mockPorts[rand.Intn(len(mockPorts))]
	dstPort := mockPorts[rand.Intn(len(mockPorts))]
	protocol := protocols[rand.Intn(len(protocols))]

	latencyNs := uint64(rand.Int63n(50000000) + 1000000)
	latencyUs := latencyNs / 1000
	latencyMs := float64(latencyNs) / 1000000.0

	pktSize := uint32(rand.Intn(1400) + 64)

	c.eventCount++

	container := findMockContainer(srcIP)
	containerID := ""
	if container != nil {
		containerID = container.ID
	}

	flowKey := formatFlowKey(srcIP, srcPort, dstIP, dstPort, protocol)

	direction := "egress"
	if rand.Intn(2) == 0 {
		direction = "ingress"
	}

	if flow, exists := c.flows[flowKey]; exists {
		flow.LatencyUs = (flow.LatencyUs*7 + latencyUs*3) / 10
		flow.LatencyMs = (flow.LatencyMs*7 + latencyMs*3) / 10
		flow.PacketCount++
		flow.ByteCount += uint64(pktSize)
		flow.LastUpdate = time.Now()
	} else {
		c.flows[flowKey] = &collector.FlowData{
			SourceIP:    srcIP,
			SourcePort:  srcPort,
			DestIP:      dstIP,
			DestPort:    dstPort,
			Protocol:    protocol,
			LatencyMs:   latencyMs,
			LatencyUs:   latencyUs,
			PacketCount: 1,
			ByteCount:   uint64(pktSize),
			ContainerID: containerID,
			LastUpdate:  time.Now(),
			Direction:   direction,
		}
	}

	updateMockTopology(c, srcIP, dstIP, protocol, latencyMs)
	updateMockHeatmap(c, srcIP, dstIP, latencyMs)
}

func updateMockTopology(c *collector.Collector, srcIP, dstIP, protocol string, latencyMs float64) {
	srcNodeID := srcIP
	if _, exists := c.nodes[srcNodeID]; !exists {
		container := findMockContainer(srcIP)
		name := srcIP
		typ := "external"
		namespace := ""
		if container != nil {
			name = container.Name
			typ = "container"
			namespace = container.Namespace
		}
		c.nodes[srcNodeID] = &collector.TopologyNode{
			ID:        srcNodeID,
			Name:      name,
			Type:      typ,
			IP:        srcIP,
			Namespace: namespace,
		}
	}

	dstNodeID := dstIP
	if _, exists := c.nodes[dstNodeID]; !exists {
		container := findMockContainer(dstIP)
		name := dstIP
		typ := "external"
		namespace := ""
		if container != nil {
			name = container.Name
			typ = "container"
			namespace = container.Namespace
		}
		c.nodes[dstNodeID] = &collector.TopologyNode{
			ID:        dstNodeID,
			Name:      name,
			Type:      typ,
			IP:        dstIP,
			Namespace: namespace,
		}
	}

	edgeKey := srcIP + "->" + dstIP + ":" + protocol
	if edge, exists := c.edges[edgeKey]; exists {
		edge.LatencyMs = (edge.LatencyMs*7 + latencyMs*3) / 10
		edge.PacketCount++
	} else {
		c.edges[edgeKey] = &collector.TopologyEdge{
			Source:      srcNodeID,
			Target:      dstNodeID,
			LatencyMs:   latencyMs,
			PacketCount: 1,
			Protocol:    protocol,
		}
	}
}

func updateMockHeatmap(c *collector.Collector, srcIP, dstIP string, latencyMs float64) {
	x := findMockContainerName(srcIP)
	y := findMockContainerName(dstIP)

	heatKey := x + "|" + y
	if data, exists := c.heatmap[heatKey]; exists {
		data.Value = (data.Value*7 + latencyMs*3) / 10
		data.Count++
	} else {
		c.heatmap[heatKey] = &collector.HeatmapData{
			X:     x,
			Y:     y,
			Value: latencyMs,
			Count: 1,
		}
	}
}

func generateMockContainers(ctx context.Context, c *collector.Collector) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			c.containers = make(map[uint32]*collector.ContainerInfo)
			for _, container := range mockContainers {
				c.containers[container.CgroupID] = container
			}
			c.mu.Unlock()
		}
	}
}

func findMockContainer(ip string) *collector.ContainerInfo {
	for _, container := range mockContainers {
		for _, containerIP := range container.IPs {
			if containerIP == ip {
				return container
			}
		}
	}
	return nil
}

func findMockContainerName(ip string) string {
	container := findMockContainer(ip)
	if container != nil {
		return container.Name
	}
	return ip
}

func formatFlowKey(srcIP string, srcPort uint16, dstIP string, dstPort uint16, protocol string) string {
	return net.JoinHostPort(srcIP, fmt.Sprint(srcPort)) + " -> " + net.JoinHostPort(dstIP, fmt.Sprint(dstPort)) + " (" + protocol + ")"
}
