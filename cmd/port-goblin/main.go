package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"port-goblin/internal/config"
	"port-goblin/internal/discovery"
	"port-goblin/internal/output"
	"port-goblin/internal/scanner"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printRootHelp(os.Stdout)
		return nil
	}

	switch args[0] {
	case "help", "-h", "--help":
		printRootHelp(os.Stdout)
		return nil
	case config.ScanCommand:
		return runScan(args[1:])
	case config.ActiveCommand:
		return runActive(args[1:])
	default:
		return fmt.Errorf("unknown command %q; run %q for usage", args[0], config.AppName+" help")
	}
}

func runScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	timeoutInput := fs.Duration("timeout", config.Default.Timeout, "timeout per TCP port")
	workers := fs.Int("workers", config.Default.Workers, "maximum concurrent TCP checks")
	jsonOutput := fs.Bool("json", false, "print JSON output")

	fs.Usage = func() {
		printScanHelp(fs.Output())
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() < 1 {
		printScanHelp(os.Stderr)
		return fmt.Errorf("target IP or range is required")
	}
	if fs.NArg() > 2 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(2))
	}

	targetInput := strings.TrimSpace(fs.Arg(0))
	if targetInput == "" {
		return fmt.Errorf("target IP or range is required")
	}
	if *workers < 1 {
		return fmt.Errorf("--workers must be at least 1")
	}
	if *timeoutInput <= 0 {
		return fmt.Errorf("--timeout must be greater than 0")
	}

	ports := config.DefaultPorts()
	if fs.NArg() == 2 {
		var err error
		ports, err = scanner.ParsePorts(fs.Arg(1))
		if err != nil {
			return err
		}
	}

	hosts := []string{targetInput}
	if strings.Contains(targetInput, "-") {
		var err error
		hosts, err = scanner.ParseIPv4Range(targetInput)
		if err != nil {
			return err
		}
	}

	targets := scanner.BuildTargets(hosts, ports)
	results := scanner.ScanTargets(targets, *timeoutInput, *workers)

	if *jsonOutput {
		return output.WriteJSON(os.Stdout, results)
	}
	return output.WriteTable(os.Stdout, results)
}

func runActive(args []string) error {
	fs := flag.NewFlagSet("active", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	portsInput := fs.String("ports", defaultPortsText(), "comma-separated TCP ports used to identify active hosts")
	timeoutInput := fs.Duration("timeout", config.Default.Timeout, "timeout per TCP port")
	workers := fs.Int("workers", config.Default.Workers, "maximum concurrent TCP checks")
	maxHosts := fs.Int("max-hosts", config.Default.MaxHosts, "maximum hosts allowed after expanding a range or CIDR")
	jsonOutput := fs.Bool("json", false, "print JSON output")

	fs.Usage = func() {
		printActiveHelp(fs.Output())
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(1))
	}
	if *workers < 1 {
		return fmt.Errorf("--workers must be at least 1")
	}
	if *maxHosts < 1 {
		return fmt.Errorf("--max-hosts must be at least 1")
	}
	if *timeoutInput <= 0 {
		return fmt.Errorf("--timeout must be greater than 0")
	}

	ports, err := scanner.ParsePorts(*portsInput)
	if err != nil {
		return err
	}

	var hosts []string
	if fs.NArg() == 0 {
		var subnet string
		hosts, subnet, err = discovery.CurrentSubnetHosts(*maxHosts)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Using local subnet %s (%d hosts)\n", subnet, len(hosts))
	} else {
		hosts, err = discovery.ParseHostSet(fs.Arg(0), *maxHosts)
		if err != nil {
			return err
		}
	}

	results := discovery.DiscoverActive(hosts, ports, *timeoutInput, *workers)
	if *jsonOutput {
		return output.WriteActiveJSON(os.Stdout, results)
	}
	return output.WriteActiveTable(os.Stdout, results)
}

func printRootHelp(w io.Writer) {
	fmt.Fprintf(w, `%s is a small TCP service scanner for homelab and lab diagnostics.

Usage:
  %s scan [options] <ip-or-range> [ports]
  %s active [options] [ip-or-range-or-cidr]

Examples:
  %s scan 192.168.30.50
  %s scan 192.168.30.50 22,80,443,8123
  %s scan --timeout 500ms 192.168.30.1-254 22,80,443
  %s scan --json 127.0.0.1 22
  %s active
  %s active 192.168.30.0/24

Commands:
  scan      Check selected TCP ports on selected hosts
  active    Find hosts with reachable TCP services
  help      Show this help

Run "%s scan --help" for scan options.
Run "%s active --help" for active host discovery options.
`, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName, config.AppName)
}

func printScanHelp(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  %s scan [options] <ip-or-range> [ports]

Arguments:
  <ip-or-range>  Single IPv4 address or last-octet range, for example 192.168.30.1-254
  [ports]        Optional comma-separated TCP ports. Defaults to %s

Options:
  --timeout      Timeout per TCP port. Default: %s
  --workers      Maximum concurrent TCP checks. Default: %d
  --json         Print JSON output

Examples:
  %s scan 192.168.30.50
  %s scan 192.168.30.50 22,80,443,8123
  %s scan --json 192.168.30.50 11434
`, config.AppName, defaultPortsText(), config.Default.Timeout, config.Default.Workers, config.AppName, config.AppName, config.AppName)
}

func printActiveHelp(w io.Writer) {
	fmt.Fprintf(w, `Usage:
  %s active [options] [ip-or-range-or-cidr]

Arguments:
  [ip-or-range-or-cidr]  Optional target. Supports a single IPv4 address, 192.168.30.1-254, or 192.168.30.0/24.
                        If omitted, %s uses the current local IPv4 subnet.

Options:
  --ports       Comma-separated TCP ports used for discovery. Default: %s
  --timeout     Timeout per TCP port. Default: %s
  --workers     Maximum concurrent TCP checks. Default: %d
  --max-hosts   Safety limit for expanded ranges/CIDR. Default: %d
  --json        Print JSON output

Examples:
  %s active
  %s active 192.168.30.1-254
  %s active --ports 22,80,443 192.168.30.0/24
  %s active --json --timeout 500ms 10.0.10.0/24
`, config.AppName, config.AppName, defaultPortsText(), config.Default.Timeout, config.Default.Workers, config.Default.MaxHosts, config.AppName, config.AppName, config.AppName, config.AppName)
}

func defaultPortsText() string {
	ports := config.DefaultPorts()
	parts := make([]string, 0, len(ports))
	for _, port := range ports {
		parts = append(parts, fmt.Sprint(port))
	}
	return strings.Join(parts, ",")
}
