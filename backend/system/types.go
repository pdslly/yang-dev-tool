package system

// PortEntry represents a single listening or active network port binding.
type PortEntry struct {
	Port        uint16 `json:"port"`
	Protocol    string `json:"protocol"`
	PID         uint32 `json:"pid"`
	ProcessName string `json:"processName"`
	ProcessPath string `json:"processPath"`
	Address     string `json:"address"`
	RemoteAddr  string `json:"remoteAddr"`
	State       string `json:"state"`
}

// ProcessEntry represents a running OS process.
type ProcessEntry struct {
	PID       uint32 `json:"pid"`
	PPID      uint32 `json:"ppid"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	Threads   uint32 `json:"threads"`
	MemoryMB  float64 `json:"memoryMb"`
}

// SystemInfo aggregates host, CPU, memory, disk, and network interface details.
type SystemInfo struct {
	Hostname     string         `json:"hostname"`
	OS           string         `json:"os"`
	Platform     string         `json:"platform"`
	KernelArch   string         `json:"kernelArch"`
	UptimeSec    uint64         `json:"uptimeSec"`
	CPUModel     string         `json:"cpuModel"`
	CPUCores     int            `json:"cpuCores"`
	CPUThreads   int            `json:"cpuThreads"`
	CPUUsagePct  float64        `json:"cpuUsagePct"`
	MemTotalGB   float64        `json:"memTotalGb"`
	MemUsedGB    float64        `json:"memUsedGb"`
	MemUsagePct  float64        `json:"memUsagePct"`
	Disks        []DiskInfo     `json:"disks"`
	NetIfaces    []NetIfaceInfo `json:"netIfaces"`
}

// DiskInfo represents a mounted filesystem/drive.
type DiskInfo struct {
	Mountpoint  string  `json:"mountpoint"`
	Fstype      string  `json:"fstype"`
	TotalGB     float64 `json:"totalGb"`
	UsedGB      float64 `json:"usedGb"`
	UsagePct    float64 `json:"usagePct"`
}

// NetIfaceInfo represents a network interface and its addresses.
type NetIfaceInfo struct {
	Name      string   `json:"name"`
	MAC       string   `json:"mac"`
	Addresses []string `json:"addresses"`
}
