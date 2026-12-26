-- +goose Up
ALTER TABLE issues
  ADD COLUMN linear_synced_at timestamptz,
  ADD COLUMN linear_updated_at timestamptz;

ALTER TABLE organisations
  ADD COLUMN linear_poll_after timestamptz;

-- +goose Down
ALTER TABLE organisations
  DROP COLUMN IF EXISTS linear_poll_after;

ALTER TABLE issues
  DROP COLUMN IF EXISTS linear_updated_at,
  DROP COLUMN IF EXISTS linear_synced_at;
