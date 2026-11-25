-- +goose Up
ALTER TABLE issues ADD COLUMN muted_until timestamptz;
CREATE INDEX issues_muted_until_idx ON issues (organisation_id, muted_until)
  WHERE status = 'muted' AND muted_until IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS issues_muted_until_idx;
ALTER TABLE issues DROP COLUMN IF EXISTS muted_until;
