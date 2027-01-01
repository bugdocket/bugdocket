package store

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// EventListQuery is the filter, search, sort, and page for GET /api/events.
type EventListQuery struct {
	Envs        []string
	ProjectKeys []string
	Levels      []string
	Q           string
	Sort        string
	Order       string
	Page        int
	PageSize    int
}

// EventListItem is API JSON for one ingested event on GET /api/events.
type EventListItem struct {
	EventID       string    `json:"event_id"`
	Timestamp     time.Time `json:"timestamp"`
	Level         *string   `json:"level"`
	Environment   *string   `json:"environment"`
	Release       *string   `json:"release"`
	Handled       *bool     `json:"handled"`
	Platform      *string   `json:"platform"`
	IssuePublicID string    `json:"issue_public_id"`
	IssueTitle    string    `json:"issue_title"`
	IssueStatus   string    `json:"issue_status"`
	ProjectKey    *string   `json:"project_key"`
	ProjectName   *string   `json:"project_name"`
	TeamName      *string   `json:"team_name"`
}

// EventList is API JSON for GET /api/events.
type EventList struct {
	Items        []EventListItem `json:"items"`
	Total        int             `json:"total"`
	Page         int             `json:"page"`
	PageSize     int             `json:"page_size"`
	Environments []string        `json:"environments"`
}

// EventDetail is API JSON for GET /api/events/{event_id}. It is one stored sample plus its parent issue.
type EventDetail struct {
	IssueEventDetail
	IssuePublicID string  `json:"issue_public_id"`
	IssueTitle    string  `json:"issue_title"`
	IssueStatus   string  `json:"issue_status"`
	ProjectKey    *string `json:"project_key"`
	ProjectName   *string `json:"project_name"`
	TeamName      *string `json:"team_name"`
}

const eventFrom = `
		FROM events e
		JOIN issues i ON i.id = e.issue_id
		LEFT JOIN projects p ON p.id = e.project_id
		LEFT JOIN teams t ON t.id = p.team_id`

// ListEvents is GET /api/events.
func (s *Store) ListEvents(ctx context.Context, user User, query EventListQuery) (EventList, error) {
	var out EventList
	orderBy, err := parseEventSort(query.Sort, query.Order)
	if err != nil {
		return out, err
	}
	page, pageSize := clampIssuePage(query.Page, query.PageSize)
	where, args, err := eventListScope(user, query)
	if err != nil {
		return out, err
	}
	out.Environments, err = s.eventEnvironments(ctx, user)
	if err != nil {
		return out, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) `+eventFrom+where, args...).Scan(&out.Total); err != nil {
		return out, err
	}
	pageCount := 1
	if out.Total > 0 {
		pageCount = (out.Total + pageSize - 1) / pageSize
	}
	if page > pageCount {
		page = pageCount
	}
	out.Page = page
	out.PageSize = pageSize
	n := len(args) + 1
	q := `SELECT e.event_id::text, e.timestamp, e.level, e.environment, e.release, e.handled, NULLIF(e.payload->>'platform', ''),
		i.public_id, i.title, i.status, p.key, p.name, t.name` + eventFrom + where + ` ` + orderBy +
		` LIMIT $` + itoa(n) + ` OFFSET $` + itoa(n+1)
	rows, err := s.pool.Query(ctx, q, append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	items, err := scanEventList(rows)
	if err != nil {
		return out, err
	}
	if items == nil {
		items = []EventListItem{}
	}
	out.Items = items
	return out, nil
}

// GetEvent is GET /api/events/{event_id}. Hidden events are not found.
func (s *Store) GetEvent(ctx context.Context, user User, eventID string) (EventDetail, error) {
	var out EventDetail
	want := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(eventID)), "-", "")
	if want == "" {
		return out, ErrNotFound
	}
	where, args := eventScope(user)
	n := len(args) + 1
	where += ` AND replace(e.event_id::text, '-', '') = $` + itoa(n)
	args = append(args, want)
	q := `SELECT e.event_id::text, e.timestamp, e.environment, e.release, e.level, e.handled, e.in_app_frame,
		NULLIF(e.payload->>'platform', ''), e.payload,
		i.public_id, i.title, i.status, p.key, p.name, t.name` + eventFrom + where
	var payload []byte
	err := s.pool.QueryRow(ctx, q, args...).Scan(
		&out.EventID, &out.Timestamp, &out.Environment, &out.Release, &out.Level, &out.Handled, &out.InAppFrame, &out.Platform, &payload,
		&out.IssuePublicID, &out.IssueTitle, &out.IssueStatus, &out.ProjectKey, &out.ProjectName, &out.TeamName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, wrap("get event", err)
	}
	applyEventPayload(&out.IssueEventDetail, payload)
	return out, nil
}

// eventEnvironments is every environment on an event this user can see.
// It ignores the list filters so the menu stays complete while one environment is selected.
func (s *Store) eventEnvironments(ctx context.Context, user User) ([]string, error) {
	where, args := eventScope(user)
	q := `SELECT DISTINCT e.environment ` + eventFrom + where + `
		AND e.environment IS NOT NULL AND btrim(e.environment) <> ''
		ORDER BY 1`
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func scanEventList(rows pgx.Rows) ([]EventListItem, error) {
	var out []EventListItem
	for rows.Next() {
		var e EventListItem
		if err := rows.Scan(
			&e.EventID, &e.Timestamp, &e.Level, &e.Environment, &e.Release, &e.Handled, &e.Platform,
			&e.IssuePublicID, &e.IssueTitle, &e.IssueStatus, &e.ProjectKey, &e.ProjectName, &e.TeamName,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func eventScope(user User) (string, []any) {
	where := `
		WHERE e.organisation_id = $1`
	args := []any{user.OrganisationID}
	if user.Role != "owner" {
		where += ` AND (e.project_id IS NULL OR t.id IN (SELECT team_id FROM team_members WHERE user_id = $2 AND organisation_id = $1))`
		args = append(args, user.ID)
	}
	return where, args
}

func eventListScope(user User, query EventListQuery) (where string, args []any, err error) {
	q := strings.TrimSpace(query.Q)
	if utf8.RuneCountInString(q) > 200 {
		return "", nil, badRequest("Search must be at most 200 characters.")
	}
	where, args = eventScope(user)
	n := len(args) + 1
	keys, includeUnassigned := parseProjectFilter(query.ProjectKeys)
	if includeUnassigned && len(keys) > 0 {
		where += ` AND (e.project_id IS NULL OR p.key = ANY($` + itoa(n) + `))`
		args = append(args, keys)
		n++
	} else if includeUnassigned {
		where += ` AND e.project_id IS NULL`
	} else if len(keys) > 0 {
		where += ` AND p.key = ANY($` + itoa(n) + `)`
		args = append(args, keys)
		n++
	}
	envNames, allEnv := parseEventEnvFilter(query.Envs)
	if !allEnv {
		where += ` AND e.environment = ANY($` + itoa(n) + `)`
		args = append(args, envNames)
		n++
	}
	levels, allLevels := parseLevelFilter(query.Levels)
	if !allLevels {
		where += ` AND lower(e.level) = ANY($` + itoa(n) + `)`
		args = append(args, levels)
		n++
	}
	if q != "" {
		where += ` AND (i.public_id ILIKE $` + itoa(n) + ` ESCAPE '\' OR i.title ILIKE $` + itoa(n) + ` ESCAPE '\'`
		args = append(args, likeContains(q))
		n++
		idQ := strings.ReplaceAll(q, "-", "")
		if idQ != "" {
			where += ` OR replace(e.event_id::text, '-', '') ILIKE $` + itoa(n) + ` ESCAPE '\'`
			args = append(args, likeContains(idQ))
		}
		where += `)`
	}
	return where, args, nil
}

func parseEventSort(sort, order string) (string, error) {
	sort = strings.ToLower(strings.TrimSpace(sort))
	order = strings.ToLower(strings.TrimSpace(order))
	if sort == "" {
		sort = "timestamp"
	}
	if order == "" {
		order = "desc"
	}
	if order != "asc" && order != "desc" {
		return "", badRequest("order must be asc or desc")
	}
	dir := "ASC"
	if order == "desc" {
		dir = "DESC"
	}
	switch sort {
	case "timestamp":
		return "ORDER BY e.timestamp " + dir + ", e.received_at " + dir + ", e.id", nil
	case "level":
		return "ORDER BY e.level " + dir + " NULLS LAST, e.id", nil
	case "environment":
		return "ORDER BY e.environment " + dir + " NULLS LAST, e.id", nil
	case "title":
		return "ORDER BY LOWER(i.title) " + dir + ", e.id", nil
	case "status":
		return "ORDER BY CASE i.status WHEN 'open' THEN 0 WHEN 'muted' THEN 1 WHEN 'resolved' THEN 2 WHEN 'archived' THEN 3 ELSE 4 END " + dir + ", e.id", nil
	default:
		return "", badRequest("sort must be timestamp, level, environment, title, or status")
	}
}

func parseEventEnvFilter(raw []string) (names []string, all bool) {
	if len(raw) == 0 {
		return nil, true
	}
	seen := map[string]bool{}
	add := func(s string) {
		if seen[s] {
			return
		}
		seen[s] = true
		names = append(names, s)
	}
	for _, r := range raw {
		for _, part := range strings.Split(r, ",") {
			s := strings.TrimSpace(part)
			if s == "" {
				continue
			}
			lower := strings.ToLower(s)
			if lower == "all" {
				return nil, true
			}
			if lower == "production" || lower == "prod" {
				add("production")
				add("prod")
				continue
			}
			add(s)
		}
	}
	if len(names) == 0 {
		return nil, true
	}
	return names, false
}

func parseLevelFilter(raw []string) (levels []string, all bool) {
	if len(raw) == 0 {
		return nil, true
	}
	seen := map[string]bool{}
	for _, r := range raw {
		for _, part := range strings.Split(r, ",") {
			s := strings.ToLower(strings.TrimSpace(part))
			if s == "" {
				continue
			}
			if s == "all" {
				return nil, true
			}
			if len(s) > 32 || seen[s] {
				continue
			}
			seen[s] = true
			levels = append(levels, s)
		}
	}
	if len(levels) == 0 {
		return nil, true
	}
	return levels, false
}
