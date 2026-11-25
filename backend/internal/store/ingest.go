package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"bugdocket/internal/grouping"

	"github.com/jackc/pgx/v5"
)

type ingestKeyRow struct {
	ID             string
	OrganisationID string
	DSNID          int
	PublicKey      string
	SecretKey      string
}

func (s *Store) Ingest(ctx context.Context, dsnID int, publicKey, secretKey string, eventJSON []byte) (string, error) {
	parsed, err := grouping.ParseSentryEvent(eventJSON)
	if err != nil {
		return "", wrap("ingest", err)
	}
	id := sentryEventID(parsed.EventID)
	parsed.EventID = id
	if parsed.ExceptionType == "" && parsed.Message == "" {
		return id, nil // not an error event
	}
	key, err := s.lookupIngestKey(ctx, dsnID, publicKey, secretKey)
	if err != nil {
		return "", wrap("ingest", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", wrap("ingest", err)
	}
	defer tx.Rollback(ctx)

	projectID, ruleID, err := routeEvent(ctx, tx, key, parsed)
	if err != nil {
		return "", wrap("ingest", err)
	}
	issueID, created, regressed, muteExpired, ts, err := upsertIssue(ctx, tx, key.OrganisationID, projectID, parsed)
	if err != nil {
		return "", wrap("ingest", err)
	}
	if err := insertEvent(ctx, tx, key, projectID, ruleID, issueID, parsed, ts); err != nil {
		return "", wrap("ingest", err)
	}
	if created {
		if err := insertHistory(ctx, tx, issueID, "first_seen", nil, ts); err != nil {
			return "", wrap("ingest", err)
		}
	}
	if regressed {
		if err := insertHistory(ctx, tx, issueID, "regression", nil, time.Now().UTC()); err != nil {
			return "", wrap("ingest", err)
		}
	}
	if muteExpired {
		if err := insertHistoryDetail(ctx, tx, issueID, "unmuted", nil, time.Now().UTC(), map[string]any{"reason": "expired"}); err != nil {
			return "", wrap("ingest", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", wrap("ingest", err)
	}
	return id, nil
}

func (s *Store) lookupIngestKey(ctx context.Context, dsnID int, publicKey, secretKey string) (ingestKeyRow, error) {
	var key ingestKeyRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, organisation_id, dsn_id, public_key, secret_key
		FROM ingest_keys WHERE dsn_id = $1 AND archived_at IS NULL`, dsnID).
		Scan(&key.ID, &key.OrganisationID, &key.DSNID, &key.PublicKey, &key.SecretKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return key, ErrUnauthorized
	}
	if err != nil {
		return key, err
	}
	if key.PublicKey != publicKey {
		return key, ErrUnauthorized
	}
	if secretKey != "" && secretKey != key.SecretKey {
		return key, ErrUnauthorized
	}
	return key, nil
}

func upsertIssue(ctx context.Context, tx pgx.Tx, orgID string, projectID *string, parsed grouping.ParsedEvent) (issueID string, created, regressed, muteExpired bool, ts time.Time, err error) {
	fp := grouping.GroupingKey(parsed)
	env := parsed.Environment
	rel := parsed.Release
	issueHandled := parsed.Handled != nil && *parsed.Handled
	title := parsed.ExceptionType
	if parsed.Message != "" {
		title = parsed.ExceptionType + ": " + truncate(parsed.Message, 180)
	}
	now := time.Now().UTC()
	ts = now
	if parsed.Timestamp != "" {
		if t, parseErr := time.Parse(time.RFC3339Nano, parsed.Timestamp); parseErr == nil {
			ts = t
		}
	}

	var status string
	var mutedUntil *time.Time
	if projectID != nil {
		err = tx.QueryRow(ctx, `
			SELECT id, status, handled, muted_until FROM issues WHERE project_id = $1 AND fingerprint = $2 FOR UPDATE`,
			*projectID, fp).Scan(&issueID, &status, new(bool), &mutedUntil)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT id, status, handled, muted_until FROM issues
			WHERE organisation_id = $1 AND project_id IS NULL AND fingerprint = $2 FOR UPDATE`,
			orgID, fp).Scan(&issueID, &status, new(bool), &mutedUntil)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		shortID, publicID, allocErr := allocIssueID(ctx, tx, orgID, projectID)
		if allocErr != nil {
			return "", false, false, false, ts, allocErr
		}
		envs := []string{}
		if env != "" {
			envs = []string{env}
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO issues (
				organisation_id, project_id, public_id, fingerprint, short_id, status, title,
				exception_type, culprit, level, count, count_in_current_release, first_seen, last_seen,
				first_release, last_release, last_environment, environments, handled
			) VALUES (
				$1,$2,$3,$4,$5,'open',$6,$7,$8,$9,1,1,$10,$10,$11,$11,$12,$13,$14
			) RETURNING id`,
			orgID, projectID, publicID, fp, shortID, title, nullIfEmpty(parsed.ExceptionType),
			nullIfEmpty(parsed.Culprit), nullIfEmpty(parsed.Level), ts, nullIfEmpty(rel),
			nullIfEmpty(env), envs, issueHandled,
		).Scan(&issueID)
		if err != nil {
			return "", false, false, false, ts, err
		}
		return issueID, true, false, false, ts, nil
	}
	if err != nil {
		return "", false, false, false, ts, err
	}

	newStatus := status
	var lastRegressed any
	if status == "resolved" {
		newStatus = "open"
		lastRegressed = now
		regressed = true
	} else if status == "muted" && mutedUntil != nil && !mutedUntil.After(now) {
		newStatus = "open"
		muteExpired = true
	}
	_, err = tx.Exec(ctx, `
		UPDATE issues SET
			count = count + 1,
			count_in_current_release = CASE
				WHEN coalesce(last_release, '') IS NOT DISTINCT FROM $2 THEN count_in_current_release + 1
				ELSE 1
			END,
			last_seen = $3,
			last_release = COALESCE($4, last_release),
			last_environment = COALESCE($5, last_environment),
			environments = CASE
				WHEN $5 = '' THEN environments
				WHEN $5 = ANY (environments) THEN environments
				ELSE array_append(environments, $5)
			END,
			handled = handled AND $6,
			status = $7,
			last_regressed_at = COALESCE($8, last_regressed_at),
			level = COALESCE($9, level),
			muted_at = CASE WHEN $10 THEN NULL ELSE muted_at END,
			muted_until = CASE WHEN $10 THEN NULL ELSE muted_until END,
			updated_at = now()
		WHERE id = $1`,
		issueID, rel, ts, nullIfEmpty(rel), env, issueHandled, newStatus, lastRegressed, nullIfEmpty(parsed.Level), muteExpired)
	if err != nil {
		return "", false, false, false, ts, err
	}
	return issueID, false, regressed, muteExpired, ts, nil
}

func allocIssueID(ctx context.Context, tx pgx.Tx, orgID string, projectID *string) (shortID int, publicID string, err error) {
	if projectID == nil {
		err = tx.QueryRow(ctx, `
			UPDATE organisations SET next_unassigned_short_id = next_unassigned_short_id + 1 WHERE id = $1
			RETURNING next_unassigned_short_id - 1`, orgID).Scan(&shortID)
		if err != nil {
			return 0, "", err
		}
		return shortID, issuePublicID("", shortID), nil
	}
	var key string
	err = tx.QueryRow(ctx, `
		UPDATE projects SET next_short_id = next_short_id + 1 WHERE id = $1
		RETURNING next_short_id - 1, key`, *projectID).Scan(&shortID, &key)
	if err != nil {
		return 0, "", err
	}
	return shortID, issuePublicID(key, shortID), nil
}

func insertEvent(ctx context.Context, tx pgx.Tx, key ingestKeyRow, projectID *string, ruleID *string, issueID string, parsed grouping.ParsedEvent, ts time.Time) error {
	payload := trimPayload(parsed.Raw)
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var hid *bool
	if parsed.Handled != nil {
		hid = parsed.Handled
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO events (
			issue_id, project_id, organisation_id, ingest_key_id, routing_rule_id,
			event_id, timestamp, environment, release, level, handled, in_app_frame, payload
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (organisation_id, event_id) DO NOTHING`,
		issueID, projectID, key.OrganisationID, key.ID, ruleID,
		asUUID(parsed.EventID), ts, nullIfEmpty(parsed.Environment), nullIfEmpty(parsed.Release), nullIfEmpty(parsed.Level),
		hid, nullIfEmpty(parsed.InAppFrame), payloadJSON)
	return err
}

type ruleRow struct {
	ID         string
	ProjectID  string
	Position   int
	Conditions []byte
	Archived   *time.Time
}

func routeEvent(ctx context.Context, tx pgx.Tx, key ingestKeyRow, ev grouping.ParsedEvent) (projectID *string, ruleID *string, err error) {
	rows, err := tx.Query(ctx, `
		SELECT r.id, r.project_id, r.position, r.conditions, p.archived_at
		FROM routing_rules r
		JOIN projects p ON p.id = r.project_id
		WHERE r.organisation_id = $1 AND r.enabled = true
		ORDER BY r.position ASC`, key.OrganisationID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r ruleRow
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.Position, &r.Conditions, &r.Archived); err != nil {
			return nil, nil, err
		}
		if r.Archived != nil {
			continue
		}
		if matchRule(r.Conditions, key.ID, ev) {
			id := r.ID
			pid := r.ProjectID
			return &pid, &id, nil
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	var def string
	err = tx.QueryRow(ctx, `
		SELECT p.id FROM organisations o
		JOIN projects p ON p.id = o.default_project_id
		WHERE o.id = $1 AND p.archived_at IS NULL`, key.OrganisationID).Scan(&def)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &def, nil, nil
}

func matchRule(raw []byte, ingestKeyID string, ev grouping.ParsedEvent) bool {
	var spec struct {
		All []struct {
			Field string `json:"field"`
			Key   string `json:"key"`
			Op    string `json:"op"`
			Value string `json:"value"`
		} `json:"all"`
	}
	if json.Unmarshal(raw, &spec) != nil || len(spec.All) == 0 {
		return false
	}
	for _, c := range spec.All {
		if c.Op != "" && c.Op != "eq" {
			return false
		}
		switch c.Field {
		case "environment":
			if !eqFold(ev.Environment, c.Value) {
				return false
			}
		case "tag":
			if ev.Tags[c.Key] != c.Value {
				return false
			}
		case "ingest_key_id":
			if ingestKeyID != c.Value {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func trimPayload(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	delete(m, "spans")
	delete(m, "debug_meta")
	if bc, ok := m["breadcrumbs"].(map[string]any); ok {
		if values, ok := bc["values"].([]any); ok && len(values) > 50 {
			bc["values"] = values[len(values)-50:]
		}
	}
	if req, ok := m["request"].(map[string]any); ok {
		if data, ok := req["data"].(string); ok && len(data) > 8*1024 {
			req["data"] = data[:8*1024]
		}
		if headers, ok := req["headers"].(map[string]any); ok {
			delete(headers, "Cookie")
			delete(headers, "cookie")
			delete(headers, "Authorization")
			delete(headers, "authorization")
		}
	}
	return m
}

// sentryEventID is the 32-char hex id Sentry SDKs send and expect in {"id": "..."}.
func sentryEventID(s string) string {
	s = strings.ReplaceAll(strings.ToLower(s), "-", "")
	if len(s) != 32 {
		return randomHex(16)
	}
	return s
}

func asUUID(s string) string {
	s = sentryEventID(s)
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:32]
}
