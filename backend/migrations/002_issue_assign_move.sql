-- +goose Up
ALTER TABLE issue_history DROP CONSTRAINT issue_history_kind_check;
ALTER TABLE issue_history ADD CONSTRAINT issue_history_kind_check CHECK (kind IN (
  'first_seen', 'resolved', 'unresolved', 'muted', 'unmuted', 'regression',
  'assigned', 'unassigned', 'moved'
));
ALTER TABLE issue_history ADD COLUMN detail jsonb;
CREATE INDEX issues_assignee_idx ON issues (assignee_id) WHERE assignee_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS issues_assignee_idx;
ALTER TABLE issue_history DROP COLUMN IF EXISTS detail;
ALTER TABLE issue_history DROP CONSTRAINT issue_history_kind_check;
ALTER TABLE issue_history ADD CONSTRAINT issue_history_kind_check CHECK (kind IN (
  'first_seen', 'resolved', 'unresolved', 'muted', 'unmuted', 'regression'
));
