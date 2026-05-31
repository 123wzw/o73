package ebpf

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cilium/ebpf"
	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/perf"
	"github.com/cilium/ebpf/ringbuf"
	"github.com/cilium/ebpf/rlimit"
)

//go:generate go run github.com/cilium/ebpf/cmd/bpf2go -cc clang -cflags "-O2 -g -Wall" bpf ../../../ebpf/network_monitor.bpf.c -- -I/usr/include/x86_64-linux-gnu -I/usr/include

type EventReader interface {
	Close() error
}

type Loader struct {
	objects        *bpfObjects
	links          []link.Link
	ringBuffer     *ringbuf.Reader
	perfBuffer     *perf.Reader
	usePerfBuf     bool
	eventChan      chan LatencyEvent
	statsChan      chan FlowStats
	kernelFeatures KernelFeatures
}

func NewLoader() *Loader {
	return &Loader{
		eventChan: make(chan LatencyEvent, 1000),
		statsChan: make(chan FlowStats, 100),
	}
}

func (l *Loader) GetKernelFeatures() KernelFeatures {
	return l.kernelFeatures
}

func detectKernelVersion() (int, error) {
	var utsname syscall.Utsname
	if err := syscall.Uname(&utsname); err != nil {
		return 0, fmt.Errorf("uname: %w", err)
	}

	release := string(utsname.Release[:])
	var major, minor int
	_, err := fmt.Sscanf(release, "%d.%d", &major, &minor)
	if err != nil {
		return 0, fmt.Errorf("parse kernel version: %w", err)
	}

	return major*100 + minor, nil
}

func detectKernelFeatures() KernelFeatures {
	features := KernelFeatures{}

	version, err := detectKernelVersion()
	if err != nil {
		log.Printf("Warning: failed to detect kernel version: %v", err)
		version = 500
	}
	features.KernelVersion = version

	log.Printf("Detected kernel version: %d.%d", version/100, version%100)

	features.HasRingbuf = version >= 508
	features.HasCgroupID = version >= 418
	features.HasTracepoint = version >= 415

	features.UseKprobe = !features.HasTracepoint
	features.UsePerfBuf = !features.HasRingbuf

	log.Printf("Kernel features detected:")
	log.Printf("  RingBuf support: %v (5.8+)", features.HasRingbuf)
	log.Printf("  CgroupID support: %v (4.18+)", features.HasCgroupID)
	log.Printf("  Tracepoint support: %v (4.15+)", features.HasTracepoint)
	log.Printf("  Using kprobe fallback: %v", features.UseKprobe)
	log.Printf("  Using perf buffer: %v", features.UsePerfBuf)

	return features
}

func (l *Loader) Load(ctx context.Context) error {
	if err := rlimit.RemoveMemlock(); err != nil {
		return fmt.Errorf("remove memlock: %w", err)
	}

	l.kernelFeatures = detectKernelFeatures()

	assetPath := os.Getenv("EBPF_ASSET_PATH")
	if assetPath == "" {
		assetPath = "../../ebpf"
	}

	bpfPath := filepath.Join(assetPath, "network_monitor_bpfel.o")

	spec, err := ebpf.LoadCollectionSpec(bpfPath)
	if err != nil {
		return fmt.Errorf("load collection spec: %w", err)
	}

	if err := l.patchCollectionSpec(spec); err != nil {
		return fmt.Errorf("patch collection spec: %w", err)
	}

	l.objects = &bpfObjects{}
	if err := spec.LoadAndAssign(l.objects, nil); err != nil {
		var ve *ebpf.VerifierError
		if errors.As(err, &ve) {
			log.Printf("Verifier error: %+v\n", ve)
		}
		return fmt.Errorf("load and assign: %w", err)
	}

	if err := l.setupKernelConfig(); err != nil {
		l.Close()
		return fmt.Errorf("setup kernel config: %w", err)
	}

	if err := l.attachPrograms(); err != nil {
		l.Close()
		return err
	}

	l.usePerfBuf = l.kernelFeatures.UsePerfBuf
	if err := l.setupEventReader(); err != nil {
		l.Close()
		return fmt.Errorf("setup event reader: %w", err)
	}

	go l.readEvents(ctx)
	go l.readStats(ctx)

	log.Printf("eBPF loader initialized successfully (kernel %d.%d)",
		l.kernelFeatures.KernelVersion/100,
		l.kernelFeatures.KernelVersion%100)

	return nil
}

func (l *Loader) patchCollectionSpec(spec *ebpf.CollectionSpec) error {
	if l.kernelFeatures.UsePerfBuf {
		if ringbufMap, ok := spec.Maps["events_ringbuf"]; ok {
			ringbufMap.Type = ebpf.RingBuf
		}
	}
	return nil
}

func (l *Loader) setupKernelConfig() error {
	cfg := KernelConfig{
		HasRingbuf:    boolToUint32(l.kernelFeatures.HasRingbuf),
		HasCgroupID:   boolToUint32(l.kernelFeatures.HasCgroupID),
		HasTracepoint: boolToUint32(l.kernelFeatures.HasTracepoint),
		Reserved:      0,
	}

	key := uint32(0)
	if err := l.objects.KernelConfig.Put(key, cfg); err != nil {
		return fmt.Errorf("put kernel config: %w", err)
	}

	log.Printf("Kernel config set: ringbuf=%v, cgroup_id=%v, tracepoint=%v",
		l.kernelFeatures.HasRingbuf,
		l.kernelFeatures.HasCgroupID,
		l.kernelFeatures.HasTracepoint)

	return nil
}

func (l *Loader) attachPrograms() error {
	if !l.kernelFeatures.UseKprobe {
		if err := l.attachTracepoints(); err != nil {
			log.Printf("Warning: tracepoint attach failed, falling back to kprobe: %v", err)
			l.kernelFeatures.UseKprobe = true
			l.kernelFeatures.HasTracepoint = false

			cfg := KernelConfig{
				HasRingbuf:    boolToUint32(l.kernelFeatures.HasRingbuf),
				HasCgroupID:   boolToUint32(l.kernelFeatures.HasCgroupID),
				HasTracepoint: 0,
				Reserved:      0,
			}
			key := uint32(0)
			if err := l.objects.KernelConfig.Put(key, cfg); err != nil {
				log.Printf("Warning: failed to update kernel config: %v", err)
			}
		}
	}

	if l.kernelFeatures.UseKprobe {
		if err := l.attachKprobes(); err != nil {
			return fmt.Errorf("attach kprobes: %w", err)
		}
	}

	return nil
}

func (l *Loader) attachTracepoints() error {
	tpRx, err := link.Tracepoint("net", "netif_rx", l.objects.TracepointNetifRx, nil)
	if err != nil {
		return fmt.Errorf("attach netif_rx tracepoint: %w", err)
	}
	l.links = append(l.links, tpRx)

	tpQueue, err := link.Tracepoint("net", "net_dev_queue", l.objects.TracepointNetDevQueue, nil)
	if err != nil {
		return fmt.Errorf("attach net_dev_queue tracepoint: %w", err)
	}
	l.links = append(l.links, tpQueue)

	log.Println("Tracepoints attached successfully")
	return nil
}

func (l *Loader) attachKprobes() error {
	rxProbes := []string{
		"__netif_receive_skb_core",
		"netif_rx",
	}

	rxAttached := false
	for _, probe := range rxProbes {
		prog, err := l.getKprobeProgram(probe)
		if err != nil {
			log.Printf("Warning: no kprobe program for %s: %v", probe, err)
			continue
		}

		kpRx, err := link.Kprobe(probe, prog, nil)
		if err != nil {
			log.Printf("Warning: kprobe %s not available: %v", probe, err)
			continue
		}
		l.links = append(l.links, kpRx)
		log.Printf("Kprobe attached: %s", probe)
		rxAttached = true
		break
	}

	if !rxAttached {
		return fmt.Errorf("failed to attach any receive kprobe")
	}

	txProbes := []string{
		"dev_queue_xmit",
		"__dev_queue_xmit",
	}

	txAttached := false
	for _, probe := range txProbes {
		prog, err := l.getKprobeProgram(probe)
		if err != nil {
			log.Printf("Warning: no kprobe program for %s: %v", probe, err)
			continue
		}

		kpXmit, err := link.Kprobe(probe, prog, nil)
		if err != nil {
			log.Printf("Warning: kprobe %s not available: %v", probe, err)
			continue
		}
		l.links = append(l.links, kpXmit)
		log.Printf("Kprobe attached: %s", probe)
		txAttached = true
		break
	}

	if !txAttached {
		return fmt.Errorf("failed to attach any transmit kprobe")
	}

	log.Println("Kprobes attached successfully")
	return nil
}

func (l *Loader) getKprobeProgram(probeName string) (*ebpf.Program, error) {
	switch probeName {
	case "__netif_receive_skb_core":
		return l.objects.KprobeNetifReceiveSkbCore, nil
	case "netif_rx":
		return l.objects.KprobeNetifRx, nil
	case "dev_queue_xmit":
		return l.objects.KprobeDevQueueXmit, nil
	case "__dev_queue_xmit":
		return l.objects.Kprobe__devQueueXmit, nil
	default:
		return nil, fmt.Errorf("unknown probe: %s", probeName)
	}
}

func (l *Loader) setupEventReader() error {
	if l.usePerfBuf {
		log.Println("Setting up perf event buffer reader...")

		reader, err := perf.NewReader(l.objects.EventsPerfbuf, 4096)
		if err != nil {
			return fmt.Errorf("create perf buffer reader: %w", err)
		}
		l.perfBuffer = reader
		log.Println("Perf buffer reader created successfully")
	} else {
		log.Println("Setting up ring buffer reader...")

		rb, err := ringbuf.NewReader(l.objects.EventsRingbuf)
		if err != nil {
			log.Printf("Warning: ringbuf create failed, falling back to perf buffer: %v", err)
			l.usePerfBuf = true
			return l.setupEventReader()
		}
		l.ringBuffer = rb
		log.Println("Ring buffer reader created successfully")
	}
	return nil
}

func (l *Loader) readEvents(ctx context.Context) {
	defer close(l.eventChan)

	if l.usePerfBuf {
		l.readPerfEvents(ctx)
	} else {
		l.readRingbufEvents(ctx)
	}
}

func (l *Loader) readPerfEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			record, err := l.perfBuffer.Read()
			if err != nil {
				if errors.Is(err, perf.ErrClosed) {
					return
				}
				log.Printf("Error reading from perf buffer: %v", err)
				time.Sleep(10 * time.Millisecond)
				continue
			}

			if record.LostSamples != 0 {
				log.Printf("Perf buffer lost %d samples", record.LostSamples)
			}

			if len(record.RawSample) < 42 {
				log.Printf("Perf sample too short: %d bytes, expected 42", len(record.RawSample))
				continue
			}

			event := ParseLatencyEvent(record.RawSample)
			select {
			case l.eventChan <- event:
			default:
			}
		}
	}
}

func (l *Loader) readRingbufEvents(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			record, err := l.ringBuffer.Read()
			if err != nil {
				if errors.Is(err, ringbuf.ErrClosed) {
					return
				}
				log.Printf("Error reading from ring buffer: %v", err)
				continue
			}

			if len(record.RawSample) < 42 {
				log.Printf("Ringbuf sample too short: %d bytes, expected 42", len(record.RawSample))
				continue
			}

			event := ParseLatencyEvent(record.RawSample)
			select {
			case l.eventChan <- event:
			default:
			}
		}
	}
}

func (l *Loader) readStats(ctx context.Context) {
	defer close(l.statsChan)

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			stats, err := l.GetAllStats()
			if err != nil {
				log.Printf("Error reading stats: %v", err)
				continue
			}

			for _, s := range stats {
				select {
				case l.statsChan <- s:
				default:
				}
			}
		}
	}
}

func (l *Loader) EventChannel() <-chan LatencyEvent {
	return l.eventChan
}

func (l *Loader) StatsChannel() <-chan FlowStats {
	return l.statsChan
}

func (l *Loader) GetAllStats() ([]FlowStats, error) {
	var stats []FlowStats

	iter := l.objects.LatencyStats.Iterate()
	var key FlowKey
	var latency uint64

	for iter.Next(&key, &latency) {
		stats = append(stats, FlowStats{
			FlowKey:   key,
			LatencyNs: latency,
		})
	}

	if err := iter.Err(); err != nil {
		return nil, fmt.Errorf("iterate stats: %w", err)
	}

	return stats, nil
}

func (l *Loader) Close() {
	for _, ln := range l.links {
		ln.Close()
	}
	l.links = nil

	if l.ringBuffer != nil {
		l.ringBuffer.Close()
		l.ringBuffer = nil
	}

	if l.perfBuffer != nil {
		l.perfBuffer.Close()
		l.perfBuffer = nil
	}

	if l.objects != nil {
		l.objects.Close()
		l.objects = nil
	}

	log.Println("eBPF loader closed")
}

func boolToUint32(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

func parseKernelVersion(release string) (int, error) {
	parts := strings.Split(release, ".")
	if len(parts) < 2 {
		return 0, fmt.Errorf("invalid version format: %s", release)
	}

	var major, minor int
	_, err := fmt.Sscanf(parts[0]+"."+parts[1], "%d.%d", &major, &minor)
	if err != nil {
		return 0, err
	}

	return major*100 + minor, nil
}
