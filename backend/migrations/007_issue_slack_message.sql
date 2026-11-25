-- +goose Up
ALTER TABLE issues
  ADD COLUMN slack_channel text,
  ADD COLUMN slack_ts text;

-- +goose Down
ALTER TABLE issues
  DROP COLUMN slack_ts,
  DROP COLUMN slack_channel;
