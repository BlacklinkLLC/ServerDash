package alerts

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"serverdash/internal/containers"
	"serverdash/internal/store"
	"serverdash/internal/system"
)

const (
	// diskMargin and clearAfter stop a value hovering at its limit from
	// opening and closing the same alert over and over.
	diskMargin = 2
	clearAfter = 2 * time.Minute
	// A crash-looping container looks fine between restarts.
	crashClearAfter = 5 * time.Minute
)

// problem is something wrong right now.
type problem struct{ key, title string }

// ContainerLister is the part of containers.Client the checks need.
type ContainerLister interface {
	List(ctx context.Context) ([]containers.Container, error)
	OOMKilled(ctx context.Context, id string) (bool, error)
}

func diskProblems(s Settings, disks map[string]float64, open map[string]store.Alert) []problem {
	var out []problem
	for path, used := range disks {
		key := "disk:" + path
		limit := float64(s.DiskPercent)
		if open[key].Active {
			limit -= diskMargin
		}
		if used >= limit {
			out = append(out, problem{key, fmt.Sprintf("Disk %s is %.0f%% full", path, used)})
		}
	}
	return out
}

// sustained reports the average of value over the last window, and whether
// samples cover enough of it to judge.
func sustained(samples []system.Sample, now time.Time, window time.Duration, value func(system.Sample) float64) (avg float64, ok bool) {
	from := now.Add(-window)
	n, sum := 0, 0.0
	var first time.Time
	for _, s := range samples {
		if s.At.Before(from) || s.At.After(now) {
			continue
		}
		if n == 0 {
			first = s.At
		}
		n++
		sum += value(s)
	}
	if n == 0 || first.Sub(from) > window/10 {
		return 0, false
	}
	return sum / float64(n), true
}

func loadProblems(s Settings, samples []system.Sample, now time.Time) (out []problem, known bool) {
	window := time.Duration(s.SustainedMinutes) * time.Minute
	known = true
	check := func(on bool, key, label string, limit int, value func(system.Sample) float64) {
		if !on {
			return
		}
		avg, ok := sustained(samples, now, window, value)
		if !ok {
			known = false
			return
		}
		if avg >= float64(limit) {
			out = append(out, problem{key, fmt.Sprintf("%s has averaged %.0f%% for %d minutes", label, avg, s.SustainedMinutes)})
		}
	}
	check(s.CPU, "cpu", "CPU use", s.CPUPercent, func(x system.Sample) float64 { return x.CPUPercent })
	check(s.Memory, "memory", "Memory use", s.MemoryPercent, func(x system.Sample) float64 { return x.MemPercent })
	return out, known
}

var exitStatus = regexp.MustCompile(`^Exited \((\d+)\)`)

// containerWatch remembers which containers were seen running, so one that
// failed long ago isn't reported as a new crash when alerts are turned on.
type containerWatch struct{ running map[string]bool }

func (w *containerWatch) problems(ctx context.Context, docker ContainerLister, open map[string]store.Alert) ([]problem, error) {
	list, err := docker.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []problem
	running := map[string]bool{}
	for _, c := range list {
		name := strings.TrimPrefix(c.Name, "/")
		if c.State == "running" {
			running[name] = true
			if c.Unhealthy() {
				out = append(out, problem{"container:" + name + ":unhealthy", fmt.Sprintf("Container %s is unhealthy", name)})
			}
			continue
		}
		key := "container:" + name + ":crashed"
		if c.State == "restarting" {
			running[name] = true
			out = append(out, problem{key, fmt.Sprintf("Container %s keeps crashing and restarting", name)})
			continue
		}
		m := exitStatus.FindStringSubmatch(c.Status)
		if m == nil || !w.running[name] && !open[key].Active {
			continue
		}
		code, _ := strconv.Atoi(m[1])
		oom := false
		if code == 137 {
			oom, _ = docker.OOMKilled(ctx, c.ID)
		}
		if oom {
			out = append(out, problem{key, fmt.Sprintf("Container %s was stopped because it ran out of memory", name)})
		} else if !stoppedOnPurpose(code) {
			out = append(out, problem{key, fmt.Sprintf("Container %s crashed (exit code %d)", name, code)})
		}
		// Keep reporting it until it runs again, unless it was stopped.
		running[name] = oom || !stoppedOnPurpose(code)
	}
	w.running = running
	return out, nil
}

// stoppedOnPurpose: a clean exit, or ended by the signals that `docker stop`
// and Ctrl+C send (128 + SIGINT, SIGKILL, SIGTERM).
func stoppedOnPurpose(code int) bool {
	return code == 0 || code == 130 || code == 137 || code == 143
}
