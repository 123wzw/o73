package collector

import (
	"math"
	"sort"
)

type DataPoint struct {
	X     float64
	Y     float64
	Index int
}

type LTTBPoint struct {
	X         float64
	Y         float64
	SourceIP  string
	DestIP    string
	LatencyMs float64
	Weight    float64
}

func LTTB(data []DataPoint, threshold int) []DataPoint {
	if threshold <= 2 || len(data) <= threshold {
		return data
	}

	sorted := make([]DataPoint, len(data))
	copy(sorted, data)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].X < sorted[j].X
	})

	sampled := make([]DataPoint, 0, threshold)
	sampled = append(sampled, sorted[0])

	bucketSize := float64(len(sorted)-2) / float64(threshold-2)

	for i := 0; i < threshold-2; i++ {
		startIdx := int(float64(i+1)*bucketSize) + 1
		endIdx := int(float64(i+2)*bucketSize) + 1

		if endIdx > len(sorted)-1 {
			endIdx = len(sorted) - 1
		}

		avgX := 0.0
		avgY := 0.0
		count := 0
		for j := startIdx; j < endIdx; j++ {
			avgX += sorted[j].X
			avgY += sorted[j].Y
			count++
		}
		avgX /= float64(count)
		avgY /= float64(count)

		prevPoint := sampled[len(sampled)-1]
		nextPoint := sorted[endIdx]

		area := -1.0
		nextIdx := startIdx

		for j := startIdx; j < endIdx; j++ {
			currArea := triangleArea(
				prevPoint.X, prevPoint.Y,
				avgX, avgY,
				sorted[j].X, sorted[j].Y,
			)
			if currArea > area {
				area = currArea
				nextIdx = j
			}
		}

		sampled = append(sampled, sorted[nextIdx])
	}

	sampled = append(sampled, sorted[len(sorted)-1])
	return sampled
}

func triangleArea(x1, y1, x2, y2, x3, y3 float64) float64 {
	return math.Abs((x1*(y2-y3) + x2*(y3-y1) + x3*(y1-y2)) / 2.0)
}

func LTTBFlows(flows []*FlowData, threshold int) []*FlowData {
	if threshold <= 2 || len(flows) <= threshold {
		return flows
	}

	points := make([]DataPoint, len(flows))
	for i, f := range flows {
		points[i] = DataPoint{
			X:     float64(i),
			Y:     f.LatencyMs,
			Index: i,
		}
	}

	sampled := LTTB(points, threshold)

	result := make([]*FlowData, len(sampled))
	for i, p := range sampled {
		result[i] = flows[p.Index]
	}

	return result
}

func LTTBHeatmap(data []*HeatmapData, threshold int) []*HeatmapData {
	if threshold <= 2 || len(data) <= threshold {
		return data
	}

	sorted := make([]*HeatmapData, len(data))
	copy(sorted, data)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Value < sorted[j].Value
	})

	points := make([]DataPoint, len(sorted))
	for i, d := range sorted {
		points[i] = DataPoint{
			X:     float64(i),
			Y:     d.Value,
			Index: i,
		}
	}

	sampled := LTTB(points, threshold)

	result := make([]*HeatmapData, len(sampled))
	for i, p := range sampled {
		result[i] = sorted[p.Index]
	}

	return result
}

func LTTBTopology(nodes []*TopologyNode, edges []*TopologyEdge, maxNodes int) ([]*TopologyNode, []*TopologyEdge) {
	if len(nodes) <= maxNodes {
		return nodes, edges
	}

	nodeImportance := make(map[string]float64)
	for _, edge := range edges {
		latencyWeight := 1.0
		if edge.LatencyMs > 50 {
			latencyWeight = 2.0
		} else if edge.LatencyMs > 20 {
			latencyWeight = 1.5
		}

		packetWeight := 1.0
		if edge.PacketCount > 1000 {
			packetWeight = 2.0
		} else if edge.PacketCount > 100 {
			packetWeight = 1.5
		}

		importance := latencyWeight * packetWeight
		nodeImportance[edge.Source] += importance
		nodeImportance[edge.Target] += importance
	}

	sortedNodes := make([]*TopologyNode, len(nodes))
	copy(sortedNodes, nodes)
	sort.Slice(sortedNodes, func(i, j int) bool {
		return nodeImportance[sortedNodes[i].ID] > nodeImportance[sortedNodes[j].ID]
	})

	if len(sortedNodes) > maxNodes {
		sortedNodes = sortedNodes[:maxNodes]
	}

	keptNodeIDs := make(map[string]bool)
	for _, n := range sortedNodes {
		keptNodeIDs[n.ID] = true
	}

	filteredEdges := make([]*TopologyEdge, 0, len(edges))
	for _, e := range edges {
		if keptNodeIDs[e.Source] && keptNodeIDs[e.Target] {
			filteredEdges = append(filteredEdges, e)
		}
	}

	return sortedNodes, filteredEdges
}

func DownsampleFlows(flows []*FlowData, threshold int, sortBy string) []*FlowData {
	if len(flows) <= threshold {
		return flows
	}

	sorted := make([]*FlowData, len(flows))
	copy(sorted, flows)

	switch sortBy {
	case "latency":
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].LatencyMs > sorted[j].LatencyMs
		})
	case "packets":
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].PacketCount > sorted[j].PacketCount
		})
	case "bytes":
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].ByteCount > sorted[j].ByteCount
		})
	default:
		return LTTBFlows(sorted, threshold)
	}

	topN := threshold * 3 / 4
	if topN >= len(sorted) {
		topN = len(sorted) - 1
	}

	topFlows := sorted[:topN]
	remaining := sorted[topN:]

	if len(remaining) > threshold-topN {
		remaining = LTTBFlows(remaining, threshold-topN)
	}

	result := append(topFlows, remaining...)
	return result
}

func SmartDownsample(dataLen int, clientCapability string) int {
	switch clientCapability {
	case "mobile":
		return int(math.Min(float64(dataLen), 200))
	case "low-power":
		return int(math.Min(float64(dataLen), 500))
	case "high-performance":
		return int(math.Min(float64(dataLen), 2000))
	default:
		if dataLen > 1000 {
			return int(math.Min(float64(dataLen), 1000))
		}
		return dataLen
	}
}
