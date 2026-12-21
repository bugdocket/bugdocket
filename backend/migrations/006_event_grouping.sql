-- +goose Up
ALTER TABLE events
  ADD COLUMN grouping_source text,
  ADD COLUMN grouping_rule_name text,
  ADD COLUMN grouping_normalised text,
  ADD COLUMN grouping_rewrite text;

-- +goose Down
ALTER TABLE events
  DROP COLUMN IF EXISTS grouping_rewrite,
  DROP COLUMN IF EXISTS grouping_normalised,
  DROP COLUMN IF EXISTS grouping_rule_name,
  DROP COLUMN IF EXISTS grouping_source;
