package usage

import (
	"testing"
	"time"
)

func TestParseLimits(t *testing.T) {
	cpu := map[string]float64{"10000 100000": 10, "200000 100000": 200, "max 100000": 0, "": 0, "oi": 0, "1 0": 0}
	for text, want := range cpu {
		if got := parseCPULimit(text); got != want {
			t.Errorf("CPU %q virou %v, esperava %v", text, got, want)
		}
	}
	memory := map[string]int64{"536870912": 536870912, "max": 0, "": 0}
	for text, want := range memory {
		if got := parseMemoryLimit(text); got != want {
			t.Errorf("memória %q virou %v, esperava %v", text, got, want)
		}
	}
}

func TestReadReportsThisProcess(t *testing.T) {
	snapshot, err := NewSampler().Read()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.MemoryBytes <= 0 || snapshot.MemoryPeakBytes <= 0 || snapshot.Uptime <= 0 {
		t.Errorf("medida vazia: %+v", snapshot)
	}
}

func TestCPUNowIsTheLastWindow(t *testing.T) {
	sampler := NewSampler()
	start := sampler.started
	sampler.closeWindow(start.Add(10*time.Second), 5*time.Second)
	sampler.closeWindow(start.Add(20*time.Second), 6*time.Second)
	snapshot, err := sampler.Read()
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.CPUNow != 10 {
		t.Errorf("CPU agora em %v%%, esperava 10%%: 1 s de trabalho em 10 s", snapshot.CPUNow)
	}
}
