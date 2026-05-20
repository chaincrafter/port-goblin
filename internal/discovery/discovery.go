package discovery

import (
	"fmt"
	"net"
	"sort"
	"strings"
	"time"

	"port-goblin/internal/scanner"
)

type ActiveResult struct {
	Host      string        `json:"host"`
	Status    string        `json:"status"`
	OpenPorts []int         `json:"open_ports"`
	Latency   time.Duration `json:"latency"`
}

func DiscoverActive(hosts []string, ports []int, timeout time.Duration, workers int) []ActiveResult {
	results := scanner.ScanTargets(scanner.BuildTargets(hosts, ports), timeout, workers)
	byHost := make(map[string]ActiveResult)

	for _, result := range results {
		if result.Status != scanner.StatusOpen {
			continue
		}

		active := byHost[result.Host]
		if active.Host == "" {
			active = ActiveResult{
				Host:    result.Host,
				Status:  "active",
				Latency: result.Latency,
			}
		}
		if result.Latency < active.Latency {
			active.Latency = result.Latency
		}
		active.OpenPorts = append(active.OpenPorts, result.Port)
		byHost[result.Host] = active
	}

	out := make([]ActiveResult, 0, len(byHost))
	for _, result := range byHost {
		sort.Ints(result.OpenPorts)
		out = append(out, result)
	}
	sort.Slice(out, func(i, j int) bool {
		return lessIPv4OrString(out[i].Host, out[j].Host)
	})
	return out
}

func ParseHostSet(input string, maxHosts int) ([]string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, fmt.Errorf("target is required")
	}
	if maxHosts < 1 {
		return nil, fmt.Errorf("max hosts must be at least 1")
	}

	if strings.Contains(input, "/") {
		return ParseCIDR(input, maxHosts)
	}
	if strings.Contains(input, "-") {
		hosts, err := scanner.ParseIPv4Range(input)
		if err != nil {
			return nil, err
		}
		if len(hosts) > maxHosts {
			return nil, fmt.Errorf("target expands to %d hosts; max allowed is %d", len(hosts), maxHosts)
		}
		return hosts, nil
	}

	ip := net.ParseIP(input).To4()
	if ip == nil {
		return nil, fmt.Errorf("invalid IPv4 address %q", input)
	}
	return []string{ip.String()}, nil
}

func ParseCIDR(input string, maxHosts int) ([]string, error) {
	ip, network, err := net.ParseCIDR(strings.TrimSpace(input))
	if err != nil {
		return nil, fmt.Errorf("invalid IPv4 CIDR %q", input)
	}
	ip = ip.To4()
	if ip == nil || network.IP.To4() == nil {
		return nil, fmt.Errorf("invalid IPv4 CIDR %q", input)
	}
	network.IP = network.IP.To4()
	return enumerateCIDR(network, maxHosts)
}

func CurrentSubnetHosts(maxHosts int) ([]string, string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, "", err
	}

	var fallback *net.IPNet
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil {
				continue
			}

			candidate := &net.IPNet{IP: ip.Mask(ipNet.Mask), Mask: ipNet.Mask}
			if ip.IsPrivate() {
				hosts, err := enumerateCIDR(candidate, maxHosts)
				return hosts, candidate.String(), err
			}
			if fallback == nil {
				fallback = candidate
			}
		}
	}

	if fallback == nil {
		return nil, "", fmt.Errorf("no active IPv4 subnet found")
	}

	hosts, err := enumerateCIDR(fallback, maxHosts)
	return hosts, fallback.String(), err
}

func enumerateCIDR(network *net.IPNet, maxHosts int) ([]string, error) {
	ones, bits := network.Mask.Size()
	if bits != 32 {
		return nil, fmt.Errorf("only IPv4 CIDR ranges are supported")
	}

	total := uint64(1) << uint(bits-ones)
	usable := total
	if total > 2 {
		usable -= 2
	}
	if usable > uint64(maxHosts) {
		return nil, fmt.Errorf("target expands to %d hosts; max allowed is %d", usable, maxHosts)
	}

	first := ipv4ToUint32(network.IP.To4())
	start := first
	end := first + uint32(total) - 1
	if total > 2 {
		start++
		end--
	}

	count := int(uint64(end-start) + 1)
	hosts := make([]string, 0, count)
	for current := start; current <= end; current++ {
		hosts = append(hosts, uint32ToIPv4(current).String())
		if current == end {
			break
		}
	}
	return hosts, nil
}

func ipv4ToUint32(ip net.IP) uint32 {
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func uint32ToIPv4(value uint32) net.IP {
	return net.IPv4(byte(value>>24), byte(value>>16), byte(value>>8), byte(value))
}

func lessIPv4OrString(a, b string) bool {
	ipA := net.ParseIP(a).To4()
	ipB := net.ParseIP(b).To4()
	if ipA == nil || ipB == nil {
		return a < b
	}
	return ipv4ToUint32(ipA) < ipv4ToUint32(ipB)
}
