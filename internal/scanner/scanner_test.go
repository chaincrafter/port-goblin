package scanner

import (
	"net"
	"reflect"
	"testing"
	"time"
)

func TestParsePortsSortsAndDeduplicates(t *testing.T) {
	got, err := ParsePorts("443,22,80,22")
	if err != nil {
		t.Fatalf("ParsePorts returned error: %v", err)
	}

	want := []int{22, 80, 443}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParsePorts() = %v, want %v", got, want)
	}
}

func TestParsePortsRejectsInvalidPort(t *testing.T) {
	if _, err := ParsePorts("22,70000"); err == nil {
		t.Fatal("ParsePorts accepted an out-of-range port")
	}
}

func TestParseIPv4Range(t *testing.T) {
	got, err := ParseIPv4Range("192.168.30.1-3")
	if err != nil {
		t.Fatalf("ParseIPv4Range returned error: %v", err)
	}

	want := []string{"192.168.30.1", "192.168.30.2", "192.168.30.3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseIPv4Range() = %v, want %v", got, want)
	}
}

func TestParseIPv4RangeRejectsDescendingRange(t *testing.T) {
	if _, err := ParseIPv4Range("192.168.30.10-1"); err == nil {
		t.Fatal("ParseIPv4Range accepted a descending range")
	}
}

func TestParseIPv4RangeRejectsZeroStart(t *testing.T) {
	if _, err := ParseIPv4Range("192.168.30.0-3"); err == nil {
		t.Fatal("ParseIPv4Range accepted a zero start octet")
	}
}

func TestScanTCPReportsOpenPort(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen returned error: %v", err)
	}
	defer listener.Close()

	done := make(chan struct{})
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			_ = conn.Close()
		}
		close(done)
	}()

	port := listener.Addr().(*net.TCPAddr).Port
	result := ScanTCP(ScanTarget{Host: "127.0.0.1", Port: port}, time.Second)

	if result.Status != StatusOpen {
		t.Fatalf("ScanTCP status = %q, want %q; error: %s", result.Status, StatusOpen, result.Error)
	}

	<-done
}

func TestScanTargetsSortsResults(t *testing.T) {
	targets := []ScanTarget{
		{Host: "192.168.30.2", Port: 80},
		{Host: "192.168.30.1", Port: 443},
		{Host: "192.168.30.1", Port: 22},
	}

	results := ScanTargets(targets, time.Millisecond, 2)
	got := []ScanTarget{
		{Host: results[0].Host, Port: results[0].Port},
		{Host: results[1].Host, Port: results[1].Port},
		{Host: results[2].Host, Port: results[2].Port},
	}
	want := []ScanTarget{
		{Host: "192.168.30.1", Port: 22},
		{Host: "192.168.30.1", Port: 443},
		{Host: "192.168.30.2", Port: 80},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ScanTargets order = %v, want %v", got, want)
	}
}
