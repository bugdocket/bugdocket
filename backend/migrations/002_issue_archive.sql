-- +goose Up
ALTER TABLE issues DROP CONSTRAINT issues_status_check;
ALTER TABLE issues ADD CONSTRAINT issues_status_check
  CHECK (status IN ('open', 'muted', 'resolved', 'archived'));

ALTER TABLE issue_history DROP CONSTRAINT issue_history_kind_check;
ALTER TABLE issue_history ADD CONSTRAINT issue_history_kind_check
  CHECK (kind IN (
    'first_seen', 'resolved', 'unresolved', 'muted', 'unmuted', 'regression',
    'assigned', 'unassigned', 'moved', 'archived', 'unarchived'
  ));

-- +goose Down
ALTER TABLE issue_history DROP CONSTRAINT issue_history_kind_check;
ALTER TABLE issue_history ADD CONSTRAINT issue_history_kind_check
  CHECK (kind IN (
    'first_seen', 'resolved', 'unresolved', 'muted', 'unmuted', 'regression',
    'assigned', 'unassigned', 'moved'
  ));

ALTER TABLE issues DROP CONSTRAINT issues_status_check;
ALTER TABLE issues ADD CONSTRAINT issues_status_check
  CHECK (status IN ('open', 'muted', 'resolved'));
