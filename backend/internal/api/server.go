package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ebpf-network-monitor/internal/collector"
)

type FlowData = collector.FlowData
type TopologyNode = collector.TopologyNode
type TopologyEdge = collector.TopologyEdge
type HeatmapData = collector.HeatmapData
type ContainerInfo = collector.ContainerInfo

var (
	LTTBFlows         = collector.LTTBFlows
	LTTBHeatmap       = collector.LTTBHeatmap
	LTTBTopology      = collector.LTTBTopology
	DownsampleFlows   = collector.DownsampleFlows
	SmartDownsample   = collector.SmartDownsample
)

type Server struct {
	router    *gin.Engine
	collector *collector.Collector
	server    *http.Server
	addr      string
}

func NewServer(c *collector.Collector, addr string) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	s := &Server{
		router:    r,
		collector: c,
		addr:      addr,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.router.Use(CORS())

	api := s.router.Group("/api/v1")
	{
		api.GET("/health", s.health)
		api.GET("/features", s.getKernelFeatures)
		api.GET("/flows", s.getFlows)
		api.GET("/topology", s.getTopology)
		api.GET("/heatmap", s.getHeatmap)
		api.GET("/containers", s.getContainers)
		api.GET("/stats", s.getStats)
		api.GET("/ws/events", s.websocketHandler)
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func (s *Server) Start(ctx context.Context) error {
	s.server = &http.Server{
		Addr:    s.addr,
		Handler: s.router,
	}

	go func() {
		log.Printf("API server starting on %s", s.addr)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
		}
	}()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.server.Shutdown(shutdownCtx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	return nil
}

func parseIntQuery(c *gin.Context, name string, defaultValue int) int {
	val := c.Query(name)
	if val == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}
	if parsed < 0 {
		return 0
	}
	return parsed
}

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"time":   time.Now().Unix(),
	})
}

func (s *Server) getKernelFeatures(c *gin.Context) {
	features := s.collector.GetKernelFeatures()
	c.JSON(http.StatusOK, gin.H{
		"kernelVersion": fmt.Sprintf("%d.%d", features.KernelVersion/100, features.KernelVersion%100),
		"kernelVersionCode": features.KernelVersion,
		"hasRingbuf":    features.HasRingbuf,
		"hasCgroupID":   features.HasCgroupID,
		"hasTracepoint": features.HasTracepoint,
		"useKprobe":     features.UseKprobe,
		"usePerfBuf":    features.UsePerfBuf,
		"description":   features.String(),
	})
}

func (s *Server) getFlows(c *gin.Context) {
	flows := s.collector.GetFlows()
	totalCount := len(flows)

	limit := parseIntQuery(c, "limit", 1000)
	offset := parseIntQuery(c, "offset", 0)
	threshold := parseIntQuery(c, "threshold", 0)
	sortBy := c.DefaultQuery("sortBy", "")
	clientCapability := c.DefaultQuery("client", "default")

	if threshold == 0 {
		threshold = SmartDownsample(totalCount, clientCapability)
	}

	if threshold > 0 && totalCount > threshold {
		flows = DownsampleFlows(flows, threshold, sortBy)
	}

	if limit > 0 && offset >= 0 {
		end := offset + limit
		if end > len(flows) {
			end = len(flows)
		}
		if offset < len(flows) {
			flows = flows[offset:end]
		} else {
			flows = []*FlowData{}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"flows":          flows,
		"count":          len(flows),
		"totalCount":     totalCount,
		"sampledCount":   threshold,
		"isSampled":      totalCount > threshold && threshold > 0,
		"hasMore":        offset+len(flows) < totalCount,
		"limit":          limit,
		"offset":         offset,
	})
}

func (s *Server) getTopology(c *gin.Context) {
	nodes, edges := s.collector.GetTopology()
	totalNodes := len(nodes)
	totalEdges := len(edges)

	maxNodes := parseIntQuery(c, "maxNodes", 500)
	threshold := parseIntQuery(c, "threshold", 0)
	clientCapability := c.DefaultQuery("client", "default")

	if threshold == 0 {
		threshold = SmartDownsample(totalNodes, clientCapability)
		maxNodes = threshold
	}

	if totalNodes > maxNodes {
		nodes, edges = LTTBTopology(nodes, edges, maxNodes)
	}

	c.JSON(http.StatusOK, gin.H{
		"nodes":           nodes,
		"edges":           edges,
		"nodeCount":       len(nodes),
		"edgeCount":       len(edges),
		"totalNodeCount":  totalNodes,
		"totalEdgeCount":  totalEdges,
		"isSampled":       totalNodes > maxNodes,
		"maxNodes":        maxNodes,
	})
}

func (s *Server) getHeatmap(c *gin.Context) {
	data := s.collector.GetHeatmap()
	totalCount := len(data)

	threshold := parseIntQuery(c, "threshold", 0)
	clientCapability := c.DefaultQuery("client", "default")

	if threshold == 0 {
		threshold = SmartDownsample(totalCount, clientCapability)
	}

	if threshold > 0 && totalCount > threshold {
		data = LTTBHeatmap(data, threshold)
	}

	c.JSON(http.StatusOK, gin.H{
		"data":         data,
		"count":        len(data),
		"totalCount":   totalCount,
		"isSampled":    totalCount > threshold && threshold > 0,
		"threshold":    threshold,
	})
}

func (s *Server) getContainers(c *gin.Context) {
	containers := s.collector.GetContainers()
	c.JSON(http.StatusOK, gin.H{
		"containers": containers,
		"count":      len(containers),
	})
}

func (s *Server) getStats(c *gin.Context) {
	flows := s.collector.GetFlows()
	containers := s.collector.GetContainers()
	nodes, edges := s.collector.GetTopology()
	eventCount := s.collector.GetEventCount()

	var totalPackets uint64
	var totalBytes uint64
	var avgLatency float64

	for _, flow := range flows {
		totalPackets += flow.PacketCount
		totalBytes += flow.ByteCount
		avgLatency += flow.LatencyMs
	}

	if len(flows) > 0 {
		avgLatency /= float64(len(flows))
	}

	c.JSON(http.StatusOK, gin.H{
		"eventCount":   eventCount,
		"flowCount":    len(flows),
		"containerCount": len(containers),
		"nodeCount":    len(nodes),
		"edgeCount":    len(edges),
		"totalPackets": totalPackets,
		"totalBytes":   totalBytes,
		"avgLatencyMs": avgLatency,
		"timestamp":    time.Now().Unix(),
	})
}

func (s *Server) websocketHandler(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"error": "WebSocket endpoint will be implemented with gorilla/websocket",
		"alternative": "Poll /api/v1/flows, /api/v1/topology, or /api/v1/heatmap for updates",
	})
}
