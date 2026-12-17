-- +goose Up
-- Keep the existing NIC job and its schedule.
SELECT alter_job(job_id, config => config || jsonb_build_object('compress_after', INTERVAL '1 day'))
FROM timescaledb_information.jobs
WHERE hypertable_schema = current_schema() AND hypertable_name = 'nic_metrics'
  AND proc_name = 'policy_compression';

ALTER TABLE node_online SET (
    timescaledb.compress,
    timescaledb.compress_segmentby = 'server_id',
    timescaledb.compress_orderby = 'minute DESC'
);
SELECT add_compression_policy('node_online', INTERVAL '1 day');

-- Each accepted report changes collected_at. Only the server_id key is
-- needed for current snapshots, so allow heap-only updates.
DROP INDEX IF EXISTS idx_server_current_metrics_collected_at;
