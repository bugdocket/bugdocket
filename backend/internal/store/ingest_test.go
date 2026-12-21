package store

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestIngestAcceptsSampleShapes(t *testing.T) {
	in := setupInstall(t)
	when := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	in.ingest(eventJSON(t, map[string]any{
		"timestamp": float64(when.Unix()),
		"exception": []any{map[string]any{
			"type":  "*errors.errorString",
			"value": "error connecting to job database",
			"stacktrace": map[string]any{"frames": []any{
				map[string]any{"filename": "main.go", "function": "main", "in_app": true},
			}},
		}},
	}))
	in.ingest([]byte(`{"platform":"java","level":"error","message":{"formatted":"videos timed out"},"timestamp":"` + when.Format(time.RFC3339Nano) + `"}`))
	in.ingest([]byte(`{"platform":"python","level":"info","message":"capture_message attach_stacktrace","threads":{"values":[{"current":true,"stacktrace":{"frames":[{"filename":"probe.py","function":"main","in_app":true}]}}]}}`))

	issues := in.listQuery(IssueListQuery{Statuses: []string{"open"}, Envs: []string{"all"}, Page: 1, PageSize: 100}).Items
	if len(issues) != 3 {
		t.Fatalf("issues %d", len(issues))
	}
	var goIssue Issue
	var foundMsg, foundStack bool
	for _, iss := range issues {
		if iss.ExceptionType != nil && *iss.ExceptionType == "*errors.errorString" {
			goIssue = iss
		}
		d := in.detail(iss.PublicID)
		if d.Event == nil {
			t.Fatalf("%s has no event", iss.PublicID)
		}
		if d.Event.Message == "videos timed out" {
			foundMsg = true
		}
		if len(d.Event.Exceptions) == 1 && len(d.Event.Exceptions[0].Frames) == 1 && d.Event.Exceptions[0].Frames[0].Filename == "probe.py" {
			foundStack = true
		}
	}
	if goIssue.PublicID == "" {
		t.Fatal("missing go exception")
	}
	if d := when.Sub(goIssue.LastSeen); d < -time.Second || d > time.Second {
		t.Fatalf("unix timestamp last_seen %s want %s", goIssue.LastSeen, when)
	}
	detail := in.detail(goIssue.PublicID)
	if detail.Event == nil || len(detail.Event.Exceptions) != 1 || detail.Event.Exceptions[0].Frames[0].Filename != "main.go" {
		t.Fatalf("go frames %#v", detail.Event)
	}
	if !foundMsg || !foundStack {
		t.Fatalf("message %v stack %v", foundMsg, foundStack)
	}
}

func TestIngestKeepsEventWithNullByte(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("Exception", "class@anonymous\x00dummy.php"),
	}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 1 || issues[0].Count != 1 {
		t.Fatalf("issues %#v", issues)
	}
}

func TestIngestIgnoresUnstorableTimestamp(t *testing.T) {
	in := setupInstall(t)
	before := time.Now().UTC().Add(-time.Minute)
	in.ingest(eventJSON(t, map[string]any{
		"timestamp": 1e12,
		"exception": exceptionValues("HugeTime", "future"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"timestamp": 1e15,
		"exception": exceptionValues("HugeTime", "overflow"),
	}))
	issues := in.listQuery(IssueListQuery{Statuses: []string{"open"}, Envs: []string{"all"}, Page: 1, PageSize: 100}).Items
	if len(issues) != 2 {
		t.Fatalf("issues %d", len(issues))
	}
	for _, iss := range issues {
		if iss.LastSeen.Before(before) || iss.LastSeen.Year() > 9999 {
			t.Fatalf("last_seen %s", iss.LastSeen)
		}
	}
}

func TestIngestLastSeenDoesNotMoveBackward(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	old := time.Now().UTC().Add(-48 * time.Hour).Truncate(time.Second)
	in.ingest(eventJSON(t, map[string]any{"timestamp": float64(old.Unix())}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 1 || issues[0].Count != 2 {
		t.Fatalf("issues %#v", issues)
	}
	if issues[0].LastSeen.Before(time.Now().UTC().Add(-time.Hour)) {
		t.Fatalf("last_seen moved backward to %s", issues[0].LastSeen)
	}
}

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

func TestIngestRegressesArchivedIssue(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	if _, _, err := in.store.SetIssueStatus(in.ctx, in.user, "APP-1", "archive", nil); err != nil {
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
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, &empty, org.LinearAPIKey, org.LinearTeamID, org.LinearTeamName, org.SlackBotToken, org.SlackChannelID, org.SlackNotifyResolved, org.SlackNotifyAssigned, org.SlackNotifyMuted, org.SlackNotifyCommented, org.LinearSyncComments, nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, nil))
	got := in.issue("U-1")
	if got.ProjectID != nil {
		t.Fatalf("project %#v", got.ProjectID)
	}
}

func TestIngestConcurrentSameFingerprint(t *testing.T) {
	in := setupInstall(t)
	const workers = 8
	const rounds = 4
	for round := 0; round < rounds; round++ {
		fp := fmt.Sprintf("repro-race-%d", round)
		ingestTogether(t, in, workers, fp)
		assertRacedIssue(t, in, fmt.Sprintf("APP-%d", round+1), workers)
	}
	in.ingest(eventJSON(t, map[string]any{
		"fingerprint": []any{"repro-race-next"},
		"message":     "boom",
	}))
	if got := in.issue("APP-5"); got.Count != 1 {
		t.Fatalf("APP-5 count %d, want the next short id with no gap", got.Count)
	}
}

func TestIngestConcurrentUnassignedFingerprint(t *testing.T) {
	in := setupInstall(t)
	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, &empty, org.LinearAPIKey, org.LinearTeamID, org.LinearTeamName, org.SlackBotToken, org.SlackChannelID, org.SlackNotifyResolved, org.SlackNotifyAssigned, org.SlackNotifyMuted, org.SlackNotifyCommented, org.LinearSyncComments, nil); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	const rounds = 4
	for round := 0; round < rounds; round++ {
		fp := fmt.Sprintf("repro-unassigned-%d", round)
		ingestTogether(t, in, workers, fp)
		publicID := fmt.Sprintf("U-%d", round+1)
		assertRacedIssue(t, in, publicID, workers)
		if in.issue(publicID).ProjectID != nil {
			t.Fatalf("%s assigned to a project", publicID)
		}
	}
	in.ingest(eventJSON(t, map[string]any{
		"fingerprint": []any{"repro-unassigned-next"},
		"message":     "boom",
	}))
	next := in.issue("U-5")
	if next.Count != 1 || next.ProjectID != nil {
		t.Fatalf("U-5 count %d project %#v", next.Count, next.ProjectID)
	}
}

func ingestTogether(t *testing.T, in *install, workers int, fingerprint string) {
	t.Helper()
	payloads := make([][]byte, workers)
	for i := 0; i < workers; i++ {
		payloads[i] = eventJSON(t, map[string]any{
			"fingerprint": []any{fingerprint},
			"message":     "boom",
		})
	}
	start := make(chan struct{})
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := range payloads {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, errs[i] = in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, payloads[i], ListenerPublic)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("fingerprint %s worker %d: %v", fingerprint, i, err)
		}
	}
}

func assertRacedIssue(t *testing.T, in *install, publicID string, workers int) {
	t.Helper()
	got := in.issue(publicID)
	if got.Count != int64(workers) {
		t.Fatalf("%s count %d, want %d", publicID, got.Count, workers)
	}
	d := in.detail(publicID)
	if len(d.Events) != workers {
		t.Fatalf("%s events %d, want %d", publicID, len(d.Events), workers)
	}
	seen := 0
	for _, h := range d.History {
		if h.Kind == "first_seen" {
			seen++
		}
	}
	if seen != 1 {
		t.Fatalf("%s first_seen %d, history %v", publicID, seen, historyKinds(d))
	}
}

func TestIngestUnauthorized(t *testing.T) {
	in := setupInstall(t)
	raw := eventJSON(t, nil)
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, "wrong", raw, ListenerPublic); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad secret: %v", err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, "", raw, ListenerPublic); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("empty secret: %v", err)
	}
	if _, err := in.store.Ingest(in.ctx, 999999, in.pub, in.sec, raw, ListenerPublic); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad dsn: %v", err)
	}
}

func TestIngestReach(t *testing.T) {
	in := setupInstall(t)
	publicURL := "http://127.0.0.1:8080"
	ingestURL := "http://ingest.internal:8081"
	keys, err := in.store.ListIngestKeys(in.ctx, in.user.OrganisationID, publicURL, ingestURL)
	if err != nil || len(keys) != 1 || keys[0].Reach != ReachExternal || keys[0].DSN == "" || keys[0].InternalDSN != "" {
		t.Fatalf("default key: %+v %v", keys, err)
	}
	raw := eventJSON(t, nil)
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, raw, ListenerPrivate); !errors.Is(err, ErrIngestReach) {
		t.Fatalf("external on private: %v", err)
	}
	if issues := in.list("open", "", nil, nil); len(issues) != 0 {
		t.Fatalf("rejected ingest stored %d issues", len(issues))
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, "wrong", raw, ListenerPrivate); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("bad secret on private: %v", err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, raw, ListenerPublic); err != nil {
		t.Fatal(err)
	}

	internal, err := in.store.UpdateIngestKeyReach(in.ctx, in.user.OrganisationID, keys[0].ID, ReachInternal, publicURL, ingestURL)
	if err != nil {
		t.Fatal(err)
	}
	if internal.DSN != "" || !strings.Contains(internal.InternalDSN, "ingest.internal:8081") {
		t.Fatalf("internal dsns: %+v", internal)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, nil), ListenerPublic); !errors.Is(err, ErrIngestReach) {
		t.Fatalf("internal on public: %v", err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, nil), ListenerPrivate); err != nil {
		t.Fatal(err)
	}

	both, err := in.store.UpdateIngestKeyReach(in.ctx, in.user.OrganisationID, keys[0].ID, ReachBoth, publicURL, "")
	if err != nil {
		t.Fatal(err)
	}
	if both.DSN == "" || both.InternalDSN != "" {
		t.Fatalf("both without ingest url: %+v", both)
	}
	both, err = in.store.UpdateIngestKeyReach(in.ctx, in.user.OrganisationID, keys[0].ID, ReachBoth, publicURL, ingestURL)
	if err != nil || both.DSN == "" || both.InternalDSN == "" {
		t.Fatalf("both: %+v %v", both, err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, nil), ListenerPublic); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, eventJSON(t, nil), ListenerPrivate); err != nil {
		t.Fatal(err)
	}

	created, err := in.store.CreateIngestKey(in.ctx, in.user.OrganisationID, "vpc", ReachInternal, publicURL, ingestURL)
	if err != nil || created.Reach != ReachInternal || created.DSN != "" || !strings.Contains(created.InternalDSN, "ingest.internal") {
		t.Fatalf("create: %+v %v", created, err)
	}
	if _, err := in.store.UpdateIngestKeyReach(in.ctx, in.user.OrganisationID, keys[0].ID, "vpc", publicURL, ingestURL); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad reach: %v", err)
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
