package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"ebpf-network-monitor/internal/api"
	"ebpf-network-monitor/internal/collector"
	ebpfmonitor "ebpf-network-monitor/internal/ebpf"
)

func main() {
	addr := flag.String("addr", ":8080", "API server address")
	ebpfPath := flag.String("ebpf", "../../ebpf", "Path to eBPF object files")
	mockMode := flag.Bool("mock", false, "Run in mock mode without loading eBPF")
	flag.Parse()

	if err := os.Setenv("EBPF_ASSET_PATH", *ebpfPath); err != nil {
		log.Printf("Warning: could not set EBPF_ASSET_PATH: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("Received signal: %v", sig)
		cancel()
	}()

	var loader *ebpfmonitor.Loader
	if !*mockMode {
		loader = ebpfmonitor.NewLoader()
		if err := loader.Load(ctx); err != nil {
			log.Printf("Warning: Failed to load eBPF program: %v", err)
			log.Println("Falling back to mock mode...")
			*mockMode = true
			loader = nil
		} else {
			defer loader.Close()
			log.Println("eBPF program loaded successfully")
		}
	} else {
		log.Println("Running in mock mode")
	}

	c := collector.NewCollector(loader)
	c.Start(ctx)

	server := api.NewServer(c, *addr)
	if err := server.Start(ctx); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}

	if *mockMode {
		c.SetMockFeatures(ebpfmonitor.KernelFeatures{
			KernelVersion: 515,
			HasRingbuf:    true,
			HasCgroupID:   true,
			HasTracepoint: true,
			UseKprobe:     false,
			UsePerfBuf:    false,
		})
		go startMockDataGenerator(ctx, c)
	}

	log.Println("eBPF Network Monitor started successfully")
	<-ctx.Done()
	log.Println("Shutting down...")
}

func startMockDataGenerator(ctx context.Context, c *collector.Collector) {
	log.Println("Starting mock data generator")
	go generateMockFlows(ctx, c)
	go generateMockContainers(ctx, c)
}
