-- Keep public request counts after raw usage logs expire. Take the write lock
-- before seeding so every row is counted by either the bootstrap or the trigger.
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '30s';
LOCK TABLE usage_logs IN SHARE ROW EXCLUSIVE MODE;

CREATE TABLE IF NOT EXISTS public_status_recorded_requests_hourly (
    bucket_start TIMESTAMPTZ NOT NULL,
    shard SMALLINT NOT NULL CHECK (shard BETWEEN 0 AND 31),
    request_count BIGINT NOT NULL CHECK (request_count > 0),
    PRIMARY KEY (bucket_start, shard)
);

-- Seed retained rows and add only the shortfall against the historical peak.
-- Put the shortfall in the final hour covered by the peak snapshot. A later
-- snapshot may report fewer calls because old partitions have already expired.
WITH retained AS MATERIALIZED (
    SELECT date_trunc('hour', created_at, 'UTC') AS bucket_start, COUNT(*) AS request_count
    FROM usage_logs
    WHERE NOT EXISTS (SELECT 1 FROM public_status_recorded_requests_hourly)
    GROUP BY 1
), peak AS (
    SELECT window_end, total_requests
    FROM public_status_snapshots
    WHERE NOT EXISTS (SELECT 1 FROM public_status_recorded_requests_hourly)
    ORDER BY total_requests DESC, window_end ASC
    LIMIT 1
), seed AS (
    SELECT bucket_start, request_count FROM retained
    UNION ALL
    SELECT peak.window_end - INTERVAL '1 hour',
           peak.total_requests - COALESCE(SUM(retained.request_count), 0)
    FROM peak
    LEFT JOIN retained ON retained.bucket_start < peak.window_end
    GROUP BY peak.window_end, peak.total_requests
)
INSERT INTO public_status_recorded_requests_hourly (bucket_start, shard, request_count)
SELECT bucket_start, 0, SUM(request_count)::bigint
FROM seed
WHERE request_count > 0
GROUP BY bucket_start;

CREATE OR REPLACE FUNCTION record_public_status_requests()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    -- Spread concurrent writers over multiple rows. A transaction keeps the
    -- same shard across batches, and each statement locks hours in order.
    INSERT INTO public_status_recorded_requests_hourly (bucket_start, shard, request_count)
    SELECT date_trunc('hour', created_at, 'UTC'), (txid_current() % 32)::smallint, COUNT(*)
    FROM new_public_status_usage
    GROUP BY 1
    ORDER BY 1
    ON CONFLICT (bucket_start, shard) DO UPDATE
    SET request_count = public_status_recorded_requests_hourly.request_count + EXCLUDED.request_count;
    RETURN NULL;
END;
$$;

DROP TRIGGER IF EXISTS usage_logs_record_public_status_requests ON usage_logs;
CREATE TRIGGER usage_logs_record_public_status_requests
    AFTER INSERT ON usage_logs
    REFERENCING NEW TABLE AS new_public_status_usage
    FOR EACH STATEMENT
    EXECUTE FUNCTION record_public_status_requests();

COMMENT ON TABLE public_status_recorded_requests_hourly IS
    'Durable UTC hourly counts of recorded usage for public status snapshots, independent of usage log retention.';
