// Package history keeps the server's metrics across restarts: detailed
// samples for a few days, and hourly averages for longer.
package history

import (
	"context"
	"log"
	"sort"
	"time"

	"serverdash/internal/store"
	"serverdash/internal/system"
)

const (
	recordEvery  = 30 * time.Second
	compactEvery = 10 * time.Minute
)

// Ranges the dashboard can ask for, and how wide each averaged point is.
// A zero step means every sample.
var Ranges = map[string]struct{ Span, Step time.Duration }{
	"1h":  {time.Hour, 0},
	"24h": {24 * time.Hour, 5 * time.Minute},
	"7d":  {7 * 24 * time.Hour, 30 * time.Minute},
	"30d": {30 * 24 * time.Hour, 2 * time.Hour},
	"90d": {90 * 24 * time.Hour, 6 * time.Hour},
}

type Recorder struct {
	store   *store.Store
	sampler *system.Sampler
	// How long each table keeps its rows.
	detailed, hourly time.Duration
}

func NewRecorder(st *store.Store, sampler *system.Sampler, detailedDays, hourlyDays int) *Recorder {
	const day = 24 * time.Hour
	return &Recorder{store: st, sampler: sampler, detailed: time.Duration(detailedDays) * day, hourly: time.Duration(hourlyDays) * day}
}

func (r *Recorder) Start(ctx context.Context) {
	go func() {
		// Hours that finished while ServerDash was stopped.
		r.compact(ctx, time.Now())
		record, compact := time.NewTicker(recordEvery), time.NewTicker(compactEvery)
		defer record.Stop()
		defer compact.Stop()
		var last time.Time
		for {
			select {
			case <-ctx.Done():
				return
			case <-record.C:
				last = r.record(ctx, last)
			case <-compact.C:
				r.compact(ctx, time.Now())
			}
		}
	}()
}

// record stores the average of the samples taken since last and returns the
// new "last".
func (r *Recorder) record(ctx context.Context, last time.Time) time.Time {
	var fresh []store.MetricSample
	for _, s := range r.sampler.History() {
		if s.At.After(last) {
			fresh = append(fresh, store.MetricSample(s))
		}
	}
	if len(fresh) == 0 {
		return last
	}
	last = fresh[len(fresh)-1].At
	avg := average(fresh)
	avg.At = last
	if err := r.store.AddMetrics(ctx, store.MetricsDetailed, avg); err != nil {
		log.Printf("history: save sample: %v", err)
	}
	return last
}

// compact averages every finished hour that has detailed samples but no
// hourly row yet, then drops rows past their retention. The order matters:
// nothing detailed is deleted before its hour has been averaged.
func (r *Recorder) compact(ctx context.Context, now time.Time) {
	if err := r.rollUp(ctx, now); err != nil {
		log.Printf("history: hourly averages: %v", err)
		return
	}
	if err := r.store.DeleteMetricsBefore(ctx, store.MetricsDetailed, now.Add(-r.detailed)); err != nil {
		log.Printf("history: clean up detailed samples: %v", err)
	}
	if err := r.store.DeleteMetricsBefore(ctx, store.MetricsHourly, now.Add(-r.hourly)); err != nil {
		log.Printf("history: clean up hourly averages: %v", err)
	}
}

func (r *Recorder) rollUp(ctx context.Context, now time.Time) error {
	oldest, _, ok, err := r.store.MetricsBounds(ctx, store.MetricsDetailed)
	if err != nil || !ok {
		return err
	}
	from := oldest.Truncate(time.Hour)
	if _, newest, ok, err := r.store.MetricsBounds(ctx, store.MetricsHourly); err != nil {
		return err
	} else if ok && !newest.Before(from) {
		from = newest.Add(time.Hour)
	}
	thisHour := now.Truncate(time.Hour)
	if !from.Before(thisHour) {
		return nil
	}
	samples, err := r.store.Metrics(ctx, store.MetricsDetailed, from, thisHour)
	if err != nil {
		return err
	}
	for _, h := range bucket(samples, time.Hour) {
		if err := r.store.AddMetrics(ctx, store.MetricsHourly, h); err != nil {
			return err
		}
	}
	return nil
}

// Query returns the points for one of Ranges, oldest first.
func (r *Recorder) Query(ctx context.Context, name string, now time.Time) ([]system.Sample, error) {
	rng := Ranges[name]
	from := now.Add(-rng.Span)
	samples, err := r.store.Metrics(ctx, store.MetricsDetailed, from, now.Add(time.Second))
	if err != nil {
		return nil, err
	}
	// Hourly averages fill in whatever is older than the detailed samples.
	until := now
	if len(samples) > 0 {
		until = samples[0].At.Truncate(time.Hour)
	}
	if from.Before(until) {
		older, err := r.store.Metrics(ctx, store.MetricsHourly, from, until)
		if err != nil {
			return nil, err
		}
		samples = append(older, samples...)
	}
	if rng.Step > 0 {
		samples = bucket(samples, rng.Step)
	} else if live := r.sampler.History(); len(live) > 0 {
		// The last hour is still in memory at full resolution; only what
		// came before a restart has to come from the database.
		cut := sort.Search(len(samples), func(i int) bool { return !samples[i].At.Before(live[0].At.Truncate(time.Second)) })
		samples = samples[:cut]
		for _, s := range live {
			if !s.At.Before(from) {
				samples = append(samples, store.MetricSample(s))
			}
		}
	}
	out := make([]system.Sample, len(samples))
	for i, s := range samples {
		out[i] = system.Sample(s)
	}
	return out, nil
}

// bucket averages samples (oldest first) into fixed steps; each result is
// stamped with the start of its step, and empty steps are left out.
func bucket(samples []store.MetricSample, step time.Duration) []store.MetricSample {
	var out []store.MetricSample
	for i := 0; i < len(samples); {
		start := samples[i].At.Truncate(step)
		j := i
		for j < len(samples) && samples[j].At.Truncate(step).Equal(start) {
			j++
		}
		avg := average(samples[i:j])
		avg.At = start
		out = append(out, avg)
		i = j
	}
	return out
}

func average(samples []store.MetricSample) store.MetricSample {
	var a store.MetricSample
	n := float64(len(samples))
	seen := map[string]float64{}
	for _, s := range samples {
		a.CPUPercent += s.CPUPercent / n
		a.MemPercent += s.MemPercent / n
		a.Load1 += s.Load1 / n
		a.NetRxBps += s.NetRxBps / n
		a.NetTxBps += s.NetTxBps / n
		a.DiskReadBps += s.DiskReadBps / n
		a.DiskWriteBps += s.DiskWriteBps / n
		for path := range s.Disks {
			seen[path]++
		}
	}
	// A volume mounted partway through is averaged over the samples it's in.
	a.Disks = map[string]float64{}
	for _, s := range samples {
		for path, v := range s.Disks {
			a.Disks[path] += v / seen[path]
		}
	}
	return a
}
