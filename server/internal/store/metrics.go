package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// MetricSample is one stored point of the metrics history. Its fields match
// system.Sample so the two convert directly.
type MetricSample struct {
	At           time.Time
	CPUPercent   float64
	MemPercent   float64
	Load1        float64
	NetRxBps     float64
	NetTxBps     float64
	DiskReadBps  float64
	DiskWriteBps float64
	Disks        map[string]float64
}

// Which history table to use: every sample, or one average per hour.
type MetricTable string

const (
	MetricsDetailed MetricTable = "metrics_detailed"
	MetricsHourly   MetricTable = "metrics_hourly"
)

func (s *Store) AddMetrics(ctx context.Context, table MetricTable, m MetricSample) error {
	disks, err := json.Marshal(m.Disks)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO `+string(table)+` (at, cpu, mem, load1, rx, tx, disk_read, disk_write, disks)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (at) DO NOTHING
	`, m.At.Unix(), m.CPUPercent, m.MemPercent, m.Load1, m.NetRxBps, m.NetTxBps, m.DiskReadBps, m.DiskWriteBps, string(disks))
	return err
}

// Metrics returns the samples with from <= at < to, oldest first.
func (s *Store) Metrics(ctx context.Context, table MetricTable, from, to time.Time) ([]MetricSample, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT at, cpu, mem, load1, rx, tx, disk_read, disk_write, disks FROM `+string(table)+`
		WHERE at >= ? AND at < ? ORDER BY at
	`, from.Unix(), to.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MetricSample
	for rows.Next() {
		var m MetricSample
		var at int64
		var disks string
		if err := rows.Scan(&at, &m.CPUPercent, &m.MemPercent, &m.Load1, &m.NetRxBps, &m.NetTxBps, &m.DiskReadBps, &m.DiskWriteBps, &disks); err != nil {
			return nil, err
		}
		m.At = time.Unix(at, 0)
		_ = json.Unmarshal([]byte(disks), &m.Disks)
		out = append(out, m)
	}
	return out, rows.Err()
}

// MetricsBounds returns the times of the oldest and newest samples; ok is
// false when the table is empty.
func (s *Store) MetricsBounds(ctx context.Context, table MetricTable) (oldest, newest time.Time, ok bool, err error) {
	var lo, hi sql.NullInt64
	if err := s.DB.QueryRowContext(ctx, `SELECT MIN(at), MAX(at) FROM `+string(table)).Scan(&lo, &hi); err != nil {
		return time.Time{}, time.Time{}, false, err
	}
	return time.Unix(lo.Int64, 0), time.Unix(hi.Int64, 0), lo.Valid, nil
}

func (s *Store) DeleteMetricsBefore(ctx context.Context, table MetricTable, t time.Time) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM `+string(table)+` WHERE at < ?`, t.Unix())
	return err
}
