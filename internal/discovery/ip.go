package discovery

import (
	"net"
	"strings"
)

// SelectAdvertisedIP chọn IP phù hợp nhất để trả về cho thiết bị quét.
func SelectAdvertisedIP(remoteIP net.IP) string {
	if ip := outboundIPv4For(remoteIP); ip != nil {
		return ip.String()
	}
	if ip := firstUsableIPv4(); ip != nil {
		return ip.String()
	}
	return "127.0.0.1"
}

func selectAdvertisedIP(remoteIP net.IP) string {
	return SelectAdvertisedIP(remoteIP)
}

func outboundIPv4For(remoteIP net.IP) net.IP {
	if remoteIP == nil || remoteIP.IsUnspecified() {
		return nil
	}
	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: remoteIP, Port: 9})
	if err != nil {
		return nil
	}
	defer conn.Close()

	localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || localAddr.IP == nil {
		return nil
	}
	ip := localAddr.IP.To4()
	if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return nil
	}
	return ip
}

func firstUsableIPv4() net.IP {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var fallback net.IP
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip := extractIPv4(addr)
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if ip.IsPrivate() {
				return ip
			}
			if fallback == nil {
				fallback = ip
			}
		}
	}
	return fallback
}

func extractIPv4(addr net.Addr) net.IP {
	switch value := addr.(type) {
	case *net.IPNet:
		return value.IP.To4()
	case *net.IPAddr:
		return value.IP.To4()
	default:
		return nil
	}
}

var virtualIfacePrefixes = []string{
	"utun", "tun", "tap", "docker", "veth", "br-", "bridge", "virbr", "lo", "loopback",
	"awdl", "llw", "anpi",
	"tailscale", "wg", "zt", "zerotier",
	"vmnet", "vmware", "vboxnet", "virtualbox", "vethernet", "hyper-v", "wsl",
	"cni", "flannel", "calico",
}

func isVirtualInterfaceName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, prefix := range virtualIfacePrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// selectMDNSIfaces lọc bỏ card mạng ảo/loopback để tránh mDNS quảng bá IP VPN hoặc Docker.
func selectMDNSIfaces() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagMulticast == 0 {
			continue
		}
		if isVirtualInterfaceName(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		hasIPv4 := false
		for _, addr := range addrs {
			ip := extractIPv4(addr)
			if ip != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
				hasIPv4 = true
				break
			}
		}
		if hasIPv4 {
			out = append(out, iface.Name)
		}
	}
	return out
}
