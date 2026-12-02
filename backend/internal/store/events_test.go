package store

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestListEvents(t *testing.T) {
	in := setupInstall(t)
	now := time.Now().UTC()
	knownID := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	in.ingest(eventJSON(t, map[string]any{
		"timestamp":   now.Add(-2 * time.Hour).Format(time.RFC3339Nano),
		"level":       "warning",
		"environment": "staging",
		"exception":   exceptionValues("OldError", "old"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"timestamp": now.Add(-time.Hour).Format(time.RFC3339Nano),
		"event_id":  knownID,
		"exception": exceptionValues("NewError", "new"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"timestamp": now.Format(time.RFC3339Nano),
		"exception": exceptionValues("PayError", "card"),
	}))

	payTeam, err := in.store.CreateTeam(in.ctx, in.user.OrganisationID, in.user.ID, "Payments")
	if err != nil {
		t.Fatal(err)
	}
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, payTeam.ID, "Billing", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.MoveIssue(in.ctx, in.user, "APP-3", &pay.ID); err != nil {
		t.Fatal(err)
	}

	all, err := in.store.ListEvents(in.ctx, in.user, EventListQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if all.Total != 3 || all.Page != 1 || all.PageSize != 25 || len(all.Items) != 3 {
		t.Fatalf("all: total=%d page=%d size=%d n=%d", all.Total, all.Page, all.PageSize, len(all.Items))
	}
	if all.Items[0].IssuePublicID != "PAY-1" || all.Items[1].IssuePublicID != "APP-2" || all.Items[2].IssuePublicID != "APP-1" {
		t.Fatalf("newest first: %s %s %s", all.Items[0].IssuePublicID, all.Items[1].IssuePublicID, all.Items[2].IssuePublicID)
	}
	if all.Items[0].TeamName == nil || *all.Items[0].TeamName != "Payments" || all.Items[0].ProjectKey == nil || *all.Items[0].ProjectKey != "PAY" {
		t.Fatalf("pay row: %+v", all.Items[0])
	}
	if all.Items[1].TeamName == nil || *all.Items[1].TeamName != "Engineering" || all.Items[1].Platform == nil || *all.Items[1].Platform != "python" {
		t.Fatalf("app row: %+v", all.Items[1])
	}
	if strings.Join(all.Environments, ",") != "production,staging" {
		t.Fatalf("environments: %v", all.Environments)
	}

	page := in.events(EventListQuery{Page: 2, PageSize: 1})
	if page.Total != 3 || page.Page != 2 || len(page.Items) != 1 || page.Items[0].IssuePublicID != "APP-2" {
		t.Fatalf("page 2: total=%d page=%d %+v", page.Total, page.Page, page.Items)
	}

	byProject := in.events(EventListQuery{ProjectKeys: []string{"APP"}})
	if byProject.Total != 2 || byProject.Items[0].IssuePublicID != "APP-2" {
		t.Fatalf("project APP: %+v", idsOfEvents(byProject.Items))
	}
	staging := in.events(EventListQuery{Envs: []string{"staging"}})
	if staging.Total != 1 || staging.Items[0].IssuePublicID != "APP-1" {
		t.Fatalf("staging: %+v", idsOfEvents(staging.Items))
	}
	if strings.Join(staging.Environments, ",") != "production,staging" {
		t.Fatalf("environments while filtered: %v", staging.Environments)
	}
	byLevel := in.events(EventListQuery{Sort: "level", Order: "asc"})
	if byLevel.Items[len(byLevel.Items)-1].IssuePublicID != "APP-1" {
		t.Fatalf("level asc: %v", idsOfEvents(byLevel.Items))
	}
	prod := in.events(EventListQuery{Envs: []string{"production"}})
	if prod.Total != 2 {
		t.Fatalf("production: %+v", idsOfEvents(prod.Items))
	}
	warning := in.events(EventListQuery{Levels: []string{"warning"}})
	if warning.Total != 1 || warning.Items[0].IssuePublicID != "APP-1" {
		t.Fatalf("warning: %+v", idsOfEvents(warning.Items))
	}
	byTitle := in.events(EventListQuery{Q: "newerror"})
	if byTitle.Total != 1 || byTitle.Items[0].IssuePublicID != "APP-2" {
		t.Fatalf("title: %+v", idsOfEvents(byTitle.Items))
	}
	byEvent := in.events(EventListQuery{Q: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"})
	if byEvent.Total != 1 || byEvent.Items[0].IssuePublicID != "APP-2" {
		t.Fatalf("event id: %+v", idsOfEvents(byEvent.Items))
	}
	if _, err := in.store.ListEvents(in.ctx, in.user, EventListQuery{Q: strings.Repeat("a", 201)}); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("long q: %v", err)
	}

	eng := in.invite("eng-"+testEmail(t), "member", []string{in.team("Engineering").ID})
	engList, err := in.store.ListEvents(in.ctx, eng, EventListQuery{Page: 1, PageSize: 25})
	if err != nil {
		t.Fatal(err)
	}
	if engList.Total != 2 || engList.Items[0].IssuePublicID != "APP-2" {
		t.Fatalf("engineering member: %+v", idsOfEvents(engList.Items))
	}
	if _, err := in.store.GetEvent(in.ctx, eng, all.Items[0].EventID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("hidden event: %v", err)
	}

	payMember := in.invite("pay-"+testEmail(t), "member", []string{payTeam.ID})
	payList, err := in.store.ListEvents(in.ctx, payMember, EventListQuery{Page: 1, PageSize: 25})
	if err != nil {
		t.Fatal(err)
	}
	if payList.Total != 1 || payList.Items[0].IssuePublicID != "PAY-1" {
		t.Fatalf("payments member: %+v", idsOfEvents(payList.Items))
	}
	if strings.Join(payList.Environments, ",") != "production" {
		t.Fatalf("payments environments: %v", payList.Environments)
	}

	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "PAY-1", "mute", nil); err != nil {
		t.Fatal(err)
	}
	statusAsc := in.events(EventListQuery{Sort: "status", Order: "asc"})
	if got := strings.Join(idsOfEvents(statusAsc.Items), ","); got != "APP-2,PAY-1,APP-1" {
		t.Fatalf("status asc: %s", got)
	}
	statusDesc := in.events(EventListQuery{Sort: "status", Order: "desc"})
	if got := strings.Join(idsOfEvents(statusDesc.Items), ","); got != "APP-1,PAY-1,APP-2" {
		t.Fatalf("status desc: %s", got)
	}

	moved, err := in.store.MoveIssue(in.ctx, in.user, "PAY-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if moved.PublicID != "U-1" {
		t.Fatalf("unassigned id %s", moved.PublicID)
	}
	for _, member := range []User{eng, payMember} {
		visible, err := in.store.ListEvents(in.ctx, member, EventListQuery{ProjectKeys: []string{"unassigned"}, Page: 1, PageSize: 25})
		if err != nil {
			t.Fatal(err)
		}
		if visible.Total != 1 || visible.Items[0].IssuePublicID != "U-1" || visible.Items[0].ProjectKey != nil || visible.Items[0].TeamName != nil {
			t.Fatalf("unassigned for %s: %+v", member.Email, visible.Items)
		}
		got, err := in.store.GetEvent(in.ctx, member, visible.Items[0].EventID)
		if err != nil {
			t.Fatal(err)
		}
		if got.IssuePublicID != "U-1" || got.IssueTitle == "" || got.Message == "" {
			t.Fatalf("detail %+v", got)
		}
	}
}

func (in *install) events(q EventListQuery) EventList {
	in.t.Helper()
	if q.Page == 0 && q.PageSize == 0 {
		q.Page, q.PageSize = 1, 100
	}
	got, err := in.store.ListEvents(in.ctx, in.user, q)
	if err != nil {
		in.t.Fatal(err)
	}
	return got
}

func idsOfEvents(items []EventListItem) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.IssuePublicID
	}
	return out
}
