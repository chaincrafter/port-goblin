package config

import "time"

const (
	AppName       = "port-goblin"
	ScanCommand   = "scan"
	ActiveCommand = "active"
)

var Default = Settings{
	Ports:    []int{22, 53, 80, 443, 445, 5432, 6379, 8123, 11434},
	Timeout:  time.Second,
	Workers:  100,
	MaxHosts: 1024,
}

type Settings struct {
	Ports    []int
	Timeout  time.Duration
	Workers  int
	MaxHosts int
}

func DefaultPorts() []int {
	ports := make([]int, len(Default.Ports))
	copy(ports, Default.Ports)
	return ports
}
