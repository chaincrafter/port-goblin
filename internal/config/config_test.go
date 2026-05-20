package config

import "testing"

func TestDefaultPortsReturnsCopy(t *testing.T) {
	got := DefaultPorts()
	got[0] = 65000

	again := DefaultPorts()
	if again[0] == 65000 {
		t.Fatal("DefaultPorts returned mutable shared state")
	}
}
