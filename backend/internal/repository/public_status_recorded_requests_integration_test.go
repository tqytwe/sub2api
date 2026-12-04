//go:build integration

package repository

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

func TestPublicStatusRecordedRequestsSurviveRetention(t *testing.T) {
	ctx := t.Context()
	tx := testTx(t)
	_, err := tx.ExecContext(ctx, `
		CREATE SCHEMA test_public_status_counter;
		SET LOCAL search_path = test_public_status_counter;
		SET LOCAL TIME ZONE 'Asia/Kolkata';
		CREATE TABLE usage_logs (
			id bigint, created_at timestamptz, first_token_ms integer, PRIMARY KEY (id, created_at)
		) PARTITION BY RANGE (created_at);
		CREATE TABLE usage_logs_old PARTITION OF usage_logs FOR VALUES FROM (MINVALUE) TO ('2026-08-29 10:00+00');
		CREATE TABLE usage_logs_new PARTITION OF usage_logs FOR VALUES FROM ('2026-08-29 10:00+00') TO (MAXVALUE);
		CREATE TABLE ops_metrics_hourly (bucket_start timestamptz, platform text, group_id bigint, success_count bigint, error_count_sla bigint);
		INSERT INTO ops_metrics_hourly VALUES ('2026-08-29 10:00+00', NULL, NULL, 9, 1);
		INSERT INTO usage_logs VALUES
			(1, '2026-08-29 08:00+00', NULL),
			(2, '2026-08-29 09:00+00', NULL),
			(3, '2026-08-29 10:15+00', 120);
	`)
	require.NoError(t, err)
	for _, name := range []string{"263_public_status_snapshots.sql", "267_public_status_ops_aggregation_watermark.sql"} {
		migration, err := migrations.FS.ReadFile(name)
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, string(migration))
		require.NoError(t, err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO public_status_snapshots (window_end, total_requests) VALUES
		('2026-08-29 09:00+00', 10),
		('2026-08-29 10:00+00', 2)`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `INSERT INTO ops_aggregation_watermarks (job_name, completed_through) VALUES ($1, '2026-08-29 14:00+00')`, service.OpsHourlyAggregationJobName)
	require.NoError(t, err)

	migration, err := migrations.FS.ReadFile("441_public_status_recorded_requests.sql")
	require.NoError(t, err)
	applyCounterMigration := func() {
		t.Helper()
		_, err := tx.ExecContext(ctx, string(migration))
		require.NoError(t, err)
	}
	applyCounterMigration()

	assertSnapshot := func(hour int, total, ttftSamples int64) {
		t.Helper()
		windowEnd := time.Date(2026, 8, 29, hour, 0, 0, 0, time.UTC)
		_, err := tx.ExecContext(ctx, refreshPublicStatusSnapshotQuery, windowEnd, service.OpsHourlyAggregationJobName)
		require.NoError(t, err)
		var gotTotal, gotTTFT, gotAvailabilitySamples int64
		require.NoError(t, tx.QueryRowContext(ctx, `SELECT total_requests, ttft_sample_count, availability_sample_count FROM public_status_snapshots WHERE window_end = $1`, windowEnd).Scan(&gotTotal, &gotTTFT, &gotAvailabilitySamples))
		require.Equal(t, total, gotTotal, "window ending %s", windowEnd)
		require.Equal(t, ttftSamples, gotTTFT)
		require.EqualValues(t, 10, gotAvailabilitySamples)
	}
	assertSnapshot(11, 12, 1)

	_, err = tx.ExecContext(ctx, `
		DROP TABLE usage_logs_old;
		DELETE FROM usage_logs WHERE id = 3;
		INSERT INTO usage_logs VALUES (4, '2026-08-29 12:00+00', 150) ON CONFLICT DO NOTHING;
		INSERT INTO usage_logs VALUES (4, '2026-08-29 12:00+00', 150) ON CONFLICT DO NOTHING;
		SAVEPOINT canceled_insert;
		INSERT INTO usage_logs VALUES (5, '2026-08-29 12:10+00', 190);
		ROLLBACK TO SAVEPOINT canceled_insert;
	`)
	require.NoError(t, err)
	applyCounterMigration()
	assertSnapshot(12, 12, 0)
	assertSnapshot(13, 13, 1)

	// A late arrival affects later publications without rewriting earlier snapshots.
	_, err = tx.ExecContext(ctx, `INSERT INTO usage_logs VALUES (6, '2026-08-29 10:40+00', 190), (7, '2026-08-29 13:01+00', 210)`)
	require.NoError(t, err)
	assertSnapshot(11, 12, 1)
	assertSnapshot(14, 15, 3)
}
