-- +goose Up
ALTER TABLE ingest_keys
  ADD COLUMN reach text NOT NULL DEFAULT 'external';

ALTER TABLE ingest_keys
  ADD CONSTRAINT ingest_keys_reach_check
  CHECK (reach IN ('external', 'internal', 'both'));

-- +goose Down
ALTER TABLE ingest_keys DROP CONSTRAINT ingest_keys_reach_check;
ALTER TABLE ingest_keys DROP COLUMN reach;
