package store

import (
	"testing"
	"time"
)

func TestDashboardEmpty(t *testing.T) {
	in := setupInstall(t)
	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	if got.Open != 0 || got.NewToday != 0 || got.Regressed != 0 || got.UnassignedProject != 0 || got.UnassignedAssignee != 0 {
		t.Fatalf("queue %+v", got)
	}
	if got.Ingested.Today != 0 || got.Ingested.ThisWeek != 0 || got.Ingested.ThisMonth != 0 {
		t.Fatalf("ingested %+v", got.Ingested)
	}
	if len(got.Ingested.Daily) != ingestDailyDays {
		t.Fatalf("daily len %d", len(got.Ingested.Daily))
	}
	for _, d := range got.Ingested.Daily {
		if d.Count != 0 {
			t.Fatalf("daily %+v", d)
		}
	}
	if got.Projects == nil || len(got.Projects) != 0 {
		t.Fatalf("projects %#v", got.Projects)
	}
	if got.Assignees == nil || len(got.Assignees) != 0 {
		t.Fatalf("assignees %#v", got.Assignees)
	}
}

func TestDashboardAggregates(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "slow")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("AuthError", "denied")}))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-2", "mute", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.MoveIssue(in.ctx, in.user, "APP-2", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := in.store.AssignIssue(in.ctx, in.user, "APP-1", &in.user.ID); err != nil {
		t.Fatal(err)
	}

	payTeam, err := in.store.CreateTeam(in.ctx, in.user.OrganisationID, in.user.ID, "Payments")
	if err != nil {
		t.Fatal(err)
	}
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, payTeam.ID, "Billing", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("CardError", "declined")}))
	if _, err := in.store.MoveIssue(in.ctx, in.user, "APP-4", &pay.ID); err != nil {
		t.Fatal(err)
	}

	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	if got.Open != 3 {
		t.Fatalf("open %d", got.Open)
	}
	if got.NewToday != 4 {
		t.Fatalf("new today %d", got.NewToday)
	}
	if got.Regressed != 1 {
		t.Fatalf("regressed %d", got.Regressed)
	}
	if got.UnassignedProject != 1 {
		t.Fatalf("unassigned project %d", got.UnassignedProject)
	}
	if got.UnassignedAssignee != 2 {
		t.Fatalf("unassigned assignee %d", got.UnassignedAssignee)
	}
	if got.Ingested.Today != 5 || got.Ingested.ThisWeek < got.Ingested.Today || got.Ingested.ThisMonth < got.Ingested.ThisWeek {
		t.Fatalf("ingested %+v", got.Ingested)
	}
	if len(got.Ingested.Daily) != ingestDailyDays {
		t.Fatalf("daily len %d", len(got.Ingested.Daily))
	}
	if last := got.Ingested.Daily[len(got.Ingested.Daily)-1]; last.Count != got.Ingested.Today {
		t.Fatalf("daily today %+v ingested %d", last, got.Ingested.Today)
	}

	byKey := map[string]DashboardProject{}
	var unassignedProj *DashboardProject
	for i, p := range got.Projects {
		if p.Key == nil {
			unassignedProj = &got.Projects[i]
			continue
		}
		byKey[*p.Key] = p
	}
	if unassignedProj == nil || unassignedProj.Muted != 1 || unassignedProj.Open != 0 {
		t.Fatalf("unassigned project row %+v", unassignedProj)
	}
	if got.Projects[len(got.Projects)-1].Key != nil {
		t.Fatalf("unassigned should be last %+v", got.Projects)
	}
	app := byKey["APP"]
	if app.Open != 2 || app.Resolved != 0 || app.Muted != 0 {
		t.Fatalf("APP %+v", app)
	}
	billing := byKey["PAY"]
	if billing.Open != 1 || billing.Name != "Billing" {
		t.Fatalf("PAY %+v", billing)
	}

	if len(got.Assignees) != 2 {
		t.Fatalf("assignees %d", len(got.Assignees))
	}
	last := got.Assignees[len(got.Assignees)-1]
	if last.ID != nil || last.Name != "Unassigned" || last.Count != 2 {
		t.Fatalf("unassigned people %+v", last)
	}
	mine := got.Assignees[0]
	if mine.ID == nil || *mine.ID != in.user.ID || mine.Count != 1 || mine.HasAvatar {
		t.Fatalf("owner assignee %+v", mine)
	}
	if len(mine.Teams) != 2 || mine.Teams[0] != "Engineering" || mine.Teams[1] != "Payments" {
		t.Fatalf("owner teams %#v", mine.Teams)
	}
	if last.Teams == nil || len(last.Teams) != 0 {
		t.Fatalf("unassigned teams %#v", last.Teams)
	}

	member := in.invite(testEmail(t)+".m", "member", []string{payTeam.ID})
	memberDash, err := in.store.Dashboard(in.ctx, member)
	if err != nil {
		t.Fatal(err)
	}
	if memberDash.Open != 1 {
		t.Fatalf("member open %d", memberDash.Open)
	}
	if memberDash.UnassignedProject != 1 {
		t.Fatalf("member unassigned project %d", memberDash.UnassignedProject)
	}
	if memberDash.UnassignedAssignee != 1 {
		t.Fatalf("member unassigned assignee %d", memberDash.UnassignedAssignee)
	}
	for _, p := range memberDash.Projects {
		if p.Key != nil && *p.Key == "APP" {
			t.Fatalf("member should not see APP %+v", memberDash.Projects)
		}
	}
	if memberDash.Ingested.Today >= got.Ingested.Today {
		t.Fatalf("member ingest %d should be less than owner %d", memberDash.Ingested.Today, got.Ingested.Today)
	}
}

func TestDashboardIngestWindows(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "slow")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("AuthError", "denied")}))

	now := time.Now().UTC()
	inAll, inNone, inSome := ingestWindowSamples(now)
	setEventReceivedAt(t, in, "APP-1", inAll)
	setEventReceivedAt(t, in, "APP-2", inNone)
	setEventReceivedAt(t, in, "APP-3", inSome)

	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	today, week, month := utcWindows(now)
	wantToday, wantWeek, wantMonth := 0, 0, 0
	for _, at := range []time.Time{inAll, inNone, inSome} {
		if !at.Before(today) {
			wantToday++
		}
		if !at.Before(week) {
			wantWeek++
		}
		if !at.Before(month) {
			wantMonth++
		}
	}
	if got.Ingested.Today != wantToday || got.Ingested.ThisWeek != wantWeek || got.Ingested.ThisMonth != wantMonth {
		t.Fatalf("windows %+v want today %d week %d month %d", got.Ingested, wantToday, wantWeek, wantMonth)
	}
}

func TestIngestWindowSamples(t *testing.T) {
	t.Parallel()
	cases := []struct {
		now                string
		today, week, month int
	}{
		{"2026-11-30T22:20:00Z", 1, 1, 2},
		{"2026-12-01T16:30:00Z", 1, 2, 1},
		{"2026-12-02T15:44:00Z", 1, 2, 2},
		{"2026-12-07T12:00:00Z", 1, 1, 2},
		{"2026-12-08T12:00:00Z", 1, 2, 2},
		{"2026-06-01T09:00:00Z", 2, 2, 2},
	}
	for _, tc := range cases {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatal(err)
		}
		inAll, inNone, inSome := ingestWindowSamples(now)
		today, week, month := utcWindows(now)
		gotToday, gotWeek, gotMonth := 0, 0, 0
		for _, at := range []time.Time{inAll, inNone, inSome} {
			if !at.Before(today) {
				gotToday++
			}
			if !at.Before(week) {
				gotWeek++
			}
			if !at.Before(month) {
				gotMonth++
			}
		}
		if gotToday != tc.today || gotWeek != tc.week || gotMonth != tc.month {
			t.Fatalf("%s: got today %d week %d month %d, want %d %d %d (all %s none %s some %s)",
				tc.now, gotToday, gotWeek, gotMonth, tc.today, tc.week, tc.month, inAll, inNone, inSome)
		}
		if inNone.Before(week) && inNone.Before(month) && inNone.Before(today) {
			continue
		}
		t.Fatalf("%s: event outside the windows is still inside %s", tc.now, inNone)
	}
}

// ingestWindowSamples picks three received_at values from now's dashboard windows.
// The first is inside today, this week, and this month. The second is outside all three.
// The third is inside an older window and outside a newer one whenever those starts differ.
func ingestWindowSamples(now time.Time) (inAll, inNone, inSome time.Time) {
	now = now.UTC()
	today, week, month := utcWindows(now)
	inAll = now
	earliest := week
	if month.Before(earliest) {
		earliest = month
	}
	inNone = earliest.Add(-time.Hour)
	inside := week
	if month.After(inside) {
		inside = month
	}
	switch {
	case inside.Before(today):
		inSome = inside
	case month.Before(week):
		inSome = month
	case week.Before(month):
		inSome = week
	default:
		inSome = now
	}
	return inAll, inNone, inSome
}

func TestDashboardIngestPreviousElapsed(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "slow")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("AuthError", "denied")}))

	now := time.Now().UTC()
	inPrev, afterPrev, prevCounts := previousDaySamples(now)
	setEventReceivedAt(t, in, "APP-1", now)
	setEventReceivedAt(t, in, "APP-2", inPrev)
	setEventReceivedAt(t, in, "APP-3", afterPrev)

	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ingested.Today != 1 {
		t.Fatalf("today %d", got.Ingested.Today)
	}
	wantPrev := 0
	if prevCounts {
		wantPrev = 1
	}
	if got.Ingested.TodayPrev != wantPrev {
		t.Fatalf("today prev %d want %d", got.Ingested.TodayPrev, wantPrev)
	}
}

func TestPreviousDaySamples(t *testing.T) {
	t.Parallel()
	for _, clock := range []string{"00:00:00Z", "00:30:00Z", "16:30:00Z", "23:30:00Z"} {
		now, err := time.Parse(time.RFC3339, "2026-12-02T"+clock)
		if err != nil {
			t.Fatal(err)
		}
		inPrev, afterPrev, prevCounts := previousDaySamples(now)
		w := ingestWindowsAt(now)
		if !afterPrev.Before(w.today) {
			t.Fatalf("%s: %s is not before today %s", clock, afterPrev, w.today)
		}
		inWindow := !inPrev.Before(w.prevDayStart) && inPrev.Before(w.prevDayEnd)
		if inWindow != prevCounts {
			t.Fatalf("%s: previous count %v for %s", clock, prevCounts, inPrev)
		}
		afterInWindow := !afterPrev.Before(w.prevDayStart) && afterPrev.Before(w.prevDayEnd)
		if afterInWindow {
			t.Fatalf("%s: boundary %s counted in %s..%s", clock, afterPrev, w.prevDayStart, w.prevDayEnd)
		}
	}
}

// previousDaySamples returns an instant inside yesterday's elapsed window when that
// window is non-empty, and the last microsecond of yesterday. That instant stays
// outside the elapsed window as the clock moves, including in the last hour of the day.
func previousDaySamples(now time.Time) (inPrev, afterPrev time.Time, prevCounts bool) {
	w := ingestWindowsAt(now.UTC())
	if w.prevDayEnd.After(w.prevDayStart) {
		inPrev = w.prevDayStart.Add(w.prevDayEnd.Sub(w.prevDayStart) / 2)
		prevCounts = true
	} else {
		inPrev = w.prevDayStart.Add(-time.Hour)
	}
	afterPrev = w.today.Add(-time.Microsecond)
	return inPrev, afterPrev, prevCounts
}

func setEventReceivedAt(t *testing.T, in *install, publicID string, at time.Time) {
	t.Helper()
	tag, err := in.store.pool.Exec(in.ctx, `
		UPDATE events SET received_at = $1
		WHERE organisation_id = $2 AND issue_id = (
			SELECT id FROM issues WHERE organisation_id = $2 AND public_id = $3
		)`, at, in.user.OrganisationID, publicID)
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("%s: updated %d events", publicID, tag.RowsAffected())
	}
}

func TestDashboardNewTodayUsesFirstSeen(t *testing.T) {
	in := setupInstall(t)
	old := time.Now().UTC().Add(-48 * time.Hour).Format(time.RFC3339Nano)
	in.ingest(eventJSON(t, map[string]any{"timestamp": old}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "slow")}))
	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	if got.NewToday != 1 {
		t.Fatalf("new today %d", got.NewToday)
	}
	if got.Open != 2 {
		t.Fatalf("open %d", got.Open)
	}
}

func TestDashboardIngestDaily(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "slow")}))
	start := ingestDailyStart(time.Now().UTC())
	if _, err := in.store.pool.Exec(in.ctx, `
		UPDATE events SET received_at = $1
		WHERE organisation_id = $2 AND issue_id = (
			SELECT id FROM issues WHERE organisation_id = $2 AND public_id = 'APP-2'
		)`, start.Add(time.Hour), in.user.OrganisationID); err != nil {
		t.Fatal(err)
	}
	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Ingested.Daily) != ingestDailyDays {
		t.Fatalf("daily len %d", len(got.Ingested.Daily))
	}
	if got.Ingested.Daily[0].Date != start.Format("2006-01-02") || got.Ingested.Daily[0].Count != 1 {
		t.Fatalf("first %+v", got.Ingested.Daily[0])
	}
	last := got.Ingested.Daily[len(got.Ingested.Daily)-1]
	if last.Count != 1 {
		t.Fatalf("last %+v", last)
	}
	sum := 0
	for _, d := range got.Ingested.Daily {
		sum += d.Count
	}
	if sum != 2 {
		t.Fatalf("sum %d", sum)
	}
}
