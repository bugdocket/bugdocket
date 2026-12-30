-- +goose Up
ALTER TABLE organisations
  ADD COLUMN linear_poll_interval_seconds integer NOT NULL DEFAULT 30
    CHECK (linear_poll_interval_seconds BETWEEN 1 AND 3600);

-- +goose Down
ALTER TABLE organisations
  DROP COLUMN IF EXISTS linear_poll_interval_seconds;
