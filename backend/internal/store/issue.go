package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"bugdocket/internal/grouping"
	"github.com/jackc/pgx/v5"
)

// IssueEventSummary is API JSON for one row in the issue event list.
type IssueEventSummary struct {
	EventID     string            `json:"event_id"`
	Timestamp   time.Time         `json:"timestamp"`
	Environment *string           `json:"environment"`
	Release     *string           `json:"release"`
	Level       *string           `json:"level"`
	Handled     *bool             `json:"handled"`
	InAppFrame  *string           `json:"in_app_frame"`
	Platform    *string           `json:"platform"`
	Tags        map[string]string `json:"tags"`
}

// IssueEventDetail is API JSON for the selected event on GET /api/issues/:id. Embeds grouping.Display* inspector fields.
type IssueEventDetail struct {
	IssueEventSummary
	Message     string                       `json:"message,omitempty"`
	Culprit     string                       `json:"culprit,omitempty"`
	Logger      string                       `json:"logger,omitempty"`
	ServerName  string                       `json:"server_name,omitempty"`
	Transaction string                       `json:"transaction,omitempty"`
	Exceptions  []grouping.DisplayException  `json:"exceptions"`
	Request     *grouping.DisplayRequest     `json:"request,omitempty"`
	User        *grouping.DisplayUser        `json:"user,omitempty"`
	Breadcrumbs []grouping.DisplayBreadcrumb `json:"breadcrumbs,omitempty"`
	Contexts    map[string]any               `json:"contexts,omitempty"`
	Extra       map[string]any               `json:"extra,omitempty"`
	SDK         map[string]any               `json:"sdk,omitempty"`
	Payload     map[string]any               `json:"payload"`
}

// TagValue is API JSON for one counted tag value on an issue.
type TagValue struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// TagGroup is API JSON for one tag key and its value histogram.
type TagGroup struct {
	Key    string     `json:"key"`
	Values []TagValue `json:"values"`
	Total  int        `json:"total"`
}

// HistoryEntry is API JSON for one issue activity row (muted, resolved, …).
type HistoryEntry struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	ActorEmail *string   `json:"actor_email"`
	CreatedAt  time.Time `json:"created_at"`
}

// GroupingInfo is API JSON explaining why events share this issue (fingerprint + algorithm).
type GroupingInfo struct {
	Fingerprint       string `json:"fingerprint"`
	ExceptionType     string `json:"exception_type"`
	Culprit           string `json:"culprit"`
	Message           string `json:"message"`
	NormalisedMessage string `json:"normalised_message"`
	Algorithm         string `json:"algorithm"`
}

// TrendBucket is API JSON for one day on the issue event chart.
type TrendBucket struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// IssueDetail is the API JSON body of GET /api/issues/:id.
type IssueDetail struct {
	Issue    Issue               `json:"issue"`
	Grouping GroupingInfo        `json:"grouping"`
	Event    *IssueEventDetail   `json:"event"`
	Events   []IssueEventSummary `json:"events"`
	Tags     []TagGroup          `json:"tags"`
	History  []HistoryEntry      `json:"history"`
	Trend    []TrendBucket       `json:"trend"`
}

func (s *Store) lookupIssue(ctx context.Context, user User, publicID string) (Issue, error) {
	var zero Issue
	q := issueSelect + `
		WHERE i.organisation_id = $1 AND i.public_id = $2`
	args := []any{user.OrganisationID, publicID}
	if user.Role != "owner" {
		q += ` AND (i.project_id IS NULL OR t.id IN (SELECT team_id FROM team_members WHERE user_id = $3))`
		args = append(args, user.ID)
	}
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return zero, err
	}
	issues, err := scanIssues(rows)
	rows.Close()
	if err != nil {
		return zero, err
	}
	if len(issues) == 0 {
		return zero, ErrNotFound
	}
	return issues[0], nil
}

func (s *Store) GetIssueDetail(ctx context.Context, user User, publicID, eventID string) (IssueDetail, error) {
	var zero IssueDetail
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return zero, err
	}

	events, err := s.listIssueEvents(ctx, issue.ID)
	if err != nil {
		return zero, err
	}
	tags, err := s.issueTags(ctx, issue.ID)
	if err != nil {
		return zero, err
	}
	history, err := s.issueHistory(ctx, issue.ID)
	if err != nil {
		return zero, err
	}
	trend, err := s.issueTrend(ctx, issue.ID)
	if err != nil {
		return zero, err
	}

	want := strings.ReplaceAll(strings.ToLower(eventID), "-", "")
	if want == "" && len(events) > 0 {
		want = strings.ReplaceAll(strings.ToLower(events[0].EventID), "-", "")
	}
	ev, err := s.loadIssueEvent(ctx, issue.ID, want)
	if err != nil {
		return zero, err
	}

	g := GroupingInfo{
		Fingerprint: issue.Fingerprint,
		Algorithm:   "exception type + culprit + message; numbers, UUIDs, and dates in the message become placeholders before hashing",
	}
	if issue.ExceptionType != nil {
		g.ExceptionType = *issue.ExceptionType
	}
	if issue.Culprit != nil {
		g.Culprit = *issue.Culprit
	}
	if ev != nil {
		if g.ExceptionType == "" && len(ev.Exceptions) > 0 {
			g.ExceptionType = ev.Exceptions[len(ev.Exceptions)-1].Type
		}
		if g.Culprit == "" {
			g.Culprit = ev.Culprit
		}
		g.Message = ev.Message
		g.NormalisedMessage = grouping.NormaliseMessage(ev.Message)
	}

	return IssueDetail{
		Issue:    issue,
		Grouping: g,
		Event:    ev,
		Events:   events,
		Tags:     tags,
		History:  history,
		Trend:    trend,
	}, nil
}

func (s *Store) listIssueEvents(ctx context.Context, issueID string) ([]IssueEventSummary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT event_id::text, timestamp, environment, release, level, handled, in_app_frame, payload->>'platform', payload
		FROM events WHERE issue_id = $1
		ORDER BY timestamp DESC, received_at DESC
		LIMIT 200`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []IssueEventSummary
	for rows.Next() {
		var e IssueEventSummary
		var payload []byte
		if err := rows.Scan(&e.EventID, &e.Timestamp, &e.Environment, &e.Release, &e.Level, &e.Handled, &e.InAppFrame, &e.Platform, &payload); err != nil {
			return nil, err
		}
		e.Tags = tagsFromEvent(e.Environment, e.Release, e.Level, e.Handled, payload)
		out = append(out, e)
	}
	if out == nil {
		out = []IssueEventSummary{}
	}
	return out, rows.Err()
}

func (s *Store) loadIssueEvent(ctx context.Context, issueID, wantHex string) (*IssueEventDetail, error) {
	q := `
		SELECT event_id::text, timestamp, environment, release, level, handled, in_app_frame, payload->>'platform', payload
		FROM events WHERE issue_id = $1`
	args := []any{issueID}
	if wantHex != "" {
		q += ` AND replace(event_id::text, '-', '') = $2`
		args = append(args, wantHex)
	}
	q += ` ORDER BY timestamp DESC, received_at DESC LIMIT 1`
	var e IssueEventDetail
	var payload []byte
	err := s.pool.QueryRow(ctx, q, args...).Scan(
		&e.EventID, &e.Timestamp, &e.Environment, &e.Release, &e.Level, &e.Handled, &e.InAppFrame, &e.Platform, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrap("load event", err)
	}
	disp, err := grouping.DisplayFromPayload(payload)
	if err != nil {
		var raw map[string]any
		_ = json.Unmarshal(payload, &raw)
		disp = grouping.DisplayEvent{Payload: raw, Tags: map[string]string{}}
	}
	e.Message = disp.Message
	e.Culprit = disp.Culprit
	e.Logger = disp.Logger
	e.ServerName = disp.ServerName
	e.Transaction = disp.Transaction
	e.Exceptions = disp.Exceptions
	if e.Exceptions == nil {
		e.Exceptions = []grouping.DisplayException{}
	}
	e.Request = disp.Request
	e.User = disp.User
	e.Tags = disp.Tags
	if e.Tags == nil {
		e.Tags = map[string]string{}
	}
	e.Breadcrumbs = disp.Breadcrumbs
	e.Contexts = disp.Contexts
	e.Extra = disp.Extra
	e.SDK = disp.SDK
	e.Payload = disp.Payload
	if e.Payload == nil {
		e.Payload = map[string]any{}
	}
	return &e, nil
}

func (s *Store) issueTags(ctx context.Context, issueID string) ([]TagGroup, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT environment, release, level, handled, payload
		FROM events WHERE issue_id = $1`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]map[string]int{}
	add := func(k, v string) {
		if k == "" || v == "" {
			return
		}
		if counts[k] == nil {
			counts[k] = map[string]int{}
		}
		counts[k][v]++
	}
	for rows.Next() {
		var env, rel, level *string
		var handled *bool
		var payload []byte
		if err := rows.Scan(&env, &rel, &level, &handled, &payload); err != nil {
			return nil, err
		}
		for k, v := range tagsFromEvent(env, rel, level, handled, payload) {
			add(k, v)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		pi, pj := tagPriority(keys[i]), tagPriority(keys[j])
		if pi != pj {
			return pi < pj
		}
		return keys[i] < keys[j]
	})
	out := make([]TagGroup, 0, len(keys))
	for _, k := range keys {
		vals := counts[k]
		list := make([]TagValue, 0, len(vals))
		total := 0
		for v, n := range vals {
			list = append(list, TagValue{Value: v, Count: n})
			total += n
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].Count != list[j].Count {
				return list[i].Count > list[j].Count
			}
			return list[i].Value < list[j].Value
		})
		out = append(out, TagGroup{Key: k, Values: list, Total: total})
	}
	return out, nil
}

func tagsFromEvent(env, rel, level *string, handled *bool, payload []byte) map[string]string {
	parsed, err := grouping.ParseSentryEvent(payload)
	if err != nil {
		out := map[string]string{}
		if env != nil && *env != "" {
			out["environment"] = *env
		}
		if rel != nil && *rel != "" {
			out["release"] = *rel
		}
		if level != nil && *level != "" {
			out["level"] = *level
		}
		return out
	}
	if env != nil && parsed.Environment == "" {
		parsed.Environment = *env
	}
	if rel != nil && parsed.Release == "" {
		parsed.Release = *rel
	}
	if level != nil && parsed.Level == "" {
		parsed.Level = *level
	}
	if handled != nil && parsed.Handled == nil {
		parsed.Handled = handled
	}
	return grouping.DeducedTags(parsed)
}

func tagPriority(k string) int {
	order := []string{"environment", "release", "handled", "level", "url", "user", "browser", "os", "server_name", "transaction", "logger"}
	for i, x := range order {
		if k == x {
			return i
		}
	}
	return len(order) + 1
}

func (s *Store) issueHistory(ctx context.Context, issueID string) ([]HistoryEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT h.id, h.kind, u.email, h.created_at
		FROM issue_history h
		LEFT JOIN users u ON u.id = h.actor_id
		WHERE h.issue_id = $1
		ORDER BY h.created_at DESC, h.id DESC`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HistoryEntry
	for rows.Next() {
		var e HistoryEntry
		if err := rows.Scan(&e.ID, &e.Kind, &e.ActorEmail, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if out == nil {
		out = []HistoryEntry{}
	}
	return out, rows.Err()
}

func (s *Store) issueTrend(ctx context.Context, issueID string) ([]TrendBucket, error) {
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -27)
	rows, err := s.pool.Query(ctx, `
		SELECT (timestamp AT TIME ZONE 'UTC')::date::text, count(*)::int
		FROM events
		WHERE issue_id = $1 AND timestamp >= $2
		GROUP BY 1`, issueID, start)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byDay := map[string]int{}
	for rows.Next() {
		var day string
		var n int
		if err := rows.Scan(&day, &n); err != nil {
			return nil, err
		}
		byDay[day] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]TrendBucket, 0, 28)
	for i := 0; i < 28; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		out = append(out, TrendBucket{Date: d, Count: byDay[d]})
	}
	return out, nil
}

func insertHistory(ctx context.Context, tx pgx.Tx, issueID, kind string, actorID *string, at time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO issue_history (issue_id, kind, actor_id, created_at)
		VALUES ($1, $2, $3, $4)`, issueID, kind, actorID, at)
	return err
}
