package store

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestCompleteSetupRejectsBadProjectKey(t *testing.T) {
	s := isolatedStore(t)
	ctx := context.Background()
	_, password, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := s.Login(ctx, AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"A", "APP-1", "PAYMENTS"} {
		_, _, err := s.CompleteSetup(ctx, user, SetupInput{
			Name: "Nick", Password: "password12", OrgName: "Acme",
			TeamName: "Engineering", ProjectName: "App", ProjectKey: key,
		}, "http://127.0.0.1:8080")
		if err == nil || !strings.Contains(err.Error(), "Key must be 2–6 characters, starting with A–Z, then A–Z or 0–9. Example: APP.") {
			t.Fatalf("key %s: %v", key, err)
		}
	}
}

func TestCompleteSetupRejectsLongPassword(t *testing.T) {
	s := isolatedStore(t)
	ctx := context.Background()
	_, password, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := s.Login(ctx, AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = s.CompleteSetup(ctx, user, SetupInput{
		Name: "Nick", Password: strings.Repeat("a", 73), OrgName: "Acme",
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "http://127.0.0.1:8080")
	if err == nil || !strings.Contains(err.Error(), "Password must be at most 72 characters.") {
		t.Fatalf("long password: %v", err)
	}
}

func TestUpdateMeRejectsEmptyNameAndLongPassword(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, "  ", in.user.Email, "", "", ""); err == nil || !strings.Contains(err.Error(), "Enter a name.") {
		t.Fatalf("empty name: %v", err)
	}
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, in.user.Name, in.user.Email, "password12", strings.Repeat("b", 73), ""); err == nil || !strings.Contains(err.Error(), "Password must be at most 72 characters.") {
		t.Fatalf("long password: %v", err)
	}
}

func TestEmailChangeRevokesOtherAccess(t *testing.T) {
	in := setupInstall(t)
	_, keep, err := in.store.Login(in.ctx, AdminEmail, "password12")
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := in.store.Login(in.ctx, AdminEmail, "password12")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := in.store.CreateAPIToken(in.ctx, in.user.ID, in.user.OrganisationID, "mcp", "password12")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, "Owner", in.user.Email, "", "", keep); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UserBySession(in.ctx, other); err != nil {
		t.Fatal("name-only change revoked another session")
	}
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, "Owner", "owner@example.com", "password12", "", keep); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UserBySession(in.ctx, keep); err != nil {
		t.Fatalf("current session: %v", err)
	}
	if _, err := in.store.UserBySession(in.ctx, other); err == nil {
		t.Fatal("other session still valid")
	}
	if _, err := in.store.UserByAPIToken(in.ctx, tok.Token); err == nil {
		t.Fatal("api token still valid")
	}
}

func TestInviteAndMemberTeams(t *testing.T) {
	in := setupInstall(t)
	team := in.team("Engineering")
	if _, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, "none@example.com", "member", nil); err == nil || !strings.Contains(err.Error(), "Choose at least one team for this member.") {
		t.Fatalf("member no teams: %v", err)
	}
	if _, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, "missing@example.com", "member", []string{"00000000-0000-0000-0000-000000000001"}); err == nil || !strings.Contains(err.Error(), "That team is missing or archived. Choose a live team.") {
		t.Fatalf("missing team: %v", err)
	}
	temp, err := in.store.CreateTeam(in.ctx, in.user.OrganisationID, in.user.ID, "Temp")
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.ArchiveTeam(in.ctx, in.user.OrganisationID, temp.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, "arch@example.com", "member", []string{temp.ID}); err == nil || !strings.Contains(err.Error(), "That team is missing or archived. Choose a live team.") {
		t.Fatalf("archived team: %v", err)
	}
	if _, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, "owner2@example.com", "owner", nil); err != nil {
		t.Fatalf("owner invite: %v", err)
	}
	member := in.invite("mem@example.com", "member", []string{team.ID})
	empty := []string{}
	if _, err := in.store.UpdateUser(in.ctx, in.user.OrganisationID, member.ID, nil, nil, &empty); err == nil || !strings.Contains(err.Error(), "Choose at least one team for this member.") {
		t.Fatalf("clear member teams: %v", err)
	}
	got, err := in.store.GetUser(in.ctx, in.user.OrganisationID, member.ID)
	if err != nil || len(got.TeamIDs) != 1 {
		t.Fatalf("membership changed: %+v %v", got, err)
	}
}

func TestAcceptInviteRejectsLongPassword(t *testing.T) {
	in := setupInstall(t)
	inv, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, "long@example.com", "member", []string{in.team("Engineering").ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := in.store.AcceptInvite(in.ctx, inv.Token, strings.Repeat("c", 73)); err == nil || !strings.Contains(err.Error(), "Password must be at most 72 characters.") {
		t.Fatalf("long invite password: %v", err)
	}
}

func TestIngestArchivedKeyAndAuthOrder(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, "wrong", []byte(`{"message":""}`), ListenerPublic); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("unauthenticated non-error: %v", err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, []byte(`{"message":""}`), ListenerPublic); err != nil {
		t.Fatalf("authenticated non-error: %v", err)
	}
	if issues := in.list("open", "", nil, nil); len(issues) != 0 {
		t.Fatalf("non-error stored %d", len(issues))
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, []byte(`{`), ListenerPublic); err == nil || !strings.Contains(err.Error(), "The event payload is not valid JSON.") {
		t.Fatalf("bad json: %v", err)
	}
	if _, err := in.store.CreateIngestKey(in.ctx, in.user.OrganisationID, "Spare", ReachExternal, "http://127.0.0.1:8080", ""); err != nil {
		t.Fatal(err)
	}
	keys, err := in.store.ListIngestKeys(in.ctx, in.user.OrganisationID, "http://127.0.0.1:8080", "")
	if err != nil || len(keys) < 2 {
		t.Fatalf("keys: %+v %v", keys, err)
	}
	var archiveID string
	for _, k := range keys {
		if k.DSNID == in.dsnID {
			archiveID = k.ID
		}
	}
	if err := in.store.ArchiveIngestKey(in.ctx, in.user.OrganisationID, archiveID); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, nil), ListenerPublic); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("archived key: %v", err)
	}
}

func TestArchiveLastIngestKeyRejected(t *testing.T) {
	in := setupInstall(t)
	keys, err := in.store.ListIngestKeys(in.ctx, in.user.OrganisationID, "http://127.0.0.1:8080", "")
	if err != nil || len(keys) != 1 {
		t.Fatalf("keys: %+v %v", keys, err)
	}
	if err := in.store.ArchiveIngestKey(in.ctx, in.user.OrganisationID, keys[0].ID); err == nil || !strings.Contains(err.Error(), "keep at least one live ingest key") {
		t.Fatalf("last key: %v", err)
	}
}

func TestSearchLengthMessage(t *testing.T) {
	in := setupInstall(t)
	_, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{Q: strings.Repeat("a", 201), Page: 1, PageSize: 25})
	if err == nil || !strings.Contains(err.Error(), "Search must be at most 200 characters.") {
		t.Fatalf("search: %v", err)
	}
}
