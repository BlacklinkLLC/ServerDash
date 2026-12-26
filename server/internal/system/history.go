package system

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	psnet "github.com/shirou/gopsutil/v3/net"
)

// diskUsageEvery limits how often the sampler measures volumes: they fill
// slowly, and statfs on every mount is the costliest part of a sample.
const diskUsageEvery = 30 * time.Second

// Sample is one point of the metrics history the overview's charts draw
// from. Network and disk I/O figures are rates (bytes/sec) over the sample
// interval.
type Sample struct {
	At           time.Time          `json:"at"`
	CPUPercent   float64            `json:"cpu"`
	MemPercent   float64            `json:"mem"`
	Load1        float64            `json:"load1"`
	NetRxBps     float64            `json:"rx"`
	NetTxBps     float64            `json:"tx"`
	DiskReadBps  float64            `json:"read"`
	DiskWriteBps float64            `json:"write"`
	Disks        map[string]float64 `json:"disks,omitempty"` // mountpoint -> used percent
}

// Sampler records a Sample every interval into a fixed-size ring, so charts
// have history the moment the page loads instead of starting empty.
type Sampler struct {
	interval time.Duration
	size     int
	hostRoot string

	mu      sync.RWMutex
	samples []Sample
}

func NewSampler(interval time.Duration, size int, hostRoot string) *Sampler {
	return &Sampler{interval: interval, size: size, hostRoot: hostRoot}
}

func (s *Sampler) Start(ctx context.Context) {
	go func() {
		var rx, tx, read, write rate
		var disks map[string]float64
		var disksAt time.Time
		meter := newCPUMeter(0)
		t := time.NewTicker(s.interval)
		defer t.Stop()
		for {
			now := time.Now()
			sample := Sample{At: now}
			sample.CPUPercent, _ = meter.Read()
			if vm, err := mem.VirtualMemory(); err == nil {
				sample.MemPercent = vm.UsedPercent
			}
			if avg, err := load.Avg(); err == nil {
				sample.Load1 = avg.Load1
			}
			if in, out, ok := netTotals(); ok {
				sample.NetRxBps, sample.NetTxBps = rx.per(now, in), tx.per(now, out)
			}
			if r, w, ok := diskTotals(); ok {
				sample.DiskReadBps, sample.DiskWriteBps = read.per(now, r), write.per(now, w)
			}
			if now.Sub(disksAt) >= diskUsageEvery {
				disks, disksAt = diskPercents(s.hostRoot), now
			}
			sample.Disks = disks

			s.mu.Lock()
			s.samples = append(s.samples, sample)
			if len(s.samples) > s.size {
				s.samples = s.samples[len(s.samples)-s.size:]
			}
			s.mu.Unlock()

			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

// History returns a copy of the recorded samples, oldest first. The first
// sample's rates are always zero (there's no prior reading to diff).
func (s *Sampler) History() []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Sample, len(s.samples))
	copy(out, s.samples)
	return out
}

// rate turns a growing byte counter into bytes per second.
type rate struct {
	last uint64
	at   time.Time
}

func (r *rate) per(now time.Time, total uint64) float64 {
	var v float64
	// A smaller total means the counter reset or a device went away.
	if secs := now.Sub(r.at).Seconds(); !r.at.IsZero() && secs > 0 && total >= r.last {
		v = float64(total-r.last) / secs
	}
	r.last, r.at = total, now
	return v
}

// netTotals sums bytes across every non-loopback interface.
func netTotals() (rx, tx uint64, ok bool) {
	counters, err := netCounters()
	if err != nil {
		return 0, 0, false
	}
	for _, c := range counters {
		if c.Name == "lo" {
			continue
		}
		rx += c.BytesRecv
		tx += c.BytesSent
	}
	return rx, tx, true
}

// netCounters reads the host's interfaces. In the container, <proc>/net is
// a link to the reading process's own network namespace even on the host's
// /proc, so it only shows the container's traffic; PID 1's is the host's.
func netCounters() ([]psnet.IOCountersStat, error) {
	if proc := os.Getenv("HOST_PROC"); proc != "" {
		if c, err := psnet.IOCountersByFile(true, filepath.Join(proc, "1", "net", "dev")); err == nil && len(c) > 0 {
			return c, nil
		}
	}
	return psnet.IOCounters(true)
}

// diskTotals sums bytes read and written across physical disks.
func diskTotals() (read, write uint64, ok bool) {
	counters, err := disk.IOCounters()
	if err != nil {
		return 0, 0, false
	}
	sys := os.Getenv("HOST_SYS")
	if sys == "" {
		sys = "/sys"
	}
	for name, c := range counters {
		if !isWholeDisk(sys, name) {
			continue
		}
		read += c.ReadBytes
		write += c.WriteBytes
	}
	return read, write, true
}

// isWholeDisk skips partitions and stacked devices (LVM, RAID, loop), whose
// traffic is already counted on the disk underneath.
func isWholeDisk(sys, name string) bool {
	for _, p := range []string{"loop", "ram", "zram", "dm-", "md", "sr", "fd"} {
		if strings.HasPrefix(name, p) {
			return false
		}
	}
	_, err := os.Stat(filepath.Join(sys, "class", "block", name, "partition"))
	return err != nil
}

func diskPercents(hostRoot string) map[string]float64 {
	parts, err := disk.Partitions(false)
	if err != nil {
		return nil
	}
	out := map[string]float64{}
	for _, d := range collectDisks(parts, hostRoot) {
		out[d.Path] = d.UsedPercent
	}
	return out
}
