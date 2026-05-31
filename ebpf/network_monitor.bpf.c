#include "vmlinux.h"
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_endian.h>
#include <bpf/bpf_tracing.h>
#include <bpf/bpf_core_read.h>
#include <linux/version.h>

#define ETH_P_IP 0x0800
#define ETH_P_IPV6 0x86DD
#define MAX_ENTRIES 10240
#define TASK_COMM_LEN 16
#define PERF_BUFFER_PAGES 64

struct flow_key {
    __u32 saddr;
    __u32 daddr;
    __u16 sport;
    __u16 dport;
    __u8 protocol;
    __u32 cgroup_id;
};

struct latency_event {
    struct flow_key key;
    __u64 latency_ns;
    __u64 timestamp;
    __u32 pkt_size;
    __u8 direction;
    __u32 pad;
};

struct pkt_info {
    __u64 timestamp;
    __u32 pkt_size;
    __u32 cgroup_id;
};

struct kernel_config {
    __u32 has_ringbuf;
    __u32 has_cgroup_id;
    __u32 has_tracepoint;
    __u32 reserved;
};

struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __uint(max_entries, MAX_ENTRIES);
    __type(key, __u64);
    __type(value, struct pkt_info);
} pkt_timestamps SEC(".maps");

struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __uint(max_entries, MAX_ENTRIES);
    __type(key, struct flow_key);
    __type(value, __u64);
} latency_stats SEC(".maps");

struct {
    __uint(type, BPF_MAP_TYPE_ARRAY);
    __uint(max_entries, 1);
    __type(key, __u32);
    __type(value, struct kernel_config);
} kernel_config SEC(".maps");

struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 256 * 1024);
} events_ringbuf SEC(".maps");

struct {
    __uint(type, BPF_MAP_TYPE_PERF_EVENT_ARRAY);
    __uint(key_size, sizeof(__u32));
    __uint(value_size, sizeof(__u32));
    __uint(max_entries, 1024);
} events_perfbuf SEC(".maps");

static __always_inline struct kernel_config *get_kernel_config() {
    __u32 key = 0;
    return bpf_map_lookup_elem(&kernel_config, &key);
}

static __always_inline __u32 get_cgroup_id_compat() {
    struct kernel_config *cfg = get_kernel_config();
    if (cfg && cfg->has_cgroup_id) {
        __u64 cgroup_id = bpf_get_current_cgroup_id();
        return (__u32)(cgroup_id & 0xFFFFFFFF);
    }
    return 0;
}

static __always_inline int send_event(void *ctx, struct latency_event *event) {
    struct kernel_config *cfg = get_kernel_config();
    if (cfg && cfg->has_ringbuf) {
        struct latency_event *rb_event = bpf_ringbuf_reserve(&events_ringbuf, sizeof(*event), 0);
        if (rb_event) {
            __builtin_memcpy(rb_event, event, sizeof(*event));
            bpf_ringbuf_submit(rb_event, 0);
            return 0;
        }
        return -1;
    }
    return bpf_perf_event_output(ctx, &events_perfbuf, BPF_F_CURRENT_CPU, event, sizeof(*event));
}

static __always_inline int parse_ipv4(struct sk_buff *skb, __u32 *saddr, __u32 *daddr,
                                      __u16 *sport, __u16 *dport, __u8 *protocol,
                                      __u32 *pkt_size) {
    void *data_end = (void *)(long)BPF_CORE_READ(skb, data_end);
    void *data = (void *)(long)BPF_CORE_READ(skb, data);
    struct ethhdr *eth = data;

    if ((void *)(eth + 1) > data_end)
        return -1;

    if (eth->h_proto != __constant_htons(ETH_P_IP))
        return -1;

    struct iphdr *ip = (struct iphdr *)(eth + 1);
    if ((void *)(ip + 1) > data_end)
        return -1;

    *saddr = (__u32)ip->saddr;
    *daddr = (__u32)ip->daddr;
    *protocol = ip->protocol;
    *pkt_size = __constant_htons(ip->tot_len);

    if (ip->protocol == IPPROTO_TCP) {
        struct tcphdr *tcp = (struct tcphdr *)(ip + 1);
        if ((void *)(tcp + 1) > data_end)
            return -1;
        *sport = (__u16)tcp->source;
        *dport = (__u16)tcp->dest;
    } else if (ip->protocol == IPPROTO_UDP) {
        struct udphdr *udp = (struct udphdr *)(ip + 1);
        if ((void *)(udp + 1) > data_end)
            return -1;
        *sport = (__u16)udp->source;
        *dport = (__u16)udp->dest;
    } else {
        *sport = 0;
        *dport = 0;
    }

    return 0;
}

static __always_inline void record_rx_timestamp(struct sk_buff *skb, __u32 len) {
    __u64 skb_addr = (__u64)skb;
    __u64 now = bpf_ktime_get_ns();
    __u32 cgroup_id = get_cgroup_id_compat();

    struct pkt_info info = {
        .timestamp = now,
        .pkt_size = len,
        .cgroup_id = cgroup_id,
    };

    bpf_map_update_elem(&pkt_timestamps, &skb_addr, &info, BPF_ANY);
}

static __always_inline int process_tx_packet(void *ctx, struct sk_buff *skb, __u8 direction) {
    __u64 skb_addr = (__u64)skb;
    __u64 now = bpf_ktime_get_ns();

    struct pkt_info *info = bpf_map_lookup_elem(&pkt_timestamps, &skb_addr);
    if (!info) {
        return 0;
    }

    __u64 latency = now - info->timestamp;

    __u32 saddr = 0, daddr = 0;
    __u16 sport = 0, dport = 0;
    __u8 protocol = 0;
    __u32 pkt_size = info->pkt_size;

    parse_ipv4(skb, &saddr, &daddr, &sport, &dport, &protocol, &pkt_size);

    struct flow_key key = {
        .saddr = saddr,
        .daddr = daddr,
        .sport = sport,
        .dport = dport,
        .protocol = protocol,
        .cgroup_id = info->cgroup_id,
    };

    __u64 *existing = bpf_map_lookup_elem(&latency_stats, &key);
    __u64 avg_latency;
    if (existing) {
        avg_latency = (*existing * 7 + latency * 3) / 10;
    } else {
        avg_latency = latency;
    }
    bpf_map_update_elem(&latency_stats, &key, &avg_latency, BPF_ANY);

    struct latency_event event = {
        .key = key,
        .latency_ns = latency,
        .timestamp = now,
        .pkt_size = pkt_size,
        .direction = direction,
        .pad = 0,
    };

    send_event(ctx, &event);

    bpf_map_delete_elem(&pkt_timestamps, &skb_addr);
    return 0;
}

SEC("tracepoint/net/netif_rx")
int tracepoint_netif_rx(struct trace_event_raw_netif_rx *ctx) {
    struct kernel_config *cfg = get_kernel_config();
    if (!cfg || !cfg->has_tracepoint) {
        return 0;
    }
    struct sk_buff *skb = (struct sk_buff *)ctx->skbaddr;
    record_rx_timestamp(skb, ctx->len);
    return 0;
}

SEC("tracepoint/net/net_dev_queue")
int tracepoint_net_dev_queue(struct trace_event_raw_net_dev_queue *ctx) {
    struct kernel_config *cfg = get_kernel_config();
    if (!cfg || !cfg->has_tracepoint) {
        return 0;
    }
    struct sk_buff *skb = (struct sk_buff *)ctx->skbaddr;
    return process_tx_packet(ctx, skb, 1);
}

SEC("kprobe/__netif_receive_skb_core")
int BPF_KPROBE(kprobe_netif_receive_skb_core, struct sk_buff *skb) {
    __u32 len = BPF_CORE_READ(skb, len);
    record_rx_timestamp(skb, len);
    return 0;
}

SEC("kprobe/dev_queue_xmit")
int BPF_KPROBE(kprobe_dev_queue_xmit, struct sk_buff *skb) {
    return process_tx_packet(ctx, skb, 0);
}

SEC("kprobe/netif_rx")
int BPF_KPROBE(kprobe_netif_rx, struct sk_buff *skb) {
    __u32 len = BPF_CORE_READ(skb, len);
    record_rx_timestamp(skb, len);
    return 0;
}

SEC("kprobe/__dev_queue_xmit")
int BPF_KPROBE(kprobe___dev_queue_xmit, struct sk_buff *skb) {
    return process_tx_packet(ctx, skb, 0);
}

char _license[] SEC("license") = "GPL";
__u32 _version SEC("version") = LINUX_VERSION_CODE;
