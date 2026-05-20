package discovery

import (
	"reflect"
	"testing"
)

func TestParseHostSetSingleIP(t *testing.T) {
	got, err := ParseHostSet("192.168.30.10", 10)
	if err != nil {
		t.Fatalf("ParseHostSet returned error: %v", err)
	}

	want := []string{"192.168.30.10"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseHostSet() = %v, want %v", got, want)
	}
}

func TestParseHostSetCIDR(t *testing.T) {
	got, err := ParseHostSet("192.168.30.0/30", 10)
	if err != nil {
		t.Fatalf("ParseHostSet returned error: %v", err)
	}

	want := []string{"192.168.30.1", "192.168.30.2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseHostSet() = %v, want %v", got, want)
	}
}

func TestParseHostSetRejectsTooManyHosts(t *testing.T) {
	if _, err := ParseHostSet("192.168.30.0/24", 10); err == nil {
		t.Fatal("ParseHostSet accepted a CIDR above max hosts")
	}
}

func TestParseHostSetRange(t *testing.T) {
	got, err := ParseHostSet("192.168.30.1-3", 10)
	if err != nil {
		t.Fatalf("ParseHostSet returned error: %v", err)
	}

	want := []string{"192.168.30.1", "192.168.30.2", "192.168.30.3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseHostSet() = %v, want %v", got, want)
	}
}
