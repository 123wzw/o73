package ebpf

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
)

type KernelFeatures struct {
	HasRingbuf    bool
	HasCgroupID   bool
	HasTracepoint bool
	UseKprobe     bool
	UsePerfBuf    bool
	KernelVersion int
}

type KernelConfig struct {
	HasRingbuf    uint32
	HasCgroupID   uint32
	HasTracepoint uint32
	Reserved      uint32
}

type FlowKey struct {
	Saddr    uint32
	Daddr    uint32
	Sport    uint16
	Dport    uint16
	Protocol uint8
	CgroupID uint32
}

type LatencyEvent struct {
	Key        FlowKey
	LatencyNs  uint64
	Timestamp  uint64
	PktSize    uint32
	Direction  uint8
}

type FlowStats struct {
	FlowKey    FlowKey
	LatencyNs  uint64
	PacketCount uint64
	ByteCount  uint64
	LastUpdate uint64
}

func (k *FlowKey) SourceIP() string {
	return intToIP(k.Saddr)
}

func (k *FlowKey) DestIP() string {
	return intToIP(k.Daddr)
}

func (k *FlowKey) ProtocolName() string {
	switch k.Protocol {
	case 6:
		return "TCP"
	case 17:
		return "UDP"
	case 1:
		return "ICMP"
	default:
		return fmt.Sprintf("Unknown(%d)", k.Protocol)
	}
}

func (k *FlowKey) String() string {
	return fmt.Sprintf("%s:%d -> %s:%d (%s) [cgroup:%d]",
		k.SourceIP(), k.Sport,
		k.DestIP(), k.Dport,
		k.ProtocolName(), k.CgroupID)
}

func intToIP(ip uint32) string {
	return net.IPv4(
		byte(ip),
		byte(ip>>8),
		byte(ip>>16),
		byte(ip>>24),
	).String()
}

func ParseFlowKey(data []byte) FlowKey {
	return FlowKey{
		Saddr:    binary.LittleEndian.Uint32(data[0:4]),
		Daddr:    binary.LittleEndian.Uint32(data[4:8]),
		Sport:    binary.LittleEndian.Uint16(data[8:10]),
		Dport:    binary.LittleEndian.Uint16(data[10:12]),
		Protocol: data[12],
		CgroupID: binary.LittleEndian.Uint32(data[13:17]),
	}
}

func ParseLatencyEvent(data []byte) LatencyEvent {
	return LatencyEvent{
		Key:       ParseFlowKey(data[0:17]),
		LatencyNs: binary.LittleEndian.Uint64(data[17:25]),
		Timestamp: binary.LittleEndian.Uint64(data[25:33]),
		PktSize:   binary.LittleEndian.Uint32(data[33:37]),
		Direction: data[37],
	}
}

func (kf KernelFeatures) String() string {
	return fmt.Sprintf("kernel=%d.%d, ringbuf=%v, cgroup_id=%v, tracepoint=%v, use_kprobe=%v, use_perfbuf=%v",
		kf.KernelVersion/100, kf.KernelVersion%100,
		kf.HasRingbuf, kf.HasCgroupID, kf.HasTracepoint,
		kf.UseKprobe, kf.UsePerfBuf)
}
