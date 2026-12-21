-- +goose Up
ALTER TABLE organisations
  ADD COLUMN slack_notify_commented boolean NOT NULL DEFAULT false,
  ADD COLUMN linear_sync_comments boolean NOT NULL DEFAULT false;

ALTER TABLE projects
  ADD COLUMN slack_notify_commented boolean,
  ADD COLUMN linear_sync_comments boolean;

-- +goose Down
ALTER TABLE projects
  DROP COLUMN IF EXISTS linear_sync_comments,
  DROP COLUMN IF EXISTS slack_notify_commented;

ALTER TABLE organisations
  DROP COLUMN IF EXISTS linear_sync_comments,
  DROP COLUMN IF EXISTS slack_notify_commented;
