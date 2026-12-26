package store

import (
	"encoding/json"
	"testing"
	"time"
)

func TestApplyLinearInboundOwnerAndDone(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ValueError", "boom")}))
	got := in.issue("APP-1")
	if err := in.store.AttachLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "iss_1", "https://linear.app/e2e/issue/ENG-1/title"); err != nil {
		t.Fatal(err)
	}
	jane := in.invite("jane@example.com", "member", []string{in.team("Engineering").ID})

	sync, err := in.store.LinearSyncForLinearID(in.ctx, in.user.OrganisationID, "iss_1")
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.ApplyLinearInbound(in.ctx, sync, true, "jane@example.com", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	got = in.issue("APP-1")
	if got.Status != "resolved" {
		t.Fatalf("status %s", got.Status)
	}
	if got.AssigneeID == nil || *got.AssigneeID != jane.ID {
		t.Fatalf("assignee %+v", got.AssigneeID)
	}

	sync, err = in.store.LinearSyncForPublicID(in.ctx, in.user.OrganisationID, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.ApplyLinearInbound(in.ctx, sync, false, "nobody@example.com", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	got = in.issue("APP-1")
	if got.Status != "open" {
		t.Fatalf("reopen %s", got.Status)
	}
	if got.AssigneeID == nil || *got.AssigneeID != jane.ID {
		t.Fatal("unmatched Linear email changed the assignee")
	}

	sync, err = in.store.LinearSyncForPublicID(in.ctx, in.user.OrganisationID, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.ApplyLinearInbound(in.ctx, sync, false, "", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	got = in.issue("APP-1")
	if got.AssigneeID != nil {
		t.Fatalf("unassign %+v", got.AssigneeID)
	}

	hist, err := in.store.GetIssueHistory(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	var sawResolved, sawAssigned bool
	for _, h := range hist {
		if h.ActorEmail != nil {
			continue
		}
		var detail map[string]any
		_ = json.Unmarshal(h.Detail, &detail)
		if detail["source"] != "linear" {
			continue
		}
		if h.Kind == "resolved" {
			sawResolved = true
		}
		if h.Kind == "assigned" {
			sawAssigned = true
		}
	}
	if !sawResolved || !sawAssigned {
		t.Fatalf("history %+v", hist)
	}
}

func TestLinearInboundResolvesMutedIssue(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ValueError", "boom")}))
	got := in.issue("APP-1")
	if err := in.store.AttachLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "iss_1", "https://linear.app/e2e/issue/ENG-1/title"); err != nil {
		t.Fatal(err)
	}
	muted := "muted"
	if _, _, err := in.store.PatchIssue(in.ctx, in.user, "APP-1", IssuePatch{Status: &muted}); err != nil {
		t.Fatal(err)
	}
	sync, err := in.store.LinearSyncForPublicID(in.ctx, in.user.OrganisationID, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if sync.Status != "muted" {
		t.Fatalf("muted %s", sync.Status)
	}
	if err := in.store.ApplyLinearInbound(in.ctx, sync, true, "", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	got = in.issue("APP-1")
	if got.Status != "resolved" {
		t.Fatalf("status %s", got.Status)
	}
}

func TestPersonByEmailMatchesTeamMember(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ValueError", "boom")}))
	jane := in.invite("jane@example.com", "member", []string{in.team("Engineering").ID})
	got := in.issue("APP-1")
	person, err := in.store.PersonByEmail(in.ctx, in.user.OrganisationID, got.ProjectID, "JANE@example.com")
	if err != nil || person == nil || person.ID != jane.ID {
		t.Fatalf("match %+v %v", person, err)
	}
	person, err = in.store.PersonByEmail(in.ctx, in.user.OrganisationID, got.ProjectID, "nobody@example.com")
	if err != nil || person != nil {
		t.Fatalf("miss %+v %v", person, err)
	}
}
