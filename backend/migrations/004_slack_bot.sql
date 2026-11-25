-- +goose Up
ALTER TABLE organisations ADD COLUMN slack_bot_token text;
ALTER TABLE teams ADD COLUMN slack_channel_id text;
ALTER TABLE teams DROP COLUMN slack_webhook_url;

-- +goose Down
ALTER TABLE teams ADD COLUMN slack_webhook_url text;
ALTER TABLE teams DROP COLUMN slack_channel_id;
ALTER TABLE organisations DROP COLUMN slack_bot_token;
