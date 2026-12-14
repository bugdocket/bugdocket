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

const ingestDailyDays = 30

// DashboardIngested is API JSON for event ingest counts in UTC calendar windows.
type DashboardIngested struct {
	Today         int           `json:"today"`
	TodayPrev     int           `json:"today_prev"`
	ThisWeek      int           `json:"this_week"`
	ThisWeekPrev  int           `json:"this_week_prev"`
	ThisMonth     int           `json:"this_month"`
	ThisMonthPrev int           `json:"this_month_prev"`
	Daily         []TrendBucket `json:"daily"`
}

// DashboardProject is API JSON for one live project (or the unassigned bucket) issue status breakdown.
type DashboardProject struct {
	ID       *string `json:"id"`
	Key      *string `json:"key"`
	Name     string  `json:"name"`
	Open     int     `json:"open"`
	Muted    int     `json:"muted"`
	Resolved int     `json:"resolved"`
	Archived int     `json:"archived"`
}

// DashboardAssignee is API JSON for one person's open issue count.
type DashboardAssignee struct {
	ID        *string  `json:"id"`
	Name      string   `json:"name"`
	Email     *string  `json:"email"`
	HasAvatar bool     `json:"has_avatar"`
	Teams     []string `json:"teams"`
	Count     int      `json:"count"`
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

type ingestWindows struct {
	today, week, month           time.Time
	prevDayStart, prevDayEnd     time.Time
	prevWeekStart, prevWeekEnd   time.Time
	prevMonthStart, prevMonthEnd time.Time
}

func ingestWindowsAt(now time.Time) ingestWindows {
	now = now.UTC()
	today, week, month := utcWindows(now)
	prevDay := today.AddDate(0, 0, -1)
	prevWeek := week.AddDate(0, 0, -7)
	prevMonth := month.AddDate(0, -1, 0)
	return ingestWindows{
		today: today, week: week, month: month,
		prevDayStart: prevDay, prevDayEnd: prevDay.Add(now.Sub(today)),
		prevWeekStart: prevWeek, prevWeekEnd: prevWeek.Add(now.Sub(week)),
		prevMonthStart: prevMonth, prevMonthEnd: prevMonth.Add(now.Sub(month)),
	}
}

func dashboardOrgScope(alias string, user User) (string, []any) {
	cond := alias + `.organisation_id = $1`
	args := []any{user.OrganisationID}
	if user.Role != "owner" {
		cond += ` AND (` + alias + `.project_id IS NULL OR ` + alias + `.project_id IN (
			SELECT p.id FROM projects p
			JOIN team_members tm ON tm.team_id = p.team_id
			WHERE tm.user_id = $2 AND tm.organisation_id = $1))`
		args = append(args, user.ID)
	}
	return cond, args
}

func ingestDailyStart(now time.Time) time.Time {
	today, _, _ := utcWindows(now)
	return today.AddDate(0, 0, -(ingestDailyDays - 1))
}

func fillDailyBuckets(start time.Time, days int, byDay map[string]int) []TrendBucket {
	out := make([]TrendBucket, 0, days)
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		out = append(out, TrendBucket{Date: d, Count: byDay[d]})
	}
	return out
}

func (s *Store) Dashboard(ctx context.Context, user User) (Dashboard, error) {
	out := Dashboard{
		Projects:  []DashboardProject{},
		Assignees: []DashboardAssignee{},
	}
	out.Ingested.Daily = []TrendBucket{}
	now := time.Now().UTC()
	today, _, _ := utcWindows(now)
	if err := s.dashboardQueue(ctx, user, today, &out); err != nil {
		return out, wrap("dashboard", err)
	}
	if err := s.dashboardIngest(ctx, user, ingestWindowsAt(now), &out); err != nil {
		return out, wrap("dashboard", err)
	}
	if err := s.dashboardIngestDaily(ctx, user, ingestDailyStart(now), &out); err != nil {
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

func (s *Store) dashboardIngest(ctx context.Context, user User, w ingestWindows, out *Dashboard) error {
	cond, args := dashboardOrgScope("e", user)
	n := len(args)
	args = append(args,
		w.today, w.week, w.month,
		w.prevDayStart, w.prevDayEnd,
		w.prevWeekStart, w.prevWeekEnd,
		w.prevMonthStart, w.prevMonthEnd,
	)
	// The oldest counter starts at the previous month. Bounding the scan there
	// lets events_org_received_idx stop, instead of reading every event.
	return s.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+1)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+4)+` AND e.received_at < $`+itoa(n+5)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+2)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+6)+` AND e.received_at < $`+itoa(n+7)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+3)+`),
			count(*) FILTER (WHERE e.received_at >= $`+itoa(n+8)+` AND e.received_at < $`+itoa(n+9)+`)
		FROM events e
		WHERE `+cond+`
			AND e.received_at >= $`+itoa(n+8), args...).Scan(
		&out.Ingested.Today, &out.Ingested.TodayPrev,
		&out.Ingested.ThisWeek, &out.Ingested.ThisWeekPrev,
		&out.Ingested.ThisMonth, &out.Ingested.ThisMonthPrev,
	)
}

func (s *Store) dashboardIngestDaily(ctx context.Context, user User, start time.Time, out *Dashboard) error {
	cond, args := dashboardOrgScope("e", user)
	n := len(args) + 1
	args = append(args, start)
	rows, err := s.pool.Query(ctx, `
		SELECT (e.received_at AT TIME ZONE 'UTC')::date::text, count(*)::int
		FROM events e
		WHERE `+cond+`
			AND e.received_at >= $`+itoa(n)+`
		GROUP BY 1`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	byDay := map[string]int{}
	for rows.Next() {
		var day string
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return err
		}
		byDay[day] = count
	}
	if err := rows.Err(); err != nil {
		return err
	}
	out.Ingested.Daily = fillDailyBuckets(start, ingestDailyDays, byDay)
	return nil
}

func (s *Store) dashboardProjects(ctx context.Context, user User, out *Dashboard) error {
	cond, args := dashboardOrgScope("i", user)
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.key, coalesce(p.name, 'Unassigned'),
			count(*) FILTER (WHERE i.status = 'open'),
			count(*) FILTER (WHERE i.status = 'muted'),
			count(*) FILTER (WHERE i.status = 'resolved'),
			count(*) FILTER (WHERE i.status = 'archived')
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
		if err := rows.Scan(&p.ID, &p.Key, &p.Name, &p.Open, &p.Muted, &p.Resolved, &p.Archived); err != nil {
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
			coalesce(bool_or(u.avatar IS NOT NULL), false),
			coalesce(tn.names, '{}'),
			count(*)
		FROM issues i
		LEFT JOIN users u ON u.id = i.assignee_id
		LEFT JOIN LATERAL (
			SELECT array_agg(t.name ORDER BY t.name) AS names
			FROM team_members tm
			JOIN teams t ON t.id = tm.team_id AND t.archived_at IS NULL
			WHERE tm.user_id = i.assignee_id AND tm.organisation_id = i.organisation_id
		) tn ON true
		WHERE `+cond+`
			AND i.status = 'open'
		GROUP BY i.assignee_id, u.name, u.email, tn.names
		HAVING count(*) > 0
		ORDER BY (i.assignee_id IS NULL), count(*) DESC, u.email`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a DashboardAssignee
		if err := rows.Scan(&a.ID, &a.Name, &a.Email, &a.HasAvatar, &a.Teams, &a.Count); err != nil {
			return err
		}
		if a.Teams == nil {
			a.Teams = []string{}
		}
		out.Assignees = append(out.Assignees, a)
	}
	return rows.Err()
}
