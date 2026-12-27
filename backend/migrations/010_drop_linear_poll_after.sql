-- +goose Up
ALTER TABLE organisations
  DROP COLUMN IF EXISTS linear_poll_after;

-- +goose Down
ALTER TABLE organisations
  ADD COLUMN linear_poll_after timestamptz;
