package store

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"bugdocket/internal/grouping"
	"bugdocket/internal/slack"

	"github.com/jackc/pgx/v5"
)

// ingestKeyRow is a DB row for a live ingest key during ingest.
type ingestKeyRow struct {
	ID             string
	OrganisationID string
	DSNID          int
	PublicKey      string
	SecretKey      string
	Reach          string
}

// IngestResult is the ingest outcome: the stored event id and an optional Slack job.
type IngestResult struct {
	EventID        string
	Notify         *slack.NotifyJob
	PublicID       string
	OrganisationID string
	Regressed      bool
}

// Ingest authenticates the DSN, routes the event, and upserts the issue.
// A payload with neither exception type nor message is acknowledged and dropped
// so SDKs can send session or transaction envelopes without creating issues.
func (s *Store) AuthenticateIngest(ctx context.Context, dsnID int, publicKey, secretKey, listener string) error {
	key, err := s.lookupIngestKey(ctx, dsnID, publicKey, secretKey)
	if err != nil {
		return err
	}
	if !reachAllowed(key.Reach, listener) {
		return ErrIngestReach
	}
	return nil
}

func (s *Store) Ingest(ctx context.Context, dsnID int, publicKey, secretKey string, eventJSON []byte, listener string) (IngestResult, error) {
	key, err := s.lookupIngestKey(ctx, dsnID, publicKey, secretKey)
	if err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	if !reachAllowed(key.Reach, listener) {
		return IngestResult{}, ErrIngestReach
	}
	parsed, err := grouping.ParseSentryEvent(eventJSON)
	if err != nil {
		return IngestResult{}, badRequest("The event payload is not valid JSON.")
	}
	id := sentryEventID(parsed.EventID)
	parsed.EventID = id
	if parsed.ExceptionType == "" && parsed.Message == "" {
		return IngestResult{EventID: id}, nil // not an error event
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	defer tx.Rollback(ctx)

	projectID, ruleID, err := routeEvent(ctx, tx, key, parsed)
	if err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	up, err := upsertIssue(ctx, tx, key.OrganisationID, projectID, parsed)
	if err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	inserted, err := insertEvent(ctx, tx, key, projectID, ruleID, up.ID, parsed, up.TS, up.Decision)
	if err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	if !inserted {
		// Same event id was already stored. Roll back the issue upsert so a retry
		// does not increment the count, move last_seen, or reopen the issue.
		return IngestResult{EventID: id}, nil
	}
	if err := recordIngestHistory(ctx, tx, up); err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return IngestResult{}, wrap("ingest", err)
	}
	job, err := s.slackNotifyJob(ctx, up, parsed)
	publicID, orgID, idErr := s.IssuePublicID(ctx, up.ID)
	if err != nil {
		return IngestResult{EventID: id, PublicID: publicID, OrganisationID: key.OrganisationID, Regressed: up.Regressed}, nil
	}
	if idErr != nil {
		return IngestResult{EventID: id, Notify: job, OrganisationID: key.OrganisationID, Regressed: up.Regressed}, nil
	}
	return IngestResult{EventID: id, Notify: job, PublicID: publicID, OrganisationID: orgID, Regressed: up.Regressed}, nil
}

// recordIngestHistory writes first_seen, regression, and mute-expiry rows for one ingest.
func recordIngestHistory(ctx context.Context, tx pgx.Tx, up upsertState) error {
	if up.Created {
		if err := insertHistory(ctx, tx, up.ID, "first_seen", nil, up.TS); err != nil {
			return err
		}
	}
	if up.Regressed {
		if err := insertHistory(ctx, tx, up.ID, "regression", nil, time.Now().UTC()); err != nil {
			return err
		}
	}
	if up.MuteExpired {
		if err := insertHistoryDetail(ctx, tx, up.ID, "unmuted", nil, time.Now().UTC(), map[string]any{"reason": "expired"}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) lookupIngestKey(ctx context.Context, dsnID int, publicKey, secretKey string) (ingestKeyRow, error) {
	var key ingestKeyRow
	err := s.pool.QueryRow(ctx, `
		SELECT id, organisation_id, dsn_id, public_key, secret_key, reach
		FROM ingest_keys WHERE dsn_id = $1 AND archived_at IS NULL`, dsnID).
		Scan(&key.ID, &key.OrganisationID, &key.DSNID, &key.PublicKey, &key.SecretKey, &key.Reach)
	if errors.Is(err, pgx.ErrNoRows) {
		return key, ErrUnauthorized
	}
	if err != nil {
		return key, err
	}
	plain, err := s.openSecret(key.SecretKey)
	if err != nil {
		return key, ErrUnauthorized
	}
	key.SecretKey = plain
	if key.PublicKey != publicKey {
		return key, ErrUnauthorized
	}
	if subtle.ConstantTimeCompare([]byte(secretKey), []byte(key.SecretKey)) != 1 {
		return key, ErrUnauthorized
	}
	return key, nil
}

func validReach(reach string) bool {
	switch reach {
	case ReachExternal, ReachInternal, ReachBoth:
		return true
	default:
		return false
	}
}

func reachAllowed(reach, listener string) bool {
	switch reach {
	case ReachBoth:
		return listener == ListenerPublic || listener == ListenerPrivate
	case ReachInternal:
		return listener == ListenerPrivate
	case ReachExternal:
		return listener == ListenerPublic
	default:
		return false
	}
}

type upsertState struct {
	ID          string
	Created     bool
	Regressed   bool
	MuteExpired bool
	TS          time.Time
	PrevEnvs    []string
	Status      string
	Decision    grouping.Decision
}

func upsertIssue(ctx context.Context, tx pgx.Tx, orgID string, projectID *string, parsed grouping.ParsedEvent) (upsertState, error) {
	var out upsertState
	rules, err := loadGroupingRulesTx(ctx, tx, orgID)
	if err != nil {
		return out, err
	}
	decision := grouping.Decide(parsed, rules)
	out.Decision = decision
	fp := decision.Fingerprint
	env := parsed.Environment
	rel := parsed.Release
	issueHandled := parsed.Handled != nil && *parsed.Handled
	now := time.Now().UTC()
	out.TS = now
	if t, ok := grouping.EventTime(parsed.Raw["timestamp"]); ok {
		out.TS = t
	}

	handled, mutedUntil, found, err := lockIssue(ctx, tx, orgID, projectID, fp, &out)
	if err != nil {
		return out, err
	}
	if !found {
		return createIssue(ctx, tx, orgID, projectID, fp, parsed, out, env, rel, issueHandled, now, decision.Title)
	}
	return touchIssue(ctx, tx, out, handled, mutedUntil, env, rel, issueHandled, parsed.Level, now)
}

// lockIssue locks the issue for this fingerprint. found is false when no row exists.
// FOR UPDATE locks nothing in that case, so two creators can both pass this check.
func lockIssue(ctx context.Context, tx pgx.Tx, orgID string, projectID *string, fp string, out *upsertState) (handled bool, mutedUntil *time.Time, found bool, err error) {
	if projectID != nil {
		err = tx.QueryRow(ctx, `
			SELECT id, status, handled, environments, muted_until FROM issues WHERE project_id = $1 AND fingerprint = $2 FOR UPDATE`,
			*projectID, fp).Scan(&out.ID, &out.Status, &handled, &out.PrevEnvs, &mutedUntil)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT id, status, handled, environments, muted_until FROM issues
			WHERE organisation_id = $1 AND project_id IS NULL AND fingerprint = $2 FOR UPDATE`,
			orgID, fp).Scan(&out.ID, &out.Status, &handled, &out.PrevEnvs, &mutedUntil)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil, false, nil
	}
	if err != nil {
		return false, nil, false, err
	}
	if out.PrevEnvs == nil {
		out.PrevEnvs = []string{}
	}
	return handled, mutedUntil, true, nil
}

// createIssue inserts a new issue. A fingerprint unique violation means another
// transaction committed the row first. The savepoint undoes this attempt, including
// the short id it allocated, and the event is applied to the winner's issue.
func createIssue(ctx context.Context, tx pgx.Tx, orgID string, projectID *string, fp string, parsed grouping.ParsedEvent, out upsertState, env, rel string, issueHandled bool, now time.Time, titleOverride string) (upsertState, error) {
	if _, err := tx.Exec(ctx, "SAVEPOINT upsert_issue"); err != nil {
		return out, err
	}
	shortID, publicID, err := allocIssueID(ctx, tx, orgID, projectID)
	if err != nil {
		if rbErr := rollbackUpsertSavepoint(ctx, tx); rbErr != nil {
			return out, rbErr
		}
		return out, err
	}
	title := parsed.ExceptionType
	if parsed.Message != "" {
		title = parsed.ExceptionType + ": " + truncate(parsed.Message, 180)
	}
	if strings.TrimSpace(titleOverride) != "" {
		title = truncate(strings.TrimSpace(titleOverride), 180)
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
		nullIfEmpty(parsed.Culprit), nullIfEmpty(parsed.Level), out.TS, nullIfEmpty(rel),
		nullIfEmpty(env), envs, issueHandled,
	).Scan(&out.ID)
	if err != nil {
		if rbErr := rollbackUpsertSavepoint(ctx, tx); rbErr != nil {
			return out, rbErr
		}
		if !isFingerprintConflict(err) {
			return out, err
		}
		// The winner has committed. One retry is enough: this insert waited on the
		// counter row, which the winner held until it committed.
		handled, mutedUntil, found, lockErr := lockIssue(ctx, tx, orgID, projectID, fp, &out)
		if lockErr != nil {
			return out, lockErr
		}
		if !found {
			return out, err
		}
		return touchIssue(ctx, tx, out, handled, mutedUntil, env, rel, issueHandled, parsed.Level, now)
	}
	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT upsert_issue"); err != nil {
		return out, err
	}
	out.Created = true
	out.Status = "open"
	return out, nil
}

func rollbackUpsertSavepoint(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT upsert_issue"); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, "RELEASE SAVEPOINT upsert_issue")
	return err
}

func touchIssue(ctx context.Context, tx pgx.Tx, out upsertState, handled bool, mutedUntil *time.Time, env, rel string, issueHandled bool, level string, now time.Time) (upsertState, error) {
	newStatus := out.Status
	var lastRegressed any
	if out.Status == "resolved" || out.Status == "archived" {
		newStatus = "open"
		lastRegressed = now
		out.Regressed = true
	} else if out.Status == "muted" && mutedUntil != nil && !mutedUntil.After(now) {
		newStatus = "open"
		out.MuteExpired = true
	}
	_, err := tx.Exec(ctx, `
		UPDATE issues SET
			count = count + 1,
			count_in_current_release = CASE
				WHEN coalesce(last_release, '') IS NOT DISTINCT FROM $2 THEN count_in_current_release + 1
				ELSE 1
			END,
			last_seen = GREATEST(last_seen, $3),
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
		out.ID, rel, out.TS, nullIfEmpty(rel), env, issueHandled, newStatus, lastRegressed, nullIfEmpty(level), out.MuteExpired)
	if err != nil {
		return out, err
	}
	out.Status = newStatus
	return out, nil
}

type slackIssueDest struct {
	Token           string
	Channel         string
	Quiet           []string
	PublicID        string
	Title           string
	Team            string
	Service         string
	Count           int64
	NotifyResolved  bool
	NotifyAssigned  bool
	NotifyMuted     bool
	MutedUntil      *time.Time
	LastEnvironment string
	LastRelease     string
	Culprit         string
	Assignee        string
	SlackChannel    string
	SlackTS         string
	MessageFields   []string
}

func (s *Store) slackIssueDest(ctx context.Context, issueID string) (slackIssueDest, error) {
	var d slackIssueDest
	var token, orgChannel, projectChannel, projectName, teamName *string
	var lastEnv, lastRel, culprit, assigneeName, slackChannel, slackTS *string
	var mutedUntil *time.Time
	var orgResolved, orgAssigned, orgMuted bool
	var projResolved, projAssigned, projMuted *bool
	var orgFields, projectFields []string
	err := s.pool.QueryRow(ctx, `
		SELECT o.slack_bot_token, o.slack_channel_id, p.slack_channel_id,
			coalesce(p.slack_quiet_environments, '{}'),
			i.public_id, i.title, i.count, p.name, t.name,
			o.slack_notify_resolved, o.slack_notify_assigned, o.slack_notify_muted,
			p.slack_notify_resolved, p.slack_notify_assigned, p.slack_notify_muted,
			o.slack_message_fields, p.slack_message_fields,
			i.last_environment, i.last_release, i.culprit,
			coalesce(nullif(btrim(au.name), ''), au.email),
			i.slack_channel, i.slack_ts, i.muted_until
		FROM issues i
		JOIN organisations o ON o.id = i.organisation_id
		LEFT JOIN projects p ON p.id = i.project_id
		LEFT JOIN teams t ON t.id = p.team_id
		LEFT JOIN users au ON au.id = i.assignee_id
		WHERE i.id = $1`, issueID).Scan(
		&token, &orgChannel, &projectChannel, &d.Quiet, &d.PublicID, &d.Title, &d.Count, &projectName, &teamName,
		&orgResolved, &orgAssigned, &orgMuted, &projResolved, &projAssigned, &projMuted,
		&orgFields, &projectFields,
		&lastEnv, &lastRel, &culprit, &assigneeName, &slackChannel, &slackTS, &mutedUntil)
	if err != nil {
		return d, err
	}
	plain, err := s.openSecret(deref(token))
	if err != nil {
		return d, err
	}
	d.Token = plain
	d.Channel = strings.TrimSpace(deref(orgChannel))
	if override := strings.TrimSpace(deref(projectChannel)); override != "" {
		d.Channel = override
	}
	d.Team = deref(teamName)
	d.Service = deref(projectName)
	d.NotifyResolved = coalesceBool(projResolved, orgResolved)
	d.NotifyAssigned = coalesceBool(projAssigned, orgAssigned)
	d.NotifyMuted = coalesceBool(projMuted, orgMuted)
	d.MessageFields = slack.ResolveMessageFields(orgFields, projectFields)
	d.MutedUntil = mutedUntil
	d.LastEnvironment = deref(lastEnv)
	d.LastRelease = deref(lastRel)
	d.Culprit = deref(culprit)
	d.Assignee = deref(assigneeName)
	d.SlackChannel = strings.TrimSpace(deref(slackChannel))
	d.SlackTS = strings.TrimSpace(deref(slackTS))
	return d, nil
}

// SaveIssueSlackMessage stores the parent Slack message for later thread replies.
func (s *Store) SaveIssueSlackMessage(ctx context.Context, issueID, channel, ts string) error {
	issueID = strings.TrimSpace(issueID)
	ts = strings.TrimSpace(ts)
	if issueID == "" || ts == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE issues SET slack_channel = NULLIF($2, ''), slack_ts = $3, updated_at = now()
		WHERE id = $1`, issueID, strings.TrimSpace(channel), ts)
	return err
}

func coalesceBool(override *bool, fallback bool) bool {
	if override != nil {
		return *override
	}
	return fallback
}

func (s *Store) slackNotifyJob(ctx context.Context, up upsertState, parsed grouping.ParsedEvent) (*slack.NotifyJob, error) {
	d, err := s.slackIssueDest(ctx, up.ID)
	if err != nil {
		return nil, err
	}
	kind := slack.Decide(slack.DecisionInput{
		Token:     d.Token,
		Channel:   d.Channel,
		Quiet:     d.Quiet,
		EventEnv:  parsed.Environment,
		Status:    up.Status,
		Created:   up.Created,
		Regressed: up.Regressed,
		PrevEnvs:  up.PrevEnvs,
	})
	if kind == slack.KindNone {
		return nil, nil
	}
	job := &slack.NotifyJob{
		Token:       d.Token,
		Channel:     d.Channel,
		Kind:        kind,
		IssueID:     up.ID,
		PublicID:    d.PublicID,
		Title:       d.Title,
		Team:        d.Team,
		Service:     d.Service,
		Environment: parsed.Environment,
		Release:     parsed.Release,
		Frame:       parsed.InAppFrame,
		Count:       d.Count,
		Fields:      d.MessageFields,
	}
	if job.Frame == "" {
		job.Frame = parsed.Culprit
	}
	return job, nil
}

func (s *Store) slackActionJob(ctx context.Context, issueID string, kind slack.Kind) (*slack.NotifyJob, error) {
	d, err := s.slackIssueDest(ctx, issueID)
	if err != nil {
		return nil, err
	}
	if d.Token == "" || d.SlackTS == "" {
		return nil, nil
	}
	channel := d.SlackChannel
	if channel == "" {
		channel = d.Channel
	}
	if channel == "" {
		return nil, nil
	}
	switch kind {
	case slack.KindResolved, slack.KindUnresolved:
		if !d.NotifyResolved {
			return nil, nil
		}
	case slack.KindAssigned, slack.KindUnassigned:
		if !d.NotifyAssigned {
			return nil, nil
		}
	case slack.KindMuted, slack.KindUnmuted:
		if !d.NotifyMuted {
			return nil, nil
		}
	default:
		return nil, nil
	}
	return &slack.NotifyJob{
		Token:       d.Token,
		Channel:     channel,
		Kind:        kind,
		IssueID:     issueID,
		PublicID:    d.PublicID,
		Title:       d.Title,
		Team:        d.Team,
		Service:     d.Service,
		Environment: d.LastEnvironment,
		Release:     d.LastRelease,
		Frame:       d.Culprit,
		Count:       d.Count,
		Assignee:    d.Assignee,
		ThreadTS:    d.SlackTS,
		MuteUntil:   d.MutedUntil,
		Fields:      d.MessageFields,
	}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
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

func insertEvent(ctx context.Context, tx pgx.Tx, key ingestKeyRow, projectID *string, ruleID *string, issueID string, parsed grouping.ParsedEvent, ts time.Time, decision grouping.Decision) (bool, error) {
	payload := trimPayload(parsed.Raw)
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	var hid *bool
	if parsed.Handled != nil {
		hid = parsed.Handled
	}
	tag, err := tx.Exec(ctx, `
		INSERT INTO events (
			issue_id, project_id, organisation_id, ingest_key_id, routing_rule_id,
			event_id, timestamp, environment, release, level, handled, in_app_frame, payload,
			grouping_source, grouping_rule_name, grouping_normalised, grouping_rewrite
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		ON CONFLICT (organisation_id, event_id) DO NOTHING`,
		issueID, projectID, key.OrganisationID, key.ID, ruleID,
		asUUID(parsed.EventID), ts, nullIfEmpty(parsed.Environment), nullIfEmpty(parsed.Release), nullIfEmpty(parsed.Level),
		hid, nullIfEmpty(parsed.InAppFrame), payloadJSON,
		nullIfEmpty(decision.Source), nullIfEmpty(decision.RuleName), decision.NormalisedMessage, decision.RewriteMessage)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// routeEvent loads enabled rules and the default project, then picks a destination.
func routeEvent(ctx context.Context, tx pgx.Tx, key ingestKeyRow, ev grouping.ParsedEvent) (projectID *string, ruleID *string, err error) {
	rules, err := loadRoutingRules(ctx, tx, key.OrganisationID)
	if err != nil {
		return nil, nil, err
	}
	def, err := loadDefaultProject(ctx, tx, key.OrganisationID)
	if err != nil {
		return nil, nil, err
	}
	pick := pickRoute(rules, key.ID, ev, def)
	return pick.ProjectID, pick.RuleID, nil
}

func loadRoutingRules(ctx context.Context, tx pgx.Tx, orgID string) ([]routingRule, error) {
	rows, err := tx.Query(ctx, `
		SELECT r.id, r.project_id, r.conditions, p.archived_at
		FROM routing_rules r
		JOIN projects p ON p.id = r.project_id
		WHERE r.organisation_id = $1 AND r.enabled = true
		ORDER BY r.position ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []routingRule
	for rows.Next() {
		var r routingRule
		var archived *time.Time
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.Conditions, &archived); err != nil {
			return nil, err
		}
		r.Archived = archived != nil
		out = append(out, r)
	}
	return out, rows.Err()
}

func loadDefaultProject(ctx context.Context, tx pgx.Tx, orgID string) (*string, error) {
	var def string
	err := tx.QueryRow(ctx, `
		SELECT p.id FROM organisations o
		JOIN projects p ON p.id = o.default_project_id
		WHERE o.id = $1 AND p.archived_at IS NULL`, orgID).Scan(&def)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &def, nil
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
