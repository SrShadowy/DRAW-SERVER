// Package usage mede quanto o próprio servidor gasta de CPU e memória. Só funciona no Linux, que é
// onde o contêiner roda.
package usage

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	sampleInterval = 10 * time.Second

	residentFile    = "/proc/self/statm"
	cpuLimitFile    = "/sys/fs/cgroup/cpu.max"
	memoryLimitFile = "/sys/fs/cgroup/memory.max"
)

// Snapshot traz a CPU em porcentagem de um núcleo. Limite zero quer dizer desconhecido: nem toda
// hospedagem mostra ao contêiner o teto que impõe.
type Snapshot struct {
	Uptime time.Duration

	CPUNow     float64 // na última janela completa
	CPUAverage float64 // desde que subiu
	CPULimit   float64

	MemoryBytes      int64
	MemoryPeakBytes  int64
	MemoryLimitBytes int64
}

type Sampler struct {
	started time.Time

	mu       sync.Mutex
	lastAt   time.Time
	lastCPU  time.Duration
	recent   float64
	measured bool
}

func NewSampler() *Sampler {
	now := time.Now()
	return &Sampler{started: now, lastAt: now}
}

// Watch mede a CPU em janelas, até o ctx acabar. Medir só na hora da pergunta mostraria um instante
// qualquer, e não o que o servidor vem gastando.
func (s *Sampler) Watch(ctx context.Context) {
	ticker := time.NewTicker(sampleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			if cpu, _, err := processUsage(); err == nil {
				s.closeWindow(now, cpu)
			}
		}
	}
}

func (s *Sampler) closeWindow(now time.Time, cpu time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recent = percent(cpu-s.lastCPU, now.Sub(s.lastAt))
	s.lastAt, s.lastCPU, s.measured = now, cpu, true
}

func (s *Sampler) Read() (Snapshot, error) {
	cpu, peak, err := processUsage()
	if err != nil {
		return Snapshot{}, err
	}
	resident, err := residentBytes()
	if err != nil {
		return Snapshot{}, err
	}

	uptime := time.Since(s.started)
	snapshot := Snapshot{
		Uptime:           uptime,
		CPUAverage:       percent(cpu, uptime),
		CPULimit:         parseCPULimit(readLimit(cpuLimitFile)),
		MemoryBytes:      resident,
		MemoryPeakBytes:  peak,
		MemoryLimitBytes: parseMemoryLimit(readLimit(memoryLimitFile)),
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot.CPUNow = s.recent
	if !s.measured {
		snapshot.CPUNow = snapshot.CPUAverage
	}
	return snapshot, nil
}

func processUsage() (cpu time.Duration, peakBytes int64, err error) {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0, 0, fmt.Errorf("ler o consumo do processo: %w", err)
	}
	const bytesPerKiB = 1 << 10 // no Linux, Maxrss vem em KiB
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano()), usage.Maxrss * bytesPerKiB, nil
}

func residentBytes() (int64, error) {
	text, err := os.ReadFile(residentFile)
	if err != nil {
		return 0, fmt.Errorf("ler a memória do processo: %w", err)
	}
	fields := strings.Fields(string(text))
	if len(fields) < 2 {
		return 0, fmt.Errorf("%s em formato inesperado: %q", residentFile, text)
	}
	pages, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("ler a memória do processo: %w", err)
	}
	return pages * int64(os.Getpagesize()), nil
}

// readLimit devolve vazio se o arquivo não existir, o que vira limite desconhecido.
func readLimit(path string) string {
	text, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(text))
}

// parseCPULimit lê "10000 100000": microssegundos permitidos a cada período. "max" é sem limite.
func parseCPULimit(text string) float64 {
	quotaText, periodText, _ := strings.Cut(text, " ")
	quota, quotaErr := strconv.ParseFloat(quotaText, 64)
	period, periodErr := strconv.ParseFloat(periodText, 64)
	if quotaErr != nil || periodErr != nil || period <= 0 {
		return 0
	}
	return 100 * quota / period
}

func parseMemoryLimit(text string) int64 {
	limit, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return 0
	}
	return limit
}

func percent(part, whole time.Duration) float64 {
	if whole <= 0 {
		return 0
	}
	return 100 * float64(part) / float64(whole)
}
