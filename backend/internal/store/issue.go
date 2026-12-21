package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"bugdocket/internal/grouping"
	"bugdocket/internal/slack"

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

// CompactFrame is API JSON for one stack frame on GET /api/issues/{id}/event.
type CompactFrame struct {
	Filename string `json:"filename"`
	AbsPath  string `json:"abs_path,omitempty"`
	Function string `json:"function,omitempty"`
	Lineno   *int   `json:"lineno,omitempty"`
	InApp    *bool  `json:"in_app,omitempty"`
}

// CompactException is API JSON for one exception on GET /api/issues/{id}/event.
type CompactException struct {
	Type    string         `json:"type"`
	Value   string         `json:"value,omitempty"`
	Module  string         `json:"module,omitempty"`
	Handled *bool          `json:"handled,omitempty"`
	Frames  []CompactFrame `json:"frames"`
}

// IssueEventPreview is API JSON for GET /api/issues/{id}/event.
type IssueEventPreview struct {
	EventID     string             `json:"event_id"`
	Timestamp   time.Time          `json:"timestamp"`
	Environment *string            `json:"environment,omitempty"`
	Release     *string            `json:"release,omitempty"`
	Level       *string            `json:"level,omitempty"`
	Handled     *bool              `json:"handled,omitempty"`
	InAppFrame  *string            `json:"in_app_frame,omitempty"`
	Platform    *string            `json:"platform,omitempty"`
	Message     string             `json:"message,omitempty"`
	Culprit     string             `json:"culprit,omitempty"`
	Exceptions  []CompactException `json:"exceptions"`
}

// IssueEventDetail is API JSON for the selected event on GET /api/issues/:id and GET /api/issues/{id}/events/{event_id}. Embeds grouping.Display* inspector fields.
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

// ContextGroup is API JSON for one scalar extra key across an issue's stored events.
type ContextGroup struct {
	Key      string     `json:"key"`
	Kind     string     `json:"kind"`
	Values   []TagValue `json:"values"`
	Total    int        `json:"total"`
	Distinct int        `json:"distinct"`
}

// HistoryEntry is API JSON for one issue activity row (muted, resolved, comment, …).
type HistoryEntry struct {
	ID         string          `json:"id"`
	Kind       string          `json:"kind"`
	ActorEmail *string         `json:"actor_email"`
	Detail     json.RawMessage `json:"detail,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	Body       *string         `json:"body,omitempty"`
	UpdatedAt  *time.Time      `json:"updated_at,omitempty"`
	CanEdit    bool            `json:"can_edit,omitempty"`
	CanDelete  bool            `json:"can_delete,omitempty"`
}

// Person is API JSON for a live org member in assignee pickers and filters.
type Person struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GroupingInfo is API JSON explaining why events share this issue (fingerprint + algorithm).
type GroupingInfo struct {
	Fingerprint       string   `json:"fingerprint"`
	ExceptionType     string   `json:"exception_type"`
	Culprit           string   `json:"culprit"`
	Message           string   `json:"message"`
	NormalisedMessage string   `json:"normalised_message"`
	RewriteMessage    string   `json:"rewrite_message"`
	Algorithm         string   `json:"algorithm"`
	Source            string   `json:"source"`
	MatchedRule       string   `json:"matched_rule"`
	SDKFingerprint    []string `json:"sdk_fingerprint"`
}

// TrendBucket is API JSON for one day on the issue event chart.
type TrendBucket struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// IssueListQuery is the filter, search, sort, and page for GET /api/issues.
type IssueListQuery struct {
	Statuses    []string
	Envs        []string
	ProjectKeys []string
	Assignees   []string
	Q           string
	Sort        string
	Order       string
	Page        int
	PageSize    int
}

// IssueList is API JSON for GET /api/issues.
type IssueList struct {
	Items    []Issue `json:"items"`
	Total    int     `json:"total"`
	Page     int     `json:"page"`
	PageSize int     `json:"page_size"`
}

// IssuePatch is a partial update for PATCH /api/issues/{id} and PATCH /api/issues.
type IssuePatch struct {
	Status      *string
	AssigneeID  *string
	HasAssignee bool
	ProjectID   *string
	HasProject  bool
	MutedUntil  *time.Time
}

func (p IssuePatch) empty() bool {
	return p.Status == nil && !p.HasAssignee && !p.HasProject
}

// IssueBulkActionResult is API JSON for PATCH /api/issues.
type IssueBulkActionResult struct {
	Updated int                    `json:"updated"`
	Skipped []string               `json:"skipped"`
	Errors  []IssueBulkActionError `json:"errors"`
}

// IssueBulkActionError is API JSON for one failed id in a bulk action.
type IssueBulkActionError struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

// IssueDetail is the API JSON body of GET /api/issues/:id.
type IssueDetail struct {
	Issue    Issue               `json:"issue"`
	Grouping GroupingInfo        `json:"grouping"`
	Event    *IssueEventDetail   `json:"event"`
	Events   []IssueEventSummary `json:"events"`
	Tags     []TagGroup          `json:"tags"`
	Context  []ContextGroup      `json:"context"`
	History  []HistoryEntry      `json:"history"`
	Trend    []TrendBucket       `json:"trend"`
}

func (s *Store) lookupIssue(ctx context.Context, user User, publicID string) (Issue, error) {
	var zero Issue
	if err := s.expireMutes(ctx, user.OrganisationID); err != nil {
		return zero, err
	}
	q := issueSelect + `
		WHERE i.organisation_id = $1 AND i.public_id = $2`
	args := []any{user.OrganisationID, publicID}
	if user.Role != "owner" {
		q += ` AND (i.project_id IS NULL OR t.id IN (SELECT team_id FROM team_members WHERE user_id = $3 AND organisation_id = $1))`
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
	contextGroups, err := s.issueContext(ctx, issue.ID)
	if err != nil {
		return zero, err
	}
	history, err := s.issueHistory(ctx, issue.ID, user)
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

	g := groupingFromIssue(issue)
	if ev != nil {
		fillGroupingFromEvent(ev, &g)
		if err := s.fillGroupingDecision(ctx, issue.ID, ev, &g); err != nil {
			return zero, err
		}
	}

	return IssueDetail{
		Issue:    issue,
		Grouping: g,
		Event:    ev,
		Events:   events,
		Tags:     tags,
		Context:  contextGroups,
		History:  history,
		Trend:    trend,
	}, nil
}

func groupingFromIssue(issue Issue) GroupingInfo {
	g := GroupingInfo{
		Fingerprint: issue.Fingerprint,
		Algorithm:   grouping.Algorithm,
		Source:      grouping.SourceDefault,
	}
	if issue.ExceptionType != nil {
		g.ExceptionType = *issue.ExceptionType
	}
	if issue.Culprit != nil {
		g.Culprit = *issue.Culprit
	}
	return g
}

func fillGroupingFromEvent(ev *IssueEventDetail, g *GroupingInfo) {
	if g.ExceptionType == "" && len(ev.Exceptions) > 0 {
		g.ExceptionType = ev.Exceptions[len(ev.Exceptions)-1].Type
	}
	if g.Culprit == "" {
		g.Culprit = ev.Culprit
	}
	g.Message = ev.Message
	g.NormalisedMessage = grouping.NormaliseMessage(ev.Message)
	g.RewriteMessage = g.NormalisedMessage
}

func (s *Store) fillGroupingDecision(ctx context.Context, issueID string, ev *IssueEventDetail, g *GroupingInfo) error {
	if g.SDKFingerprint == nil {
		g.SDKFingerprint = []string{}
	}
	if ev == nil {
		return nil
	}
	applyPayloadGrouping(ev, g)
	source, ruleName, normalised, rewrite, err := s.loadGroupingSnapshot(ctx, issueID, ev.EventID)
	if err != nil {
		return err
	}
	if source != nil && *source != "" {
		applyStoredGrouping(g, source, ruleName, normalised, rewrite)
		return nil
	}
	fallbackGroupingExplanation(g)
	return nil
}

func applyPayloadGrouping(ev *IssueEventDetail, g *GroupingInfo) {
	if ev.Payload == nil {
		return
	}
	raw, err := json.Marshal(ev.Payload)
	if err != nil {
		return
	}
	parsed, err := grouping.ParseSentryEvent(raw)
	if err != nil {
		return
	}
	g.SDKFingerprint = parsed.CustomFingerprint
	if g.SDKFingerprint == nil {
		g.SDKFingerprint = []string{}
	}
	if g.ExceptionType == "" {
		g.ExceptionType = parsed.ExceptionType
	}
	if g.Culprit == "" {
		g.Culprit = parsed.Culprit
	}
	if g.Message == "" {
		g.Message = parsed.Message
	}
}

func (s *Store) loadGroupingSnapshot(ctx context.Context, issueID, eventID string) (source, ruleName, normalised, rewrite *string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT grouping_source, grouping_rule_name, grouping_normalised, grouping_rewrite
		FROM events
		WHERE issue_id = $1 AND replace(event_id::text, '-', '') = $2`,
		issueID, strings.ReplaceAll(strings.ToLower(eventID), "-", "")).
		Scan(&source, &ruleName, &normalised, &rewrite)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil, nil, nil
	}
	return source, ruleName, normalised, rewrite, err
}

func applyStoredGrouping(g *GroupingInfo, source, ruleName, normalised, rewrite *string) {
	g.Source = *source
	if ruleName != nil {
		g.MatchedRule = *ruleName
	}
	if normalised != nil {
		g.NormalisedMessage = *normalised
	}
	if rewrite != nil {
		g.RewriteMessage = *rewrite
	}
}

func fallbackGroupingExplanation(g *GroupingInfo) {
	// Events stored before grouping snapshots keep the default explanation.
	// Do not re-run today's rules: that would rewrite why this issue exists.
	msg := grouping.CapGroupingMessage(g.Message)
	g.NormalisedMessage = grouping.NormaliseMessage(msg)
	g.RewriteMessage = g.NormalisedMessage
	if len(g.SDKFingerprint) > 0 {
		g.Source = grouping.SourceSDK
		return
	}
	g.Source = grouping.SourceDefault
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
	applyEventPayload(&e, payload)
	return &e, nil
}

func applyEventPayload(e *IssueEventDetail, payload []byte) {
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
		return fallbackEventTags(env, rel, level)
	}
	overlayStoredEventFields(&parsed, env, rel, level, handled)
	return grouping.DeducedTags(parsed)
}

func fallbackEventTags(env, rel, level *string) map[string]string {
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

func overlayStoredEventFields(parsed *grouping.ParsedEvent, env, rel, level *string, handled *bool) {
	// Columns win only when the payload omitted the field, so a later SDK
	// rename in the stored JSON still shows on the issue.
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

func (s *Store) issueHistory(ctx context.Context, issueID string, user User) ([]HistoryEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT h.id, h.kind, u.email, h.detail, h.created_at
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
		if err := rows.Scan(&e.ID, &e.Kind, &e.ActorEmail, &e.Detail, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	comments, err := s.issueComments(ctx, issueID, user)
	if err != nil {
		return nil, err
	}
	out = append(out, comments...)
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		if out[i].Kind != out[j].Kind {
			return out[i].Kind > out[j].Kind
		}
		return out[i].ID > out[j].ID
	})
	if out == nil {
		out = []HistoryEntry{}
	}
	return out, nil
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
	return insertHistoryDetail(ctx, tx, issueID, kind, actorID, at, nil)
}

func insertHistoryDetail(ctx context.Context, tx pgx.Tx, issueID, kind string, actorID *string, at time.Time, detail any) error {
	var payload []byte
	if detail != nil {
		var err error
		payload, err = json.Marshal(detail)
		if err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO issue_history (organisation_id, issue_id, kind, actor_id, created_at, detail)
		SELECT organisation_id, $1, $2, $3, $4, $5 FROM issues WHERE id = $1`,
		issueID, kind, actorID, at, payload)
	return err
}

func (s *Store) ListPeople(ctx context.Context, orgID string) ([]Person, error) {
	return s.listAssigneesForProject(ctx, orgID, nil)
}

func (s *Store) ListIssueAssignees(ctx context.Context, user User, publicID string) ([]Person, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return nil, err
	}
	return s.listAssigneesForProject(ctx, user.OrganisationID, issue.ProjectID)
}

func (s *Store) listAssigneesForProject(ctx context.Context, orgID string, projectID *string) ([]Person, error) {
	q := `
		SELECT u.id, u.name, u.email
		FROM organisation_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organisation_id = $1 AND m.disabled_at IS NULL`
	args := []any{orgID}
	if projectID != nil {
		q += `
		AND (m.role = 'owner' OR u.id IN (
			SELECT tm.user_id FROM team_members tm
			JOIN projects p ON p.team_id = tm.team_id
			WHERE p.id = $2 AND tm.organisation_id = $1
		))`
		args = append(args, *projectID)
	}
	q += ` ORDER BY lower(coalesce(nullif(btrim(u.name), ''), u.email)), u.email`
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Person{}
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name, &p.Email); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) AssignIssue(ctx context.Context, user User, publicID string, assigneeID *string) (Issue, *slack.NotifyJob, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return issue, nil, err
	}
	assigneeID = emptyIDToNil(assigneeID)
	if sameOpt(issue.AssigneeID, assigneeID) {
		return issue, nil, nil
	}
	person, err := s.assignablePerson(ctx, user.OrganisationID, issue.ProjectID, assigneeID)
	if err != nil {
		return issue, nil, err
	}
	prev, err := s.previousAssignee(ctx, user.OrganisationID, issue, person)
	if err != nil {
		return issue, nil, err
	}
	now := time.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return issue, nil, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE issues SET assignee_id = $2, updated_at = $3 WHERE id = $1`, issue.ID, assigneeID, now)
	if err != nil {
		return issue, nil, err
	}
	kind, detail := assignHistory(person, issue.AssigneeID, prev)
	actor := user.ID
	if err := insertHistoryDetail(ctx, tx, issue.ID, kind, &actor, now, detail); err != nil {
		return issue, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return issue, nil, err
	}
	out, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return out, nil, err
	}
	slackKind := slack.KindAssigned
	if person == nil {
		slackKind = slack.KindUnassigned
	}
	job, jerr := s.slackActionJob(ctx, out.ID, slackKind)
	if jerr != nil {
		return out, nil, nil
	}
	return out, job, nil
}

func emptyIDToNil(id *string) *string {
	if id != nil && *id == "" {
		return nil
	}
	return id
}

func (s *Store) assignablePerson(ctx context.Context, orgID string, projectID *string, assigneeID *string) (*Person, error) {
	if assigneeID == nil {
		return nil, nil
	}
	people, err := s.listAssigneesForProject(ctx, orgID, projectID)
	if err != nil {
		return nil, err
	}
	for i := range people {
		if people[i].ID == *assigneeID {
			return &people[i], nil
		}
	}
	return nil, badRequest("person is not assignable on this project")
}

func (s *Store) previousAssignee(ctx context.Context, orgID string, issue Issue, person *Person) (Person, error) {
	var prev Person
	if person != nil || issue.AssigneeID == nil {
		return prev, nil
	}
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.name, u.email
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = $1
		WHERE u.id = $2`,
		orgID, *issue.AssigneeID).Scan(&prev.ID, &prev.Name, &prev.Email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return prev, err
	}
	if err != nil {
		prev.ID = *issue.AssigneeID
	}
	return prev, nil
}

func assignHistory(person *Person, prevID *string, prev Person) (string, any) {
	if person != nil {
		return "assigned", map[string]any{"assignee_id": person.ID, "assignee_name": person.Name, "assignee_email": person.Email}
	}
	if prevID != nil {
		return "unassigned", map[string]any{"assignee_id": prev.ID, "assignee_name": prev.Name, "assignee_email": prev.Email}
	}
	return "unassigned", nil
}

func (s *Store) MoveIssue(ctx context.Context, user User, publicID string, projectID *string) (Issue, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return issue, err
	}
	projectID = emptyIDToNil(projectID)
	if sameOpt(issue.ProjectID, projectID) {
		return issue, nil
	}
	dest, err := s.moveDestination(ctx, user, projectID)
	if err != nil {
		return issue, err
	}
	now := time.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return issue, err
	}
	defer tx.Rollback(ctx)
	clash, err := fingerprintTaken(ctx, tx, user.OrganisationID, projectID, issue.Fingerprint, issue.ID)
	if err != nil {
		return issue, err
	}
	if clash {
		return issue, conflict("destination already has this issue")
	}
	shortID, newPublicID, err := allocIssueID(ctx, tx, user.OrganisationID, projectID)
	if err != nil {
		return issue, err
	}
	assigneeID := s.assigneeAfterMove(ctx, user.OrganisationID, issue.AssigneeID, projectID)
	_, err = tx.Exec(ctx, `
		UPDATE issues SET project_id = $2, short_id = $3, public_id = $4, assignee_id = $5, updated_at = $6
		WHERE id = $1`, issue.ID, projectID, shortID, newPublicID, assigneeID, now)
	if err != nil {
		if isFingerprintConflict(err) {
			return issue, conflict("destination already has this issue")
		}
		return issue, err
	}
	if _, err := tx.Exec(ctx, `UPDATE events SET project_id = $2 WHERE issue_id = $1`, issue.ID, projectID); err != nil {
		return issue, err
	}
	actor := user.ID
	detail := moveHistoryDetail(issue, dest, newPublicID)
	if err := insertHistoryDetail(ctx, tx, issue.ID, "moved", &actor, now, detail); err != nil {
		return issue, err
	}
	if err := tx.Commit(ctx); err != nil {
		return issue, err
	}
	return s.lookupIssue(ctx, user, newPublicID)
}

func (s *Store) moveDestination(ctx context.Context, user User, projectID *string) (*Project, error) {
	if projectID == nil {
		return nil, nil
	}
	p, err := s.visibleLiveProject(ctx, user, *projectID)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) assigneeAfterMove(ctx context.Context, orgID string, assigneeID, projectID *string) *string {
	if assigneeID != nil && !s.liveUserSeesProject(ctx, orgID, *assigneeID, projectID) {
		return nil
	}
	return assigneeID
}

func moveHistoryDetail(issue Issue, dest *Project, newPublicID string) map[string]any {
	toKey, toName := "", "Unassigned"
	if dest != nil {
		toKey, toName = dest.Key, dest.Name
	}
	fromKey, fromName := "", "Unassigned"
	if issue.ProjectKey != nil {
		fromKey = *issue.ProjectKey
	}
	if issue.ProjectName != nil {
		fromName = *issue.ProjectName
	}
	return map[string]any{
		"from_project_key":  fromKey,
		"from_project_name": fromName,
		"to_project_key":    toKey,
		"to_project_name":   toName,
		"from_public_id":    issue.PublicID,
		"to_public_id":      newPublicID,
	}
}

func (s *Store) visibleLiveProject(ctx context.Context, user User, projectID string) (Project, error) {
	p, err := s.getProject(ctx, user.OrganisationID, projectID)
	if err != nil {
		return p, err
	}
	if p.Archived {
		return p, ErrNotFound
	}
	if user.Role == "owner" {
		return p, nil
	}
	var n int
	err = s.pool.QueryRow(ctx, `
		SELECT count(*) FROM team_members
		WHERE team_id = $1 AND user_id = $2 AND organisation_id = $3`, p.TeamID, user.ID, user.OrganisationID).Scan(&n)
	if err != nil {
		return p, err
	}
	if n == 0 {
		return p, ErrNotFound
	}
	return p, nil
}

func (s *Store) liveUserSeesProject(ctx context.Context, orgID, userID string, projectID *string) bool {
	var role string
	err := s.pool.QueryRow(ctx, `
		SELECT role FROM organisation_members
		WHERE user_id = $1 AND organisation_id = $2 AND disabled_at IS NULL`,
		userID, orgID).Scan(&role)
	if err != nil {
		return false
	}
	if projectID == nil || role == "owner" {
		return true
	}
	var n int
	err = s.pool.QueryRow(ctx, `
		SELECT count(*) FROM team_members tm
		JOIN projects p ON p.team_id = tm.team_id
		WHERE tm.user_id = $1 AND p.id = $2 AND p.archived_at IS NULL AND tm.organisation_id = $3`, userID, *projectID, orgID).Scan(&n)
	return err == nil && n > 0
}

func fingerprintTaken(ctx context.Context, tx pgx.Tx, orgID string, projectID *string, fingerprint, issueID string) (bool, error) {
	var id string
	var err error
	if projectID == nil {
		err = tx.QueryRow(ctx, `
			SELECT id FROM issues
			WHERE organisation_id = $1 AND project_id IS NULL AND fingerprint = $2 AND id <> $3
			FOR UPDATE`, orgID, fingerprint, issueID).Scan(&id)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT id FROM issues
			WHERE project_id = $1 AND fingerprint = $2 AND id <> $3
			FOR UPDATE`, *projectID, fingerprint, issueID).Scan(&id)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func sameOpt(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func uniquePublicIDs(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func bulkErrMsg(err error) string {
	if errors.Is(err, ErrNotFound) {
		return "not found"
	}
	msg := err.Error()
	if i := strings.Index(msg, ": "); i >= 0 {
		msg = msg[i+2:]
	}
	return msg
}

func bulkUnchanged(before, after Issue, action string) bool {
	switch action {
	case "assign":
		return sameOpt(before.AssigneeID, after.AssigneeID)
	case "move":
		return before.PublicID == after.PublicID && sameOpt(before.ProjectID, after.ProjectID)
	default:
		return before.Status == after.Status
	}
}

func (s *Store) applyIssueAction(ctx context.Context, user User, publicID, action string, assigneeID, projectID *string, mutedUntil *time.Time) (Issue, *slack.NotifyJob, error) {
	switch action {
	case "assign":
		return s.AssignIssue(ctx, user, publicID, assigneeID)
	case "move":
		issue, err := s.MoveIssue(ctx, user, publicID, projectID)
		return issue, nil, err
	case "resolve", "unresolve", "mute", "unmute", "archive", "unarchive":
		return s.SetIssueStatus(ctx, user, publicID, action, mutedUntil)
	default:
		return Issue{}, nil, badRequest("unknown action")
	}
}

func statusAction(current, want string) (string, error) {
	switch want {
	case "resolved":
		if current == "resolved" {
			return "", nil
		}
		return "resolve", nil
	case "muted":
		if current == "muted" {
			return "", nil
		}
		return "mute", nil
	case "archived":
		if current == "archived" {
			return "", nil
		}
		return "archive", nil
	case "open":
		switch current {
		case "open":
			return "", nil
		case "muted":
			return "unmute", nil
		case "resolved":
			return "unresolve", nil
		case "archived":
			return "unarchive", nil
		default:
			return "unresolve", nil
		}
	default:
		return "", badRequest("status must be open, muted, resolved, or archived")
	}
}

// PatchIssue applies a partial update: status, assignee, and/or project.
func (s *Store) PatchIssue(ctx context.Context, user User, publicID string, patch IssuePatch) (Issue, []*slack.NotifyJob, error) {
	if patch.empty() {
		return Issue{}, nil, badRequest("no fields to update")
	}
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return issue, nil, err
	}
	id := publicID
	var jobs []*slack.NotifyJob
	if patch.Status != nil {
		action, err := statusAction(issue.Status, *patch.Status)
		if err != nil {
			return issue, nil, err
		}
		if action != "" {
			var until *time.Time
			if action == "mute" {
				until = patch.MutedUntil
			}
			next, job, err := s.SetIssueStatus(ctx, user, id, action, until)
			if err != nil {
				return issue, nil, err
			}
			issue = next
			if job != nil {
				jobs = append(jobs, job)
			}
		}
	}
	if patch.HasAssignee {
		next, job, err := s.AssignIssue(ctx, user, id, patch.AssigneeID)
		if err != nil {
			return issue, nil, err
		}
		issue = next
		if job != nil {
			jobs = append(jobs, job)
		}
	}
	if patch.HasProject {
		next, err := s.MoveIssue(ctx, user, id, patch.ProjectID)
		if err != nil {
			return issue, nil, err
		}
		issue = next
	}
	return issue, jobs, nil
}

// PatchIssues applies the same partial update to many public ids.
func (s *Store) PatchIssues(ctx context.Context, user User, ids []string, patch IssuePatch) (IssueBulkActionResult, []*slack.NotifyJob, error) {
	out := IssueBulkActionResult{Skipped: []string{}, Errors: []IssueBulkActionError{}}
	ids = uniquePublicIDs(ids)
	if len(ids) == 0 {
		return out, nil, badRequest("ids required")
	}
	if len(ids) > maxIssuePageSize {
		return out, nil, badRequest("too many ids")
	}
	if patch.empty() {
		return out, nil, badRequest("no fields to update")
	}
	if patch.Status != nil {
		if _, err := statusAction("open", *patch.Status); err != nil {
			return out, nil, err
		}
	}
	var jobs []*slack.NotifyJob
	for _, id := range ids {
		before, err := s.lookupIssue(ctx, user, id)
		if err != nil {
			out.Errors = append(out.Errors, IssueBulkActionError{ID: id, Error: bulkErrMsg(err)})
			continue
		}
		after, itemJobs, err := s.PatchIssue(ctx, user, id, patch)
		if err != nil {
			out.Errors = append(out.Errors, IssueBulkActionError{ID: id, Error: bulkErrMsg(err)})
			continue
		}
		if patchUnchanged(before, after, patch) {
			out.Skipped = append(out.Skipped, id)
			continue
		}
		out.Updated++
		jobs = append(jobs, itemJobs...)
	}
	return out, jobs, nil
}

func patchUnchanged(before, after Issue, patch IssuePatch) bool {
	if patch.Status != nil && before.Status != after.Status {
		return false
	}
	if patch.HasAssignee && !sameOpt(before.AssigneeID, after.AssigneeID) {
		return false
	}
	if patch.HasProject && (before.PublicID != after.PublicID || !sameOpt(before.ProjectID, after.ProjectID)) {
		return false
	}
	return true
}

// BulkIssueAction applies one issue action to many public ids and returns per-id outcomes.
func (s *Store) BulkIssueAction(ctx context.Context, user User, ids []string, action string, assigneeID, projectID *string, mutedUntil *time.Time) (IssueBulkActionResult, []*slack.NotifyJob, error) {
	out := IssueBulkActionResult{Skipped: []string{}, Errors: []IssueBulkActionError{}}
	ids = uniquePublicIDs(ids)
	if len(ids) == 0 {
		return out, nil, badRequest("ids required")
	}
	if len(ids) > maxIssuePageSize {
		return out, nil, badRequest("too many ids")
	}
	switch action {
	case "assign", "move", "resolve", "unresolve", "mute", "unmute", "archive", "unarchive":
	default:
		return out, nil, badRequest("unknown action")
	}
	var jobs []*slack.NotifyJob
	for _, id := range ids {
		before, err := s.lookupIssue(ctx, user, id)
		if err != nil {
			out.Errors = append(out.Errors, IssueBulkActionError{ID: id, Error: bulkErrMsg(err)})
			continue
		}
		after, job, err := s.applyIssueAction(ctx, user, id, action, assigneeID, projectID, mutedUntil)
		if err != nil {
			out.Errors = append(out.Errors, IssueBulkActionError{ID: id, Error: bulkErrMsg(err)})
			continue
		}
		if bulkUnchanged(before, after, action) {
			out.Skipped = append(out.Skipped, id)
			continue
		}
		out.Updated++
		if job != nil {
			jobs = append(jobs, job)
		}
	}
	return out, jobs, nil
}

// DeleteIssue removes an issue and cascaded events, history, and comments.
func (s *Store) DeleteIssue(ctx context.Context, user User, publicID string) error {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM issues WHERE id = $1`, issue.ID)
	return wrap("delete issue", err)
}

// DeleteIssues removes many issues by public id.
func (s *Store) DeleteIssues(ctx context.Context, user User, ids []string) (IssueBulkActionResult, error) {
	out := IssueBulkActionResult{Skipped: []string{}, Errors: []IssueBulkActionError{}}
	ids = uniquePublicIDs(ids)
	if len(ids) == 0 {
		return out, badRequest("ids required")
	}
	if len(ids) > maxIssuePageSize {
		return out, badRequest("too many ids")
	}
	for _, id := range ids {
		if err := s.DeleteIssue(ctx, user, id); err != nil {
			out.Errors = append(out.Errors, IssueBulkActionError{ID: id, Error: bulkErrMsg(err)})
			continue
		}
		out.Updated++
	}
	return out, nil
}
