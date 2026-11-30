-- +goose Up
ALTER TABLE organisations
  ADD COLUMN linear_team_id text,
  ADD COLUMN linear_team_name text;

ALTER TABLE teams
  ADD COLUMN linear_team_name text;

ALTER TABLE projects
  ADD COLUMN linear_project_id text,
  ADD COLUMN linear_project_name text;

-- +goose Down
ALTER TABLE projects DROP COLUMN linear_project_name, DROP COLUMN linear_project_id;
ALTER TABLE teams DROP COLUMN linear_team_name;
ALTER TABLE organisations DROP COLUMN linear_team_name, DROP COLUMN linear_team_id;
