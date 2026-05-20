package output

import (
	"encoding/json"
	"io"
	"time"

	"port-goblin/internal/scanner"
)

type jsonResult struct {
	Host      string  `json:"host"`
	Port      int     `json:"port"`
	Status    string  `json:"status"`
	Service   string  `json:"service,omitempty"`
	Latency   string  `json:"latency"`
	LatencyMS float64 `json:"latency_ms"`
	Error     string  `json:"error,omitempty"`
}

func WriteJSON(w io.Writer, results []scanner.ScanResult) error {
	out := make([]jsonResult, 0, len(results))
	for _, result := range results {
		out = append(out, jsonResult{
			Host:      result.Host,
			Port:      result.Port,
			Status:    result.Status,
			Service:   result.Service,
			Latency:   roundJSONLatency(result.Latency),
			LatencyMS: float64(result.Latency.Microseconds()) / 1000,
			Error:     result.Error,
		})
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(out)
}

func roundJSONLatency(latency time.Duration) string {
	if latency < time.Millisecond {
		return latency.Round(time.Microsecond).String()
	}
	return latency.Round(time.Millisecond).String()
}
