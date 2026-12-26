package history

import (
	"context"
	"math"
	"path/filepath"
	"testing"
	"time"

	"serverdash/internal/store"
	"serverdash/internal/system"
)

func open(t *testing.T, path string) *store.Store {
	t.Helper()
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func recorder(st *store.Store, detailedDays, hourlyDays int) *Recorder {
	return NewRecorder(st, system.NewSampler(time.Second, 10, ""), detailedDays, hourlyDays)
}

func add(t *testing.T, st *store.Store, at time.Time, cpu float64) {
	t.Helper()
	m := store.MetricSample{At: at, CPUPercent: cpu, DiskReadBps: cpu * 10, Disks: map[string]float64{"/": cpu}}
	if err := st.AddMetrics(context.Background(), store.MetricsDetailed, m); err != nil {
		t.Fatal(err)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestHistorySurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	now := time.Now()
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	add(t, st, now.Add(-10*time.Minute), 42)
	st.Close()

	got, err := recorder(open(t, path), 7, 90).Query(context.Background(), "1h", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].CPUPercent != 42 || got[0].Disks["/"] != 42 || got[0].DiskReadBps != 420 {
		t.Fatalf("after reopening the database: %+v", got)
	}
}

func TestCompactAveragesBeforeDeleting(t *testing.T) {
	ctx := context.Background()
	st := open(t, filepath.Join(t.TempDir(), "test.db"))
	now := time.Date(2026, 3, 20, 12, 30, 0, 0, time.UTC)
	old := now.Add(-10 * 24 * time.Hour).Truncate(time.Hour)
	add(t, st, old.Add(5*time.Minute), 10)
	add(t, st, old.Add(35*time.Minute), 30)
	add(t, st, now.Add(-5*time.Minute), 99) // the hour in progress

	r := recorder(st, 7, 90)
	r.compact(ctx, now)
	r.compact(ctx, now) // must not change or duplicate anything

	hourly, err := st.Metrics(ctx, store.MetricsHourly, time.Unix(0, 0), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(hourly) != 1 || !hourly[0].At.Equal(old) || !near(hourly[0].CPUPercent, 20) || !near(hourly[0].Disks["/"], 20) {
		t.Fatalf("hourly = %+v", hourly)
	}
	detailed, _ := st.Metrics(ctx, store.MetricsDetailed, time.Unix(0, 0), now)
	if len(detailed) != 1 || detailed[0].CPUPercent != 99 {
		t.Fatalf("detailed after cleanup = %+v", detailed)
	}

	r.compact(ctx, now.Add(100*24*time.Hour))
	hourly, _ = st.Metrics(ctx, store.MetricsHourly, time.Unix(0, 0), old.Add(time.Hour))
	if len(hourly) != 0 {
		t.Fatalf("hourly rows outlived their retention: %+v", hourly)
	}
}

func TestQueryFillsOlderPartFromHourly(t *testing.T) {
	ctx := context.Background()
	st := open(t, filepath.Join(t.TempDir(), "test.db"))
	now := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for h := 1; h <= 72; h++ {
		add(t, st, now.Add(-time.Duration(h)*time.Hour), float64(h))
	}
	r := recorder(st, 1, 90)
	r.compact(ctx, now)

	got, err := r.Query(ctx, "7d", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 72 {
		t.Fatalf("got %d points, want 72", len(got))
	}
	for i := 1; i < len(got); i++ {
		if !got[i].At.After(got[i-1].At) {
			t.Fatalf("points out of order at %d", i)
		}
	}
}

func TestBucketLeavesGapsOut(t *testing.T) {
	base := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	got := bucket([]store.MetricSample{
		{At: base.Add(time.Minute), CPUPercent: 10},
		{At: base.Add(2 * time.Minute), CPUPercent: 20},
		{At: base.Add(21 * time.Minute), CPUPercent: 50},
	}, 5*time.Minute)
	if len(got) != 2 || !near(got[0].CPUPercent, 15) || !got[1].At.Equal(base.Add(20*time.Minute)) {
		t.Fatalf("bucket = %+v", got)
	}
}
