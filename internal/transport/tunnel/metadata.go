package tunnel

import (
	"encoding/json"
	"net"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
)

type OSMetadata struct {
	Name            string `json:"name"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	KernelVersion   string `json:"kernel_version"`
	KernelArch      string `json:"kernel_arch"`
	Virtualization  string `json:"virtualization,omitempty"`
}

type CPUMetadata struct {
	ModelName string  `json:"model_name"`
	Cores     int     `json:"cores"`
	Threads   int     `json:"threads"`
	Mhz       float64 `json:"mhz"`
}

type HostMetadataInfo struct {
	Hostname  string `json:"hostname"`
	MachineID string `json:"machine_id,omitempty"`
	ServerID  string `json:"server_id,omitempty"`
	NumCPU    int    `json:"num_cpu"`
}

type NetworkMetadata struct {
	LocalIPs   []string `json:"local_ips"`
	MACAddress string   `json:"mac_address,omitempty"`
}

type NodeMetadataPayload struct {
	OS      OSMetadata       `json:"os"`
	CPU     CPUMetadata      `json:"cpu"`
	Host    HostMetadataInfo `json:"host"`
	Network NetworkMetadata  `json:"network"`
	Version string           `json:"version"`
}

func collectLocalNetwork() NetworkMetadata {
	var ips []string
	mac := ""

	interfaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range interfaces {
			// Skip loopback and down interfaces
			if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
				continue
			}
			name := strings.ToLower(iface.Name)
			// Skip docker and virtual container veth/bridge interfaces
			if strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "br-") {
				continue
			}

			if mac == "" && len(iface.HardwareAddr) > 0 {
				mac = iface.HardwareAddr.String()
			}

			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				var ip net.IP
				switch v := addr.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				if ip == nil || ip.IsLoopback() {
					continue
				}
				if ip4 := ip.To4(); ip4 != nil {
					ips = append(ips, ip4.String())
				}
			}
		}
	}

	if ips == nil {
		ips = make([]string, 0)
	}

	return NetworkMetadata{
		LocalIPs:   ips,
		MACAddress: mac,
	}
}

// BuildHostMetadata gathers complete operating system, processor, host identity and network specs.
func BuildHostMetadata(cfg Config, version string) []byte {
	if version == "" {
		version = "v1.0.0"
	}

	osMeta := OSMetadata{
		Name:       runtime.GOOS,
		KernelArch: runtime.GOARCH,
	}

	hostInfo, err := host.Info()
	hostname := ""
	if err == nil && hostInfo != nil {
		osMeta.Name = hostInfo.OS
		osMeta.Platform = hostInfo.Platform
		osMeta.PlatformVersion = hostInfo.PlatformVersion
		osMeta.KernelVersion = hostInfo.KernelVersion
		if hostInfo.KernelArch != "" {
			osMeta.KernelArch = hostInfo.KernelArch
		}
		osMeta.Virtualization = hostInfo.VirtualizationSystem
		hostname = hostInfo.Hostname
	}

	cpuMeta := CPUMetadata{
		Threads: runtime.NumCPU(),
		Cores:   runtime.NumCPU(),
	}

	cpuInfos, err := cpu.Info()
	if err == nil && len(cpuInfos) > 0 {
		cpuMeta.ModelName = cpuInfos[0].ModelName
		cpuMeta.Mhz = cpuInfos[0].Mhz
		if cpuInfos[0].Cores > 0 {
			cpuMeta.Cores = int(cpuInfos[0].Cores)
		}
	}

	netMeta := collectLocalNetwork()

	payload := NodeMetadataPayload{
		OS:  osMeta,
		CPU: cpuMeta,
		Host: HostMetadataInfo{
			Hostname:  hostname,
			MachineID: cfg.MachineID,
			ServerID:  cfg.ServerID,
			NumCPU:    runtime.NumCPU(),
		},
		Network: netMeta,
		Version: version,
	}

	frame := map[string]any{
		"type": "metadata",
		"data": payload,
	}

	data, _ := json.Marshal(frame)
	return data
}
