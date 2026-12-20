-- +goose Up
ALTER TABLE organisations
  ADD COLUMN slack_message_fields text[] NOT NULL DEFAULT ARRAY['title','team','service','environment','release','frame','assignee','count','link'];

ALTER TABLE projects
  ADD COLUMN slack_message_fields text[];

-- +goose Down
ALTER TABLE projects
  DROP COLUMN IF EXISTS slack_message_fields;

ALTER TABLE organisations
  DROP COLUMN IF EXISTS slack_message_fields;
