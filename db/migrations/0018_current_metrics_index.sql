-- +goose Up
-- Each accepted report changes collected_at. Only the server_id key is
-- needed for current snapshots, so allow heap-only updates.
DROP INDEX IF EXISTS idx_server_current_metrics_collected_at;
