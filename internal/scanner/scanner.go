package scanner

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	"port-goblin/internal/ports"
)

const (
	StatusOpen   = "open"
	StatusClosed = "closed"
)

type ScanTarget struct {
	Host string
	Port int
}

type ScanResult struct {
	Host    string        `json:"host"`
	Port    int           `json:"port"`
	Status  string        `json:"status"`
	Service string        `json:"service,omitempty"`
	Latency time.Duration `json:"latency"`
	Error   string        `json:"error,omitempty"`
}

func ScanTCP(target ScanTarget, timeout time.Duration) ScanResult {
	start := time.Now()
	address := net.JoinHostPort(target.Host, strconv.Itoa(target.Port))
	conn, err := net.DialTimeout("tcp", address, timeout)
	latency := time.Since(start)

	result := ScanResult{
		Host:    target.Host,
		Port:    target.Port,
		Status:  StatusClosed,
		Service: ports.Label(target.Port),
		Latency: latency,
	}

	if err != nil {
		result.Error = err.Error()
		return result
	}

	result.Status = StatusOpen
	_ = conn.Close()
	return result
}

func ScanTargets(targets []ScanTarget, timeout time.Duration, workers int) []ScanResult {
	if workers < 1 {
		workers = 1
	}
	if workers > len(targets) && len(targets) > 0 {
		workers = len(targets)
	}

	jobs := make(chan ScanTarget)
	results := make(chan ScanResult, len(targets))

	for i := 0; i < workers; i++ {
		go func() {
			for target := range jobs {
				results <- ScanTCP(target, timeout)
			}
		}()
	}

	for _, target := range targets {
		jobs <- target
	}
	close(jobs)

	out := make([]ScanResult, 0, len(targets))
	for range targets {
		out = append(out, <-results)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Host == out[j].Host {
			return out[i].Port < out[j].Port
		}
		return compareIPv4OrString(out[i].Host, out[j].Host)
	})

	return out
}

func ParsePorts(input string) ([]int, error) {
	if strings.TrimSpace(input) == "" {
		return nil, fmt.Errorf("ports are required")
	}

	seen := make(map[int]struct{})
	for _, part := range strings.Split(input, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("invalid empty port in %q", input)
		}

		port, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q", part)
		}
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("port %d out of range: must be between 1 and 65535", port)
		}
		seen[port] = struct{}{}
	}

	ports := make([]int, 0, len(seen))
	for port := range seen {
		ports = append(ports, port)
	}
	sort.Ints(ports)
	return ports, nil
}

func ParseIPv4Range(input string) ([]string, error) {
	input = strings.TrimSpace(input)
	dash := strings.LastIndex(input, "-")
	if dash == -1 {
		return nil, fmt.Errorf("range must use last-octet form like 192.168.30.1-254")
	}

	startIP := input[:dash]
	endPart := input[dash+1:]
	if strings.TrimSpace(startIP) != startIP || strings.TrimSpace(endPart) != endPart || endPart == "" {
		return nil, fmt.Errorf("invalid range %q", input)
	}

	parsedStart := net.ParseIP(startIP).To4()
	if parsedStart == nil {
		return nil, fmt.Errorf("invalid IPv4 address %q", startIP)
	}

	end, err := strconv.Atoi(endPart)
	if err != nil {
		return nil, fmt.Errorf("invalid range end %q", endPart)
	}

	start := int(parsedStart[3])
	if start < 1 || start > 254 {
		return nil, fmt.Errorf("range start must be between 1 and 254")
	}
	if end < 1 || end > 254 {
		return nil, fmt.Errorf("range end must be between 1 and 254")
	}
	if start > end {
		return nil, fmt.Errorf("range start %d must be less than or equal to end %d", start, end)
	}

	hosts := make([]string, 0, end-start+1)
	for i := start; i <= end; i++ {
		hosts = append(hosts, fmt.Sprintf("%d.%d.%d.%d", parsedStart[0], parsedStart[1], parsedStart[2], i))
	}
	return hosts, nil
}

func BuildTargets(hosts []string, ports []int) []ScanTarget {
	targets := make([]ScanTarget, 0, len(hosts)*len(ports))
	for _, host := range hosts {
		for _, port := range ports {
			targets = append(targets, ScanTarget{Host: host, Port: port})
		}
	}
	return targets
}

func compareIPv4OrString(a, b string) bool {
	ipA := net.ParseIP(a).To4()
	ipB := net.ParseIP(b).To4()
	if ipA == nil || ipB == nil {
		return a < b
	}
	for i := 0; i < net.IPv4len; i++ {
		if ipA[i] != ipB[i] {
			return ipA[i] < ipB[i]
		}
	}
	return false
}
