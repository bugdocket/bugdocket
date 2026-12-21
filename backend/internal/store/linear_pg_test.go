package store

import (
	"errors"
	"testing"
)

func TestEffectiveLinearTeamOverrideWins(t *testing.T) {
	orgID, orgName := "eng", "Engineering"
	overID, overName := "plat", "Platform"
	id, name := EffectiveLinearTeam(&orgID, &orgName, &overID, &overName)
	if id != "plat" || name != "Platform" {
		t.Fatalf("override %s %s", id, name)
	}
	id, name = EffectiveLinearTeam(&orgID, &orgName, nil, nil)
	if id != "eng" || name != "Engineering" {
		t.Fatalf("default %s %s", id, name)
	}
}

func TestLinearFileStatesAndSecondCreate(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ValueError", "boom")}))
	got := in.issue("APP-1")
	if got.LinearFile != "no_key" {
		t.Fatalf("file %s", got.LinearFile)
	}

	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	key := "lin_api_e2e"
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, &key, nil, nil, org.SlackBotToken, org.SlackChannelID, false, false, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if got = in.issue("APP-1"); got.LinearFile != "no_team" {
		t.Fatalf("file after key %s", got.LinearFile)
	}

	teamID, teamName := "eng", "Engineering"
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, &key, &teamID, &teamName, org.SlackBotToken, org.SlackChannelID, false, false, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	if got = in.issue("APP-1"); got.LinearFile != "no_mapping" {
		t.Fatalf("file after team %s", got.LinearFile)
	}

	p := in.project("APP")
	if _, err := in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", nil, nil, nil, nil, nil, nil, "checkout", "Checkout", nil); err != nil {
		t.Fatal(err)
	}
	if got = in.issue("APP-1"); got.LinearFile != "ready" {
		t.Fatalf("file ready %s", got.LinearFile)
	}

	tm := in.team("Engineering")
	if _, err := in.store.UpdateTeam(in.ctx, in.user.OrganisationID, tm.ID, tm.Name, "plat", "Platform"); err != nil {
		t.Fatal(err)
	}
	bind, err := in.store.LinearBindingFor(in.ctx, in.user.OrganisationID, tm.ID)
	if err != nil {
		t.Fatal(err)
	}
	if bind.APIKey != key || bind.TeamID != "plat" || bind.TeamName != "Platform" {
		t.Fatalf("binding %+v", bind)
	}

	if err := in.store.AttachLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "iss_1", "https://linear.app/e2e/issue/ENG-1/title"); err != nil {
		t.Fatal(err)
	}
	if err := in.store.AttachLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "iss_2", "https://linear.app/e2e/issue/ENG-2/title"); !errors.Is(err, ErrConflict) {
		t.Fatalf("second attach %v", err)
	}
	got = in.issue("APP-1")
	if got.LinearIssueURL == nil || *got.LinearIssueURL != "https://linear.app/e2e/issue/ENG-1/title" {
		t.Fatalf("url %+v", got.LinearIssueURL)
	}
}

func TestUnassignedIssueHasNoLinearAction(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ShelfError", "gone")}))
	moved, err := in.store.MoveIssue(in.ctx, in.user, "APP-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if moved.ProjectID != nil {
		t.Fatalf("still on a project %v", moved.ProjectID)
	}
	if moved.LinearFile != "unassigned" {
		t.Fatalf("file %s", moved.LinearFile)
	}
}

func TestLinearClaimBlocksASecondCreate(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ValueError", "boom")}))
	got := in.issue("APP-1")
	if err := in.store.ClaimLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "pending:1"); err != nil {
		t.Fatal(err)
	}
	if got = in.issue("APP-1"); got.LinearFile != "pending" {
		t.Fatalf("file %s", got.LinearFile)
	}
	if err := in.store.ClaimLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "pending:2"); !errors.Is(err, ErrConflict) {
		t.Fatalf("second claim %v", err)
	}
	if err := in.store.ReleaseLinearClaim(in.ctx, in.user.OrganisationID, got.ID, "pending:1"); err != nil {
		t.Fatal(err)
	}
	if got = in.issue("APP-1"); got.LinearFile == "pending" {
		t.Fatal("claim was not released")
	}
	if err := in.store.ClaimLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "pending:3"); err != nil {
		t.Fatal(err)
	}
	if err := in.store.CompleteLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "pending:3", "iss_1", "https://linear.app/e2e/issue/ENG-1/title"); err != nil {
		t.Fatal(err)
	}
	if err := in.store.ClaimLinearIssue(in.ctx, in.user.OrganisationID, got.ID, "pending:4"); !errors.Is(err, ErrConflict) {
		t.Fatalf("claim after link %v", err)
	}
	got = in.issue("APP-1")
	if got.LinearIssueURL == nil || *got.LinearIssueURL != "https://linear.app/e2e/issue/ENG-1/title" || got.LinearFile == "pending" {
		t.Fatalf("linked %+v file %s", got.LinearIssueURL, got.LinearFile)
	}
}
