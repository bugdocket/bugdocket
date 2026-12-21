-- +goose Up
ALTER TABLE issue_comments
  ADD COLUMN linear_comment_id text;

-- +goose Down
ALTER TABLE issue_comments
  DROP COLUMN IF EXISTS linear_comment_id;
