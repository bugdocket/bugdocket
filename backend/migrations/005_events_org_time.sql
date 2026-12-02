-- +goose Up
CREATE INDEX events_org_time_idx ON events (organisation_id, timestamp DESC);

-- +goose Down
DROP INDEX IF EXISTS events_org_time_idx;
