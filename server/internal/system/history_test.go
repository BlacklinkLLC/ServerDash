package system

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
)

func TestBusyPercent(t *testing.T) {
	a := cpu.TimesStat{User: 100, Idle: 900}
	if got := busyPercent(a, cpu.TimesStat{User: 125, Idle: 965, Iowait: 10}); got != 25 {
		t.Errorf("busy = %v, want 25", got)
	}
	if got := busyPercent(a, a); got != 0 {
		t.Errorf("no elapsed time = %v, want 0", got)
	}
}

func TestRate(t *testing.T) {
	var r rate
	start := time.Now()
	if got := r.per(start, 1000); got != 0 {
		t.Errorf("first reading = %v, want 0", got)
	}
	if got := r.per(start.Add(2*time.Second), 3000); got != 1000 {
		t.Errorf("rate = %v, want 1000", got)
	}
	if got := r.per(start.Add(4*time.Second), 50); got != 0 {
		t.Errorf("after a counter reset = %v, want 0", got)
	}
}

func TestIsWholeDisk(t *testing.T) {
	sys := t.TempDir()
	for _, dir := range []string{"sda", "sda1", "nvme0n1"} {
		if err := os.MkdirAll(filepath.Join(sys, "class", "block", dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(sys, "class", "block", "sda1", "partition"), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"sda": true, "nvme0n1": true, "sda1": false, "dm-0": false, "loop3": false} {
		if got := isWholeDisk(sys, name); got != want {
			t.Errorf("isWholeDisk(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestNetCountersPreferHostNamespace(t *testing.T) {
	proc := t.TempDir()
	if err := os.MkdirAll(filepath.Join(proc, "1", "net"), 0o755); err != nil {
		t.Fatal(err)
	}
	dev := "Inter-|   Receive  |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n" +
		"    lo: 5 1 0 0 0 0 0 0 5 1 0 0 0 0 0 0\n  eth0: 700 1 0 0 0 0 0 0 300 1 0 0 0 0 0 0\n"
	if err := os.WriteFile(filepath.Join(proc, "1", "net", "dev"), []byte(dev), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOST_PROC", proc)
	rx, tx, ok := netTotals()
	if !ok || rx != 700 || tx != 300 {
		t.Fatalf("netTotals = %d, %d, %v", rx, tx, ok)
	}
}
