package store

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
)

func TestIngestWiderNormaliserCollapsesHashesAndDurations(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("FileNotFoundError", "missing /tmp/67eed793eee14712a1fdd90b8f0497bf after 123ms"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("FileNotFoundError", "missing /tmp/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa after 9ms"),
	}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 1 || issues[0].Count != 2 {
		t.Fatalf("issues %#v", issues)
	}
	if issues[0].Title != "FileNotFoundError: missing /tmp/67eed793eee14712a1fdd90b8f0497bf after 123ms" {
		t.Fatalf("title %q", issues[0].Title)
	}
}

func TestIngestRewriteRuleCollapsesAndKeepsRawTitle(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateGroupingRewriteRule(in.ctx, in.user.OrganisationID, "booking ids", `booking <hex>`, "booking", true); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("LookupError", "booking deadbeef"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("LookupError", "booking cafebabe"),
	}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 1 || issues[0].Count != 2 {
		t.Fatalf("issues %#v", issues)
	}
	if issues[0].Title != "LookupError: booking deadbeef" {
		t.Fatalf("title %q", issues[0].Title)
	}
	d := in.detail(issues[0].PublicID)
	if d.Event == nil || d.Event.Message != "booking cafebabe" && d.Event.Message != "booking deadbeef" {
		t.Fatalf("payload message %#v", d.Event)
	}
	if d.Grouping.RewriteMessage != "booking" {
		t.Fatalf("rewrite %q", d.Grouping.RewriteMessage)
	}
	if d.Grouping.Source != "default" {
		t.Fatalf("source %q", d.Grouping.Source)
	}
}

func TestIngestFingerprintRuleCollapsesAndKeepsTitle(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "db down", true,
		json.RawMessage(`{"all":[{"field":"message","value":"db down"}]}`),
		[]string{"db-down"}, "Database down"); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("OperationalError", "db down")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("TimeoutError", "db down")}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 1 || issues[0].Count != 2 {
		t.Fatalf("issues %#v", issues)
	}
	if issues[0].Title != "Database down" {
		t.Fatalf("title %q", issues[0].Title)
	}
	d := in.detail(issues[0].PublicID)
	if d.Grouping.Source != "rule" || d.Grouping.MatchedRule != "db down" {
		t.Fatalf("grouping %+v", d.Grouping)
	}
}

func TestIngestFingerprintDefaultPlusTagSplits(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "split region", true,
		json.RawMessage(`{"all":[{"field":"message","value":"user * failed"}]}`),
		[]string{"{{ default }}", "{{ tags.region }}"}, ""); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{
		"tags":      map[string]any{"region": "eu"},
		"exception": exceptionValues("ValueError", "user 1 failed"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"tags":      map[string]any{"region": "us"},
		"exception": exceptionValues("ValueError", "user 9 failed"),
	}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 2 {
		t.Fatalf("got %d issues", len(issues))
	}
}

func TestIngestSDKFingerprintBeatsGroupingRules(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateGroupingRewriteRule(in.ctx, in.user.OrganisationID, "booking ids", `booking <hex>`, "booking", true); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "lookup", true,
		json.RawMessage(`{"all":[{"field":"exception_type","value":"LookupError"}]}`),
		[]string{"lookup-group"}, ""); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{
		"fingerprint": []any{"sdk-a"},
		"exception":   exceptionValues("LookupError", "booking deadbeef"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"fingerprint": []any{"sdk-b"},
		"exception":   exceptionValues("LookupError", "booking cafebabe"),
	}))
	issues := in.list("open", "", nil, nil)
	if len(issues) != 2 {
		t.Fatalf("got %d issues", len(issues))
	}
	d := in.detail(issues[0].PublicID)
	if d.Grouping.Source != "sdk" {
		t.Fatalf("source %q", d.Grouping.Source)
	}
}

func TestIngestGroupingRulesApplyAcrossProjectsAndUnassigned(t *testing.T) {
	in := setupInstall(t)
	pay, err := in.store.CreateProject(in.ctx, in.user.OrganisationID, in.team("Engineering").ID, "Payments", "PAY")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateRoutingRule(in.ctx, in.user.OrganisationID, "pay tag", pay.ID, true,
		json.RawMessage(`{"all":[{"field":"tag","key":"dest","op":"eq","value":"pay"}]}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.CreateGroupingRewriteRule(in.ctx, in.user.OrganisationID, "booking ids", `booking <hex>`, "booking", true); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking deadbeef")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking cafebabe")}))
	in.ingest(eventJSON(t, map[string]any{
		"tags":      map[string]any{"dest": "pay"},
		"exception": exceptionValues("LookupError", "booking deadbeef"),
	}))
	in.ingest(eventJSON(t, map[string]any{
		"tags":      map[string]any{"dest": "pay"},
		"exception": exceptionValues("LookupError", "booking cafebabe"),
	}))
	app := in.list("open", "", []string{"APP"}, nil)
	payIssues := in.list("open", "", []string{"PAY"}, nil)
	if len(app) != 1 || app[0].Count != 2 {
		t.Fatalf("app %#v", app)
	}
	if len(payIssues) != 1 || payIssues[0].Count != 2 {
		t.Fatalf("pay %#v", payIssues)
	}

	org, err := in.store.GetOrg(in.ctx, in.user.OrganisationID)
	if err != nil {
		t.Fatal(err)
	}
	empty := ""
	if _, err := in.store.UpdateOrg(in.ctx, org.ID, org.Name, &empty, org.LinearAPIKey, org.LinearTeamID, org.LinearTeamName, org.SlackBotToken, org.SlackChannelID, org.SlackNotifyResolved, org.SlackNotifyAssigned, org.SlackNotifyMuted, org.SlackNotifyCommented, org.LinearSyncComments, nil); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking feedface")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking abcdef12")}))
	unassigned := in.issue("U-1")
	if unassigned.Count != 2 || unassigned.ProjectID != nil {
		t.Fatalf("unassigned %#v", unassigned)
	}
}

func TestIngestGroupingRuleEditsAffectNewEventsOnly(t *testing.T) {
	in := setupInstall(t)
	rule, err := in.store.CreateGroupingRewriteRule(in.ctx, in.user.OrganisationID, "booking hosts", `booking \w+`, "booking", true)
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking alpha")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking beta")}))
	first := in.issue("APP-1")
	if first.Count != 2 {
		t.Fatalf("count %d", first.Count)
	}

	if _, err := in.store.UpdateGroupingRewriteRule(in.ctx, in.user.OrganisationID, rule.ID, rule.Name, rule.Pattern, rule.Replacement, false); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking gamma")}))
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking delta")}))
	if got := in.issue("APP-1"); got.Count != 2 || got.Fingerprint != first.Fingerprint || got.Status != first.Status || got.PublicID != "APP-1" {
		t.Fatalf("existing issue changed: %#v", got)
	}
	if issues := in.list("open", "", nil, nil); len(issues) != 3 {
		t.Fatalf("after disable got %d issues", len(issues))
	}

	if err := in.store.DeleteGroupingRewriteRule(in.ctx, in.user.OrganisationID, rule.ID); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("LookupError", "booking epsilon")}))
	if issues := in.list("open", "", nil, nil); len(issues) != 4 {
		t.Fatalf("after delete got %d issues", len(issues))
	}
}

func TestIngestConcurrentFingerprintRule(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "db down", true,
		json.RawMessage(`{"all":[{"field":"message","value":"db down"}]}`),
		[]string{"db-down"}, "Database down"); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	payloads := make([][]byte, workers)
	for i := 0; i < workers; i++ {
		payloads[i] = eventJSON(t, map[string]any{
			"exception": exceptionValues("OperationalError", "db down"),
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
			t.Fatalf("worker %d: %v", i, err)
		}
	}
	got := in.issue("APP-1")
	if got.Count != int64(workers) || got.Title != "Database down" {
		t.Fatalf("issue %#v", got)
	}
}

func TestIngestConcurrentRewrittenFingerprint(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateGroupingRewriteRule(in.ctx, in.user.OrganisationID, "booking ids", `booking <hex>`, "booking", true); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	payloads := make([][]byte, workers)
	for i := 0; i < workers; i++ {
		payloads[i] = eventJSON(t, map[string]any{
			"exception": exceptionValues("LookupError", fmt.Sprintf("booking a%07x", i+10)),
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
			t.Fatalf("worker %d: %v", i, err)
		}
	}
	got := in.issue("APP-1")
	if got.Count != int64(workers) {
		t.Fatalf("count %d", got.Count)
	}
}

func TestIngestFingerprintRuleReorderAffectsNewEventsOnly(t *testing.T) {
	in := setupInstall(t)
	first, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "alpha", true,
		json.RawMessage(`{"all":[{"field":"exception_type","value":"ReorderGroupError"}]}`),
		[]string{"group-a"}, "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "beta", true,
		json.RawMessage(`{"all":[{"field":"exception_type","value":"ReorderGroupError"}]}`),
		[]string{"group-b"}, "")
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ReorderGroupError", "one")}))
	original := in.issue("APP-1")
	if err := in.store.ReorderGroupingFingerprintRules(in.ctx, in.user.OrganisationID, []string{second.ID, first.ID}); err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("ReorderGroupError", "two")}))
	if got := in.issue("APP-1"); got.Fingerprint != original.Fingerprint || got.Count != 1 {
		t.Fatalf("existing issue changed: %#v", got)
	}
	if issues := in.list("open", "", nil, nil); len(issues) != 2 {
		t.Fatalf("after reorder got %d issues", len(issues))
	}
}

func TestIssueDetailKeepsIngestGroupingAfterRuleDelete(t *testing.T) {
	in := setupInstall(t)
	rule, err := in.store.CreateGroupingRewriteRule(in.ctx, in.user.OrganisationID, "booking ids", `booking \w+`, "booking", true)
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{
		"exception": exceptionValues("LookupError", "booking alpha"),
	}))
	if err := in.store.DeleteGroupingRewriteRule(in.ctx, in.user.OrganisationID, rule.ID); err != nil {
		t.Fatal(err)
	}
	d := in.detail("APP-1")
	if d.Grouping.RewriteMessage != "booking" {
		t.Fatalf("rewrite %q", d.Grouping.RewriteMessage)
	}
	if d.Grouping.Source != "default" {
		t.Fatalf("source %q", d.Grouping.Source)
	}

	fp, err := in.store.CreateGroupingFingerprintRule(in.ctx, in.user.OrganisationID, "db down", true,
		json.RawMessage(`{"all":[{"field":"message","value":"db down"}]}`),
		[]string{"db-down"}, "Database down")
	if err != nil {
		t.Fatal(err)
	}
	in.ingest(eventJSON(t, map[string]any{"exception": exceptionValues("OperationalError", "db down")}))
	if err := in.store.DeleteGroupingFingerprintRule(in.ctx, in.user.OrganisationID, fp.ID); err != nil {
		t.Fatal(err)
	}
	got := in.detail("APP-2")
	if got.Grouping.Source != "rule" || got.Grouping.MatchedRule != "db down" {
		t.Fatalf("grouping %+v", got.Grouping)
	}
}

func TestIssueDetailGroupingSourceDefault(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))
	d := in.detail("APP-1")
	if d.Grouping.Source != "default" {
		t.Fatalf("source %q", d.Grouping.Source)
	}
	if d.Grouping.NormalisedMessage != "user <num> failed" {
		t.Fatalf("normalised %q", d.Grouping.NormalisedMessage)
	}
}
