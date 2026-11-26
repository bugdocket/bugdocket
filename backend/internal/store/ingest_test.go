package store

import (
	"errors"
	"regexp"
	"testing"
	"time"
)

func TestIngestGroupsAndAllocatesShortIDs(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, nil))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ZeroDivision", "div")}))

	issues := in.list("open", "", nil, nil)
	if len(issues) != 2 {
		t.Fatalf("got %d issues, want 2", len(issues))
	}
	byID := map[string]Issue{}
	for _, i := range issues {
		byID[i.PublicID] = i
	}
	first := byID["APP-1"]
	second := byID["APP-2"]
	if first.ID == "" || second.ID == "" {
		t.Fatalf("public ids: %v", byID)
	}
	if first.Count != 2 {
		t.Fatalf("grouped count %d", first.Count)
	}
	if second.Count != 1 {
		t.Fatalf("second count %d", second.Count)
	}
	d := in.detail("APP-1")
	if len(d.Events) != 2 {
		t.Fatalf("events %d", len(d.Events))
	}
	if len(d.History) < 1 || d.History[len(d.History)-1].Kind != "first_seen" {
		t.Fatalf("history %v", historyKinds(d))
	}
}

func TestIngestCountInCurrentRelease(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{"release": "1.0.0"}))
	in.ingest(eventJSON(t, map[string]any{"release": "1.0.0"}))
	got := in.issue("APP-1")
	if got.Count != 2 || got.CountInCurrentRelease != 2 {
		t.Fatalf("same release count=%d current=%d", got.Count, got.CountInCurrentRelease)
	}
	in.ingest(eventJSON(t, map[string]any{"release": "2.0.0"}))
	got = in.issue("APP-1")
	if got.Count != 3 || got.CountInCurrentRelease != 1 {
		t.Fatalf("new release count=%d current=%d", got.Count, got.CountInCurrentRelease)
	}
	if got.LastRelease == nil || *got.LastRelease != "2.0.0" {
		t.Fatalf("last release %#v", got.LastRelease)
	}
}

func TestIngestDuplicateEventIDDoesNotInsertTwice(t *testing.T) {
	in := setupInstall(t)
	id := randomHex(16)
	in.ingest(eventJSON(t, map[string]any{"event_id": id}))
	in.ingest(eventJSON(t, map[string]any{"event_id": id}))
	d := in.detail("APP-1")
	if len(d.Events) != 1 {
		t.Fatalf("events %d, want 1", len(d.Events))
	}
	got := in.issue("APP-1")
	if got.Count != 1 || got.CountInCurrentRelease != 1 {
		t.Fatalf("count=%d current=%d", got.Count, got.CountInCurrentRelease)
	}
}

func TestIngestDuplicateEventIDDoesNotRegress(t *testing.T) {
	in := setupInstall(t)
	id := randomHex(16)
	in.ingest(eventJSON(t, map[string]any{"event_id": id}))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"event_id": id}))
	got := in.issue("APP-1")
	if got.Status != "resolved" {
		t.Fatalf("status %s", got.Status)
	}
	if got.Count != 1 {
		t.Fatalf("count %d", got.Count)
	}
	for _, kind := range historyKinds(in.detail("APP-1")) {
		if kind == "regression" {
			t.Fatal("duplicate event id wrote a regression")
		}
	}
}

func TestIngestRegressesResolvedIssue(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "resolve", nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	got := in.issue("APP-1")
	if got.Status != "open" {
		t.Fatalf("status %s", got.Status)
	}
	kinds := historyKinds(in.detail("APP-1"))
	if kinds[0] != "regression" {
		t.Fatalf("history %v", kinds)
	}
}

func TestIngestKeepsForeverMute(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	got := in.issue("APP-1")
	if got.Status != "muted" {
		t.Fatalf("status %s", got.Status)
	}
	if got.Count != 2 {
		t.Fatalf("count %d", got.Count)
	}
}

func TestIngestUnmutesExpiredMute(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	until := time.Now().UTC().Add(time.Hour)
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "mute", &until); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.pool.Exec(in.ctx, `UPDATE issues SET muted_until = $1 WHERE public_id = $2`,
		time.Now().UTC().Add(-time.Minute), "APP-1"); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	got := in.issue("APP-1")
	if got.Status != "open" {
		t.Fatalf("status %s", got.Status)
	}
	d := in.detail("APP-1")
	if !expiredUnmute(d.History[0]) {
		t.Fatalf("history %+v", d.History[0])
	}
}

func TestIngestUnassignedWhenNoDefaultProject(t *testing.T) {
	in := setupInstall(t)
	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, &empty, org.LinearAPIKey, org.SlackBotToken, org.SlackChannelID, org.SlackNotifyResolved, org.SlackNotifyAssigned, org.SlackNotifyMuted); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	got := in.issue("U-1")
	if got.ProjectID != nil {
		t.Fatalf("project %#v", got.ProjectID)
	}
}

func TestIngestUnauthorized(t *testing.T) {
	in := setupInstall(t)
	raw := eventJSON(t, nil)
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, "wrong", raw); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad secret: %v", err)
	}
	if _, err := in.store.Ingest(in.ctx, 999999, in.pub, in.sec, raw); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad dsn: %v", err)
	}
}

func TestSentryEventID(t *testing.T) {
	t.Parallel()
	const hex = "fc6d8c0c43fc4630ad850ee518f1b9d0"
	if got := sentryEventID(hex); got != hex {
		t.Fatalf("keep: %q", got)
	}
	if got := sentryEventID("FC6D8C0C-43FC-4630-AD85-0EE518F1B9D0"); got != hex {
		t.Fatalf("hyphenated: %q", got)
	}
	got := sentryEventID("")
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(got) {
		t.Fatalf("generated: %q", got)
	}
	if sentryEventID("short") == "short" {
		t.Fatal("short should be replaced")
	}
}
