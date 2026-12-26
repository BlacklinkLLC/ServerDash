package system

import (
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)

// cpuMeter measures CPU use between its own readings. gopsutil's
// cpu.Percent(0) keeps one process-wide "last reading", so every caller
// (dashboard polls, the sampler, event triggers) would cut the others'
// window short and turn their numbers into noise.
type cpuMeter struct {
	// minWindow is the shortest span worth measuring: calls closer together
	// than this get the previous answer.
	minWindow time.Duration

	mu        sync.Mutex
	at        time.Time
	total     cpu.TimesStat
	cores     []cpu.TimesStat
	lastTotal float64
	lastCores []float64
}

// sharedCPU serves point-in-time snapshots; the Sampler has its own.
var sharedCPU = newCPUMeter(time.Second)

func newCPUMeter(minWindow time.Duration) *cpuMeter {
	m := &cpuMeter{minWindow: minWindow}
	m.total, m.cores = readCPUTimes()
	return m
}

func readCPUTimes() (total cpu.TimesStat, cores []cpu.TimesStat) {
	if t, err := cpu.Times(false); err == nil && len(t) > 0 {
		total = t[0]
	}
	cores, _ = cpu.Times(true)
	return total, cores
}

func (m *cpuMeter) Read() (total float64, cores []float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.at.IsZero() && time.Since(m.at) < m.minWindow {
		return m.lastTotal, append([]float64(nil), m.lastCores...)
	}
	t, c := readCPUTimes()
	m.lastTotal = busyPercent(m.total, t)
	m.lastCores = make([]float64, len(c))
	for i := range c {
		if i < len(m.cores) {
			m.lastCores[i] = busyPercent(m.cores[i], c[i])
		}
	}
	m.total, m.cores, m.at = t, c, time.Now()
	return m.lastTotal, append([]float64(nil), m.lastCores...)
}

// busyPercent is the share of time between two readings not spent idle.
// Guest time is already counted in User on Linux.
func busyPercent(a, b cpu.TimesStat) float64 {
	sum := func(t cpu.TimesStat) float64 {
		return t.User + t.System + t.Idle + t.Nice + t.Iowait + t.Irq + t.Softirq + t.Steal
	}
	total := sum(b) - sum(a)
	if total <= 0 {
		return 0
	}
	idle := (b.Idle + b.Iowait) - (a.Idle + a.Iowait)
	return min(100, max(0, (total-idle)/total*100))
}
