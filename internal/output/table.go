package output

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"port-goblin/internal/scanner"
)

func WriteTable(w io.Writer, results []scanner.ScanResult) error {
	tw := tabwriter.NewWriter(w, 0, 0, 4, ' ', 0)
	if _, err := fmt.Fprintln(tw, "HOST\tPORT\tSTATUS\tSERVICE\tLATENCY"); err != nil {
		return err
	}

	for _, result := range results {
		if result.Status != scanner.StatusOpen {
			continue
		}
		if _, err := fmt.Fprintf(
			tw,
			"%s\t%d\t%s\t%s\t%s\n",
			result.Host,
			result.Port,
			result.Status,
			result.Service,
			roundLatency(result.Latency),
		); err != nil {
			return err
		}
	}

	return tw.Flush()
}

func roundLatency(latency time.Duration) string {
	if latency < time.Millisecond {
		return latency.Round(time.Microsecond).String()
	}
	return latency.Round(time.Millisecond).String()
}
