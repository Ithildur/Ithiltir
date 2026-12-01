-- +goose Up
ALTER TABLE traffic_settings
    DROP CONSTRAINT chk_traffic_settings_direction,
    ADD CONSTRAINT chk_traffic_settings_direction
    CHECK (direction_mode IN ('out', 'both', 'max', 'max_bucket_p95'));

ALTER TABLE servers
    DROP CONSTRAINT chk_servers_traffic_direction_mode,
    ADD CONSTRAINT chk_servers_traffic_direction_mode
    CHECK (traffic_direction_mode IN ('default', 'out', 'both', 'max', 'max_bucket_p95'));

ALTER TABLE traffic_monthly ADD COLUMN max_bucket_p95_bytes_per_sec DOUBLE PRECISION;

COMMENT ON COLUMN traffic_monthly.max_bucket_p95_bytes_per_sec IS 'P95 of the higher inbound/outbound rate in each 5-minute bucket (B/s)';
