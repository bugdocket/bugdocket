package store

import (
	"context"
	"time"
)

// Dashboard is API JSON for GET /api/dashboard org aggregates.
type Dashboard struct {
	Ingested           DashboardIngested   `json:"ingested"`
	Open               int                 `json:"open"`
	NewToday           int                 `json:"new_today"`
	Regressed          int                 `json:"regressed"`
	UnassignedProject  int                 `json:"unassigned_project"`
	UnassignedAssignee int                 `json:"unassigned_assignee"`
	Projects           []DashboardProject  `json:"projects"`
	Assignees          []DashboardAssignee `json:"assignees"`
}

// DashboardIngested is API JSON for event ingest counts in UTC calendar windows.
type DashboardIngested struct {
	Today     int `json:"today"`
	ThisWeek  int `json:"this_week"`
	ThisMonth int `json:"this_month"`
}

// DashboardProject is API JSON for one live project (or the unassigned bucket) issue status breakdown.
type DashboardProject struct {
	ID       *string `json:"id"`
	Key      *string `json:"key"`
	Name     string  `json:"name"`
	Open     int     `json:"open"`
	Muted    int     `json:"muted"`
	Resolved int     `json:"resolved"`
}

// DashboardAssignee is API JSON for one person's open issue count.
type DashboardAssignee struct {
	ID    *string `json:"id"`
	Name  string  `json:"name"`
	Email *string `json:"email"`
	Count int     `json:"count"`
}

func utcWindows(now time.Time) (today, week, month time.Time) {
	now = now.UTC()
	today = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	offset := int(now.Weekday() - time.Monday)
	if offset < 0 {
		offset += 7
	}
	week = today.AddDate(0, 0, -offset)
	month = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return today, week, month
}

func dashboardOrgScope(alias string, user User) (string, []any) {
	cond := alias + `.organisation_id = $1`
	args := []any{user.OrganisationID}
	if user.Role != "owner" {
		cond += ` AND (` + alias + `.project_id IS NULL OR ` + alias + `.project_id IN (
			SELECT p.id FROM projects p
			JOIN team_members tm ON tm.team_id = p.team_id
			WHERE tm.user_id = $2))`
		args = append(args, user.ID)
	}
	return cond, args
}

func (s *Store) Dashboard(ctx context.Context, user User) (Dashboard, error) {
	out := Dashboard{
		Projects:  []DashboardProject{},
		Assignees: []DashboardAssignee{},
	}
	today, week, month := utcWindows(time.Now())
	if err := s.dashboardQueue(ctx, user, today, &out); err != nil {
		return out, wrap("dashboard", err)
	}
	if err := s.dashboardIngest(ctx, user, today, week, month, &out); err != nil {
		return out, wrap("dashboard", err)
	}
	if err := s.dashboardProjects(ctx, user, &out); err != nil {
		return out, wrap("dashboard", err)
	}
	if err := s.dashboardAssignees(ctx, user, &out); err != nil {
		return out, wrap("dashboard", err)
	}
	return out, nil
}

func (s *Store) dashboardQueue(ctx context.Context, user User, today time.Time, out *Dashboard) error {
	cond, args := dashboardOrgScope("i", user)
	n := len(args) + 1
	args = append(args, today)
	return s.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE i.status = 'open'),
			count(*) FILTER (WHERE i.first_seen >= $`+itoa(n)+`),
			count(*) FILTER (WHERE i.last_regressed_at IS NOT NULL AND i.status = 'open'),
			count(*) FILTER (WHERE i.project_id IS NULL),
			count(*) FILTER (WHERE i.status = 'open' AND i.assignee_id IS NULL)
		FROM issues i
		WHERE `+cond, args...).Scan(
		&out.Open, &out.NewToday, &out.Regressed, &out.UnassignedProject, &out.UnassignedAssignee)
}

func (s *Store) dashboardIngest(ctx context.Context, user User, today, week, month time.Time, out *Dashboard) error {
	cond, args := dashboardOrgScope("e", user)
	n := len(args)
	args = append(args, today, week, month)
	return s.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+1)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+2)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+3)+`)
		FROM events e
		WHERE `+cond, args...).Scan(&out.Ingested.Today, &out.Ingested.ThisWeek, &out.Ingested.ThisMonth)
}

func (s *Store) dashboardProjects(ctx context.Context, user User, out *Dashboard) error {
	cond, args := dashboardOrgScope("i", user)
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.key, coalesce(p.name, 'Unassigned'),
			count(*) FILTER (WHERE i.status = 'open'),
			count(*) FILTER (WHERE i.status = 'muted'),
			count(*) FILTER (WHERE i.status = 'resolved')
		FROM issues i
		LEFT JOIN projects p ON p.id = i.project_id AND p.archived_at IS NULL
		WHERE `+cond+`
			AND (i.project_id IS NULL OR p.id IS NOT NULL)
		GROUP BY p.id, p.key, p.name
		HAVING count(*) > 0
		ORDER BY (p.id IS NULL), count(*) DESC, p.key`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var p DashboardProject
		if err := rows.Scan(&p.ID, &p.Key, &p.Name, &p.Open, &p.Muted, &p.Resolved); err != nil {
			return err
		}
		out.Projects = append(out.Projects, p)
	}
	return rows.Err()
}

func (s *Store) dashboardAssignees(ctx context.Context, user User, out *Dashboard) error {
	cond, args := dashboardOrgScope("i", user)
	rows, err := s.pool.Query(ctx, `
		SELECT i.assignee_id,
			CASE WHEN i.assignee_id IS NULL THEN 'Unassigned' ELSE coalesce(nullif(btrim(u.name), ''), u.email) END,
			u.email,
			count(*)
		FROM issues i
		LEFT JOIN users u ON u.id = i.assignee_id
		WHERE `+cond+`
			AND i.status = 'open'
		GROUP BY i.assignee_id, u.name, u.email
		HAVING count(*) > 0
		ORDER BY (i.assignee_id IS NULL), count(*) DESC, u.email`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a DashboardAssignee
		if err := rows.Scan(&a.ID, &a.Name, &a.Email, &a.Count); err != nil {
			return err
		}
		out.Assignees = append(out.Assignees, a)
	}
	return rows.Err()
}
