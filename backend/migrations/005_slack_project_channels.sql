-- +goose Up
ALTER TABLE organisations ADD COLUMN slack_channel_id text;
ALTER TABLE projects ADD COLUMN slack_channel_id text;
ALTER TABLE projects ADD COLUMN slack_quiet_environments text[] NOT NULL DEFAULT '{}';

UPDATE organisations o
SET slack_channel_id = s.slack_channel_id
FROM (
  SELECT DISTINCT ON (organisation_id) organisation_id, slack_channel_id
  FROM teams
  WHERE slack_channel_id IS NOT NULL AND btrim(slack_channel_id) <> ''
  ORDER BY organisation_id, created_at
) s
WHERE o.id = s.organisation_id
  AND o.slack_channel_id IS NULL;

ALTER TABLE teams DROP COLUMN slack_channel_id;

-- +goose Down
ALTER TABLE teams ADD COLUMN slack_channel_id text;
ALTER TABLE projects DROP COLUMN slack_quiet_environments;
ALTER TABLE projects DROP COLUMN slack_channel_id;
ALTER TABLE organisations DROP COLUMN slack_channel_id;
