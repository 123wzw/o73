module ebpf-network-monitor

go 1.21

require (
	github.com/cilium/ebpf v0.12.3
	github.com/docker/docker v24.0.7+incompatible
	github.com/gin-gonic/gin v1.9.1
	github.com/google/gopacket v1.1.19
	github.com/vishvananda/netlink v1.2.1-beta.2
	golang.org/x/sys v0.15.0
)
