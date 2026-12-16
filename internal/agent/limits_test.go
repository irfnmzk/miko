package agent

import "testing"

func TestTheContainersCPUQuotaBecomesCPUs(t *testing.T) {
	cases := map[string]float64{"200000 100000": 2, "150000 100000": 1.5, "max 100000": 0, "": 0}
	for text, expected := range cases {
		if got := cpusFrom(text); got != expected {
			t.Fatalf("%q: expected %v, got %v", text, expected, got)
		}
	}
}

func TestTheContainersMemoryLimitBecomesMegabytes(t *testing.T) {
	cases := map[string]int{"4294967296": 4096, "max": 0, "": 0}
	for text, expected := range cases {
		if got := memoryFrom(text); got != expected {
			t.Fatalf("%q: expected %v, got %v", text, expected, got)
		}
	}
}
