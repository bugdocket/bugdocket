-- +goose Up
ALTER TABLE organisations
  ADD COLUMN slack_notify_muted boolean NOT NULL DEFAULT false;

ALTER TABLE projects
  ADD COLUMN slack_notify_muted boolean;

-- +goose Down
ALTER TABLE projects
  DROP COLUMN slack_notify_muted;

ALTER TABLE organisations
  DROP COLUMN slack_notify_muted;
