-- +goose Up
ALTER TABLE users
  ADD COLUMN issue_preview boolean NOT NULL DEFAULT true;

-- +goose Down
ALTER TABLE users
  DROP COLUMN IF EXISTS issue_preview;
