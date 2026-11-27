package store

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"bugdocket/internal/grouping"
)

func TestCompactIssueEventOmitsFatFields(t *testing.T) {
	t.Parallel()
	lineno := 10
	inApp := true
	env := "production"
	ev := &IssueEventDetail{
		IssueEventSummary: IssueEventSummary{
			EventID:     "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			Timestamp:   time.Date(2026, 11, 27, 8, 31, 11, 0, time.UTC),
			Environment: &env,
			Tags:        map[string]string{"environment": "production"},
		},
		Message: "ValueError: boom",
		Culprit: "app.py in charge",
		Exceptions: []grouping.DisplayException{{
			Type:  "ValueError",
			Value: "boom",
			Frames: []grouping.DisplayFrame{{
				Filename:    "app.py",
				Function:    "charge",
				Lineno:      &lineno,
				InApp:       &inApp,
				ContextLine: "raise ValueError",
				PreContext:  []string{"def charge():"},
				Vars:        map[string]any{"qty": 0},
			}},
		}},
		Payload: map[string]any{"exception": "huge"},
	}
	raw, err := json.Marshal(compactIssueEvent(ev))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"payload", "breadcrumbs", "contexts", "extra", "sdk", "request", "user", "tags"} {
		if _, ok := m[k]; ok {
			t.Errorf("compact event includes %q", k)
		}
	}
	exs, _ := m["exceptions"].([]any)
	if len(exs) != 1 {
		t.Fatalf("exceptions %v", m["exceptions"])
	}
	ex, _ := exs[0].(map[string]any)
	frames, _ := ex["frames"].([]any)
	if len(frames) != 1 {
		t.Fatalf("frames %v", ex["frames"])
	}
	fr, _ := frames[0].(map[string]any)
	if fr["filename"] != "app.py" || fr["function"] != "charge" {
		t.Fatalf("frame %v", fr)
	}
	for _, k := range []string{"context_line", "pre_context", "post_context", "vars"} {
		if _, ok := fr[k]; ok {
			t.Errorf("compact frame includes %q", k)
		}
	}
}

func TestIssueSubresources(t *testing.T) {
	in := setupInstall(t)
	in.ingest(eventJSON(t, nil))

	issue, err := in.store.GetIssue(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if issue.PublicID != "APP-1" || issue.Count != 1 {
		t.Fatalf("issue %+v", issue)
	}

	preview, err := in.store.GetIssueEventPreview(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Exceptions) != 1 || preview.Exceptions[0].Type != "ValueError" {
		t.Fatalf("preview exceptions %#v", preview.Exceptions)
	}
	if len(preview.Exceptions[0].Frames) != 1 || preview.Exceptions[0].Frames[0].Filename != "app.py" {
		t.Fatalf("preview frames %#v", preview.Exceptions[0].Frames)
	}
	raw, err := json.Marshal(preview)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["payload"]; ok {
		t.Fatal("preview includes payload")
	}

	events, err := in.store.ListIssueEvents(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("events %d", len(events))
	}

	full, err := in.store.GetIssueEvent(in.ctx, in.user, "APP-1", events[0].EventID)
	if err != nil {
		t.Fatal(err)
	}
	if full.Payload == nil {
		t.Fatal("full event missing payload")
	}

	_, err = in.store.GetIssueEvent(in.ctx, in.user, "APP-1", "00000000000000000000000000000000")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing event: %v", err)
	}

	tags, err := in.store.GetIssueTags(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) == 0 {
		t.Fatal("expected tags")
	}
	if _, err := in.store.GetIssueContext(in.ctx, in.user, "APP-1"); err != nil {
		t.Fatal(err)
	}
	hist, err := in.store.GetIssueHistory(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) == 0 {
		t.Fatal("expected history")
	}
	trend, err := in.store.GetIssueTrend(in.ctx, in.user, "APP-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(trend) != 28 {
		t.Fatalf("trend %d", len(trend))
	}

	_, err = in.store.GetIssue(in.ctx, in.user, "APP-99")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing issue: %v", err)
	}
}
