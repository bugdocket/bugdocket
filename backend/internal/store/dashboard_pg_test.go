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

	today, week, month := utcWindows(time.Now())
	// APP-1 stays at ingest time, inside today, this week, and this month.
	// APP-2 is an hour before today. APP-3 is an hour before the week, so it is
	// also before today. Either can still fall inside a wider window.
	beforeToday := today.Add(-time.Hour)
	beforeWeek := week.Add(-time.Hour)
	for _, move := range []struct {
		publicID string
		at       time.Time
	}{
		{"APP-2", beforeToday},
		{"APP-3", beforeWeek},
	} {
		if _, err := in.store.pool.Exec(in.ctx, `
			UPDATE events SET received_at = $1
			WHERE organisation_id = $2 AND issue_id = (
				SELECT id FROM issues WHERE organisation_id = $2 AND public_id = $3
			)`, move.at, in.user.OrganisationID, move.publicID); err != nil {
			t.Fatal(err)
		}
	}

	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	wantWeek, wantMonth := 1, 1
	if !beforeToday.Before(week) {
		wantWeek++
	}
	if !beforeToday.Before(month) {
		wantMonth++
	}
	if !beforeWeek.Before(month) {
		wantMonth++
	}
	if got.Ingested.Today != 1 || got.Ingested.ThisWeek != wantWeek || got.Ingested.ThisMonth != wantMonth {
		t.Fatalf("today %d week %d (want %d) month %d (want %d)", got.Ingested.Today, got.Ingested.ThisWeek, wantWeek, got.Ingested.ThisMonth, wantMonth)
	}
}

func TestDashboardIngestPreviousElapsed(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "slow")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("AuthError", "denied")}))

	w := ingestWindowsAt(time.Now().UTC())
	midPrevDay := w.prevDayStart.Add(w.prevDayEnd.Sub(w.prevDayStart) / 2)
	afterPrevDay := w.prevDayEnd.Add(time.Hour)
	if _, err := in.store.pool.Exec(in.ctx, `
		UPDATE events SET received_at = $1
		WHERE organisation_id = $2 AND issue_id = (
			SELECT id FROM issues WHERE organisation_id = $2 AND public_id = 'APP-2'
		)`, midPrevDay, in.user.OrganisationID); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.pool.Exec(in.ctx, `
		UPDATE events SET received_at = $1
		WHERE organisation_id = $2 AND issue_id = (
			SELECT id FROM issues WHERE organisation_id = $2 AND public_id = 'APP-3'
		)`, afterPrevDay, in.user.OrganisationID); err != nil {
		t.Fatal(err)
	}

	got, err := in.store.Dashboard(in.ctx, in.user)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ingested.Today != 1 {
		t.Fatalf("today %d", got.Ingested.Today)
	}
	if got.Ingested.TodayPrev != 1 {
		t.Fatalf("today prev %d", got.Ingested.TodayPrev)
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
