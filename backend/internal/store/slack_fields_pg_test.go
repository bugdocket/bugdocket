package store

import (
	"reflect"
	"testing"

	"bugdocket/internal/slack"
)

func TestSlackMessageFieldsOrgDefaultAndProjectOverride(t *testing.T) {
	in := setupInstall(t)
	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(org.SlackMessageFields, slack.DefaultMessageFields()) {
		t.Fatalf("default fields %v", org.SlackMessageFields)
	}
	token, ch := "xoxb-test", "#alerts"
	orgFields := []string{slack.FieldTeam, slack.FieldCount, "TEAM"}
	org, err = in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, org.LinearAPIKey, nil, nil, &token, &ch, false, false, false, false, false, orgFields)
	if err != nil {
		t.Fatal(err)
	}
	wantOrg := []string{slack.FieldTeam, slack.FieldCount}
	if !reflect.DeepEqual(org.SlackMessageFields, wantOrg) {
		t.Fatalf("saved org fields %v", org.SlackMessageFields)
	}
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, org.DefaultProjectID, org.LinearAPIKey, nil, nil, &token, &ch, false, false, false, false, false, []string{"stack"}); err == nil {
		t.Fatal("expected unknown field")
	}

	res, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, nil), ListenerPublic)
	if err != nil {
		t.Fatal(err)
	}
	if res.Notify == nil || !reflect.DeepEqual(res.Notify.Fields, wantOrg) {
		t.Fatalf("org notify fields %#v", res.Notify)
	}

	p := in.project("APP")
	if p.SlackMessageFields != nil {
		t.Fatalf("project should inherit, got %v", p.SlackMessageFields)
	}
	projectFields := []string{slack.FieldTitle}
	p, err = in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", p.SlackQuietEnvironments, nil, nil, nil, nil, projectFields, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.SlackMessageFields, projectFields) {
		t.Fatalf("project override %v", p.SlackMessageFields)
	}

	res, err = in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, map[string]any{
		"exception": exceptionValues("TypeError", "other boom"),
	}), ListenerPublic)
	if err != nil {
		t.Fatal(err)
	}
	if res.Notify == nil || !reflect.DeepEqual(res.Notify.Fields, projectFields) {
		t.Fatalf("project notify fields %#v", res.Notify)
	}

	p, err = in.store.UpdateProject(in.ctx, in.user.OrganisationID, p.ID, p.Name, p.TeamID, "", p.SlackQuietEnvironments, nil, nil, nil, nil, nil, "", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.SlackMessageFields != nil {
		t.Fatalf("cleared override %v", p.SlackMessageFields)
	}
}
