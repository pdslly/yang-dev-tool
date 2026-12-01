package system

import (
	"fmt"
	"math"
	"os"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	gnet "github.com/shirou/gopsutil/v4/net"
)

// SystemService provides Port Manager, Process Manager, and System Information APIs.
type SystemService struct{}

// NewSystemService creates a new SystemService.
func NewSystemService() *SystemService {
	return &SystemService{}
}

// ListPorts returns active TCP/UDP port bindings on the local machine.
func (s *SystemService) ListPorts() ([]PortEntry, error) {
	return listPortsPlatform()
}

// ListProcesses returns running OS processes.
func (s *SystemService) ListProcesses() ([]ProcessEntry, error) {
	return listProcessesPlatform()
}

// KillProcess terminates a single process by PID (blocks self-termination and system PIDs).
func (s *SystemService) KillProcess(pid uint32) error {
	if int(pid) == os.Getpid() {
		return fmt.Errorf("不能结束 DevBox 自身进程 (PID %d)", pid)
	}
	return killProcessPlatform(pid)
}

// KillProcesses terminates multiple processes and returns the first error encountered, if any.
func (s *SystemService) KillProcesses(pids []uint32) (int, error) {
	killed := 0
	var lastErr error
	seen := make(map[uint32]bool)
	for _, pid := range pids {
		if seen[pid] {
			continue
		}
		seen[pid] = true
		if err := s.KillProcess(pid); err != nil {
			lastErr = err
		} else {
			killed++
		}
	}
	return killed, lastErr
}

// ReleasePort terminates all processes currently bound to the specified port.
func (s *SystemService) ReleasePort(port uint16) (int, error) {
	ports, err := listPortsPlatform()
	if err != nil {
		return 0, err
	}
	var pids []uint32
	for _, p := range ports {
		if p.Port == port && p.PID > 4 {
			pids = append(pids, p.PID)
		}
	}
	if len(pids) == 0 {
		return 0, fmt.Errorf("未找到占用端口 %d 的可终止进程", port)
	}
	return s.KillProcesses(pids)
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// GetSystemInfo returns real-time host, CPU, memory, disk, and network interface metrics.
func (s *SystemService) GetSystemInfo() (*SystemInfo, error) {
	hInfo, err := host.Info()
	if err != nil {
		return nil, fmt.Errorf("获取主机信息失败: %w", err)
	}

	cpuInfos, _ := cpu.Info()
	cpuModel := "Unknown"
	if len(cpuInfos) > 0 {
		cpuModel = cpuInfos[0].ModelName
	}
	physCores, _ := cpu.Counts(false)
	logThreads, _ := cpu.Counts(true)
	cpuPcts, _ := cpu.Percent(150*time.Millisecond, false)
	cpuUsage := 0.0
	if len(cpuPcts) > 0 {
		cpuUsage = round2(cpuPcts[0])
	}

	vm, _ := mem.VirtualMemory()
	const gb = 1024 * 1024 * 1024
	var memTotal, memUsed, memPct float64
	if vm != nil {
		memTotal = round2(float64(vm.Total) / gb)
		memUsed = round2(float64(vm.Used) / gb)
		memPct = round2(vm.UsedPercent)
	}

	partitions, _ := disk.Partitions(false)
	var disks []DiskInfo
	for _, part := range partitions {
		usage, err := disk.Usage(part.Mountpoint)
		if err != nil || usage.Total == 0 {
			continue
		}
		disks = append(disks, DiskInfo{
			Mountpoint: part.Mountpoint,
			Fstype:     part.Fstype,
			TotalGB:    round2(float64(usage.Total) / gb),
			UsedGB:     round2(float64(usage.Used) / gb),
			UsagePct:   round2(usage.UsedPercent),
		})
	}

	ifaces, _ := gnet.Interfaces()
	var netList []NetIfaceInfo
	for _, iface := range ifaces {
		var addrs []string
		for _, a := range iface.Addrs {
			addrs = append(addrs, a.Addr)
		}
		if len(addrs) == 0 && iface.HardwareAddr == "" {
			continue
		}
		netList = append(netList, NetIfaceInfo{
			Name:      iface.Name,
			MAC:       iface.HardwareAddr,
			Addresses: addrs,
		})
	}

	return &SystemInfo{
		Hostname:    hInfo.Hostname,
		OS:          hInfo.OS,
		Platform:    fmt.Sprintf("%s %s", hInfo.Platform, hInfo.PlatformVersion),
		KernelArch:  hInfo.KernelArch,
		UptimeSec:   hInfo.Uptime,
		CPUModel:    cpuModel,
		CPUCores:    physCores,
		CPUThreads:  logThreads,
		CPUUsagePct: cpuUsage,
		MemTotalGB:  memTotal,
		MemUsedGB:   memUsed,
		MemUsagePct: memPct,
		Disks:       disks,
		NetIfaces:   netList,
	}, nil
}
