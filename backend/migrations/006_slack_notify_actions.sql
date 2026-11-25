-- +goose Up
ALTER TABLE organisations
  ADD COLUMN slack_notify_resolved boolean NOT NULL DEFAULT false,
  ADD COLUMN slack_notify_assigned boolean NOT NULL DEFAULT false;

ALTER TABLE projects
  ADD COLUMN slack_notify_resolved boolean,
  ADD COLUMN slack_notify_assigned boolean;

-- +goose Down
ALTER TABLE projects
  DROP COLUMN slack_notify_assigned,
  DROP COLUMN slack_notify_resolved;

ALTER TABLE organisations
  DROP COLUMN slack_notify_assigned,
  DROP COLUMN slack_notify_resolved;
