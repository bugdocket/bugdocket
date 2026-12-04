-- +goose Up
-- Dashboard counts and the daily chart filter events by organisation and received_at.
CREATE INDEX events_org_received_idx ON events (organisation_id, received_at);

-- Project delete clears events.project_id. Rule delete checks events.routing_rule_id.
CREATE INDEX events_project_idx ON events (project_id);
CREATE INDEX events_routing_rule_idx ON events (routing_rule_id);

-- +goose Down
DROP INDEX IF EXISTS events_routing_rule_idx;
DROP INDEX IF EXISTS events_project_idx;
DROP INDEX IF EXISTS events_org_received_idx;
