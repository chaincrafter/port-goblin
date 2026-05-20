package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"port-goblin/internal/discovery"
)

type activeJSONResult struct {
	Host      string  `json:"host"`
	Status    string  `json:"status"`
	OpenPorts []int   `json:"open_ports"`
	Latency   string  `json:"latency"`
	LatencyMS float64 `json:"latency_ms"`
}

func WriteActiveTable(w io.Writer, results []discovery.ActiveResult) error {
	tw := tabwriter.NewWriter(w, 0, 0, 4, ' ', 0)
	if _, err := fmt.Fprintln(tw, "HOST\tSTATUS\tOPEN_PORTS\tLATENCY"); err != nil {
		return err
	}

	for _, result := range results {
		if _, err := fmt.Fprintf(
			tw,
			"%s\t%s\t%s\t%s\n",
			result.Host,
			result.Status,
			formatPorts(result.OpenPorts),
			roundActiveLatency(result.Latency),
		); err != nil {
			return err
		}
	}

	return tw.Flush()
}

func WriteActiveJSON(w io.Writer, results []discovery.ActiveResult) error {
	out := make([]activeJSONResult, 0, len(results))
	for _, result := range results {
		out = append(out, activeJSONResult{
			Host:      result.Host,
			Status:    result.Status,
			OpenPorts: result.OpenPorts,
			Latency:   roundActiveLatency(result.Latency),
			LatencyMS: float64(result.Latency.Microseconds()) / 1000,
		})
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(out)
}

func formatPorts(ports []int) string {
	parts := make([]string, 0, len(ports))
	for _, port := range ports {
		parts = append(parts, strconv.Itoa(port))
	}
	return strings.Join(parts, ",")
}

func roundActiveLatency(latency time.Duration) string {
	if latency < time.Millisecond {
		return latency.Round(time.Microsecond).String()
	}
	return latency.Round(time.Millisecond).String()
}
