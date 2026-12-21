package store

import "testing"

func TestStatusHistoryKindAndNoop(t *testing.T) {
	t.Parallel()
	kind, err := statusHistoryKind("resolve")
	if err != nil || kind != "resolved" {
		t.Fatalf("%s %v", kind, err)
	}
	if _, err := statusHistoryKind("nope"); err == nil {
		t.Fatal("unknown action")
	}
	if !statusActionNoop("resolved", "resolve") || !statusActionNoop("open", "unmute") {
		t.Fatal("expected noop")
	}
	if statusActionNoop("open", "resolve") || statusActionNoop("muted", "unmute") {
		t.Fatal("expected change")
	}
	if _, ok := slackKindForStatusAction("archive"); ok {
		t.Fatal("archive has no slack kind")
	}
	if kind, ok := slackKindForStatusAction("mute"); !ok || kind == "" {
		t.Fatal("mute slack kind")
	}
}

func TestSetupHelpers(t *testing.T) {
	t.Parallel()
	if err := validateSetupInput(SetupInput{}); err == nil {
		t.Fatal("missing fields")
	}
	if err := validateSetupInput(SetupInput{Password: "short", OrgName: "o", TeamName: "t", ProjectName: "p"}); err == nil {
		t.Fatal("short password")
	}
	if err := validateSetupInput(SetupInput{Password: "password12", OrgName: "o", TeamName: "t", ProjectName: "p"}); err != nil {
		t.Fatal(err)
	}
	if got := setupProjectKey(SetupInput{ProjectKey: " pay ", ProjectName: "Payments"}); got != "PAY" {
		t.Fatalf("key %q", got)
	}
	if got := setupProjectKey(SetupInput{ProjectName: "Payments"}); got == "" {
		t.Fatal("derived key")
	}
}
