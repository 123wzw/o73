package collector

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

type containerRuntime string

const (
	runtimeDocker containerRuntime = "docker"
	runtimeContainerd containerRuntime = "containerd"
	runtimeCrio containerRuntime = "cri-o"
)

func DiscoverContainers() ([]*ContainerInfo, error) {
	var containers []*ContainerInfo

	dockerContainers, err := discoverDockerContainers()
	if err == nil {
		containers = append(containers, dockerContainers...)
	}

	cgroupContainers, err := discoverFromCgroup()
	if err == nil {
		containers = mergeContainers(containers, cgroupContainers)
	}

	return containers, nil
}

func discoverDockerContainers() ([]*ContainerInfo, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}
	defer cli.Close()

	containerList, err := cli.ContainerList(context.Background(), types.ContainerListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	var containers []*ContainerInfo
	for _, c := range containerList {
		info := &ContainerInfo{
			ID:        c.ID[:12],
			Name:      strings.TrimPrefix(c.Names[0], "/"),
			PodName:   c.Labels["io.kubernetes.pod.name"],
			Namespace: c.Labels["io.kubernetes.pod.namespace"],
			IPs:       extractIPs(c.NetworkSettings),
		}

		cgroupID, err := getCgroupID(c.ID)
		if err == nil {
			info.CgroupID = cgroupID
		}

		containers = append(containers, info)
	}

	return containers, nil
}

func extractIPs(network *types.SummaryNetworkSettings) []string {
	var ips []string
	if network == nil {
		return ips
	}

	for _, net := range network.Networks {
		if net.IPAddress != "" {
			ips = append(ips, net.IPAddress)
		}
	}

	return ips
}

func getCgroupID(containerID string) (uint32, error) {
	cgroupPath := fmt.Sprintf("/sys/fs/cgroup/docker/%s", containerID)
	if _, err := os.Stat(cgroupPath); os.IsNotExist(err) {
		cgroupPath = fmt.Sprintf("/sys/fs/cgroup/system.slice/docker-%s.scope", containerID)
	}

	info, err := os.Stat(cgroupPath)
	if err != nil {
		return 0, err
	}

	sys := info.Sys()
	if sys == nil {
		return 0, fmt.Errorf("cannot get sys info")
	}

	stat, ok := sys.(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("cannot cast to stat_t")
	}

	return uint32(stat.Ino), nil
}

func discoverFromCgroup() ([]*ContainerInfo, error) {
	var containers []*ContainerInfo

	cgroupRoots := []string{
		"/sys/fs/cgroup/docker",
		"/sys/fs/cgroup/systemd/system.slice",
		"/sys/fs/cgroup/kubepods",
	}

	for _, root := range cgroupRoots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			containerID := entry.Name()
			if len(containerID) < 12 {
				continue
			}

			info := parseContainerInfo(containerID, filepath.Join(root, containerID))
			if info != nil {
				containers = append(containers, info)
			}
		}
	}

	return containers, nil
}

func parseContainerInfo(containerID, path string) *ContainerInfo {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}

	var cgroupID uint32
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		cgroupID = uint32(stat.Ino)
	}

	ips := discoverContainerIPs(containerID)

	name := containerID
	if len(containerID) > 12 {
		name = containerID[:12]
	}

	container := &ContainerInfo{
		ID:       name,
		Name:     name,
		CgroupID: cgroupID,
		IPs:      ips,
	}

	labels := loadContainerLabels(path)
	if podName, ok := labels["io.kubernetes.pod.name"]; ok {
		container.PodName = podName
		container.Name = podName
	}
	if namespace, ok := labels["io.kubernetes.pod.namespace"]; ok {
		container.Namespace = namespace
	}

	return container
}

func discoverContainerIPs(containerID string) []string {
	var ips []string

	netnsPath := fmt.Sprintf("/var/run/docker/netns/%s", containerID)
	if _, err := os.Stat(netnsPath); err == nil {
		addrs, err := net.InterfaceAddrs()
		if err == nil {
			for _, addr := range addrs {
				if ipNet, ok := addr.(*net.IPNet); ok && !ipNet.IP.IsLoopback() {
					if ipNet.IP.To4() != nil {
						ips = append(ips, ipNet.IP.String())
					}
				}
			}
		}
	}

	return ips
}

func loadContainerLabels(path string) map[string]string {
	labels := make(map[string]string)

	configPath := filepath.Join(path, "config.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return labels
	}

	var config struct {
		Labels map[string]string `json:"labels"`
	}
	if err := json.Unmarshal(data, &config); err == nil {
		for k, v := range config.Labels {
			labels[k] = v
		}
	}

	return labels
}

func mergeContainers(a, b []*ContainerInfo) []*ContainerInfo {
	seen := make(map[string]bool)
	var result []*ContainerInfo

	for _, c := range a {
		key := fmt.Sprintf("%s-%d", c.ID, c.CgroupID)
		if !seen[key] {
			seen[key] = true
			result = append(result, c)
		}
	}

	for _, c := range b {
		key := fmt.Sprintf("%s-%d", c.ID, c.CgroupID)
		if !seen[key] {
			seen[key] = true
			result = append(result, c)
		}
	}

	return result
}

func readCgroupID(procPath string) (uint32, error) {
	file, err := os.Open(procPath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "cgroup") {
			fields := strings.Fields(line)
			if len(fields) >= 8 {
				if id, err := strconv.ParseUint(fields[7], 10, 32); err == nil {
					return uint32(id), nil
				}
			}
		}
	}

	return 0, fmt.Errorf("cgroup id not found")
}
