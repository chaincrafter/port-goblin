# port-goblin

`port-goblin` is a small Go-based TCP service scanner for homelab, lab and local network diagnostics.

It scans a defined host or a small IPv4 range for selected TCP ports and prints a clean result table showing reachable services, response times and optional service labels.

The project is intentionally small and safe. It is designed for authorized environments only, such as your own homelab, local development machines or CTF/lab networks.

## Features

- Single-host TCP scans
- Simple IPv4 last-octet range scans
- Configurable ports
- Configurable timeout
- Concurrent scanning with bounded workers
- Clean table output
- Optional JSON output
- Common service labels
- Active host discovery for the local subnet, ranges, and IPv4 CIDR targets
- Small and testable Go codebase

## Examples

```bash
port-goblin scan 192.168.30.1 22,80,443,8123
```

```bash
port-goblin scan --timeout 500ms 192.168.30.1-254 22,80,443,445,8123,11434
```

```bash
port-goblin scan --json 192.168.30.50 11434
```

```bash
port-goblin scan 192.168.30.50
```

```bash
port-goblin active
```

```bash
port-goblin active 192.168.30.0/24
```

```bash
port-goblin active --ports 22,80,443 192.168.30.1-254
```

## Usage

Running the executable without arguments prints a short help screen:

```bash
port-goblin
```

```bash
go run ./cmd/port-goblin scan 127.0.0.1 22,80,443
```

Syntax:

```bash
port-goblin scan [--timeout 1s] [--workers 100] [--json] <ip-or-range> [ports]
```

Arguments:

- `<ip-or-range>`: scan one IP address or a simple IPv4 last-octet range such as `192.168.30.1-254`
- `[ports]`: optional comma-separated TCP ports such as `22,80,443`

If no port list is provided, `port-goblin` scans these default ports:

```text
22,53,80,443,445,5432,6379,8123,11434
```

The default ports and other global defaults are configured in:

```text
internal/config/config.go
```

Current global defaults:

- App name: `port-goblin`
- Default ports: `22,53,80,443,445,5432,6379,8123,11434`
- Default timeout: `1s`
- Default workers: `100`
- Default max hosts for discovery: `1024`

Options:

- `--timeout`: timeout per port, default `1s`
- `--workers`: maximum concurrent checks, default `100`
- `--json`: print JSON output

CIDR ranges are intentionally not supported by the `scan` command in the MVP. Use `active` for CIDR-based host discovery.

## Active Host Discovery

The `active` command finds hosts that have at least one reachable TCP service on the configured discovery ports.

```bash
port-goblin active
```

When no target is provided, `port-goblin` uses the current local IPv4 subnet of the machine.

Targets can also be provided explicitly:

```bash
port-goblin active 192.168.30.1
port-goblin active 192.168.30.1-254
port-goblin active 192.168.30.0/24
```

Options:

- `--ports`: TCP ports used to identify active hosts, default `22,53,80,443,445,5432,6379,8123,11434`
- `--timeout`: timeout per TCP port, default `1s`
- `--workers`: maximum concurrent checks, default `100`
- `--max-hosts`: safety limit for expanded ranges/CIDR, default `1024`
- `--json`: print JSON output

Example:

```bash
port-goblin active --ports 22,80,443 --timeout 500ms 192.168.30.0/24
```

`active` is TCP-based. It does not use ICMP ping, packet crafting, stealth scanning, ARP probing, exploitation, or banner grabbing.

## Example Table Output

```text
HOST             PORT    STATUS    SERVICE          LATENCY
192.168.30.1     80      open      http             3ms
192.168.30.10    8123    open      home-assistant   8ms
192.168.30.20    445     open      smb              4ms
192.168.30.50    11434   open      ollama           5ms
```

## Safety And Scope

This tool is intended only for systems and networks you own or are explicitly authorized to test. It does not perform exploitation, credential attacks, stealth scanning or vulnerability exploitation.

`port-goblin` only attempts basic TCP connection checks with `net.DialTimeout`. It does not perform banner grabbing, vulnerability checks, credential attacks, evasion or intrusive probing.

## Development

Run tests:

```bash
go test ./...
```

Build:

```bash
go build ./cmd/port-goblin
```
