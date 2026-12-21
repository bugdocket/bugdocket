package slack

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecide(t *testing.T) {
	t.Parallel()
	base := DecisionInput{
		Token:   "xoxb-ok",
		Channel: "#alerts",
		Status:  "open",
	}
	cases := []struct {
		name string
		in   DecisionInput
		want Kind
	}{
		{
			name: "all-env new",
			in:   with(base, func(in *DecisionInput) { in.Created = true; in.EventEnv = "staging" }),
			want: KindNew,
		},
		{
			name: "quiet staging skips",
			in: with(base, func(in *DecisionInput) {
				in.Created = true
				in.EventEnv = "staging"
				in.Quiet = []string{"staging"}
			}),
			want: KindNone,
		},
		{
			name: "first eligible after quiet staging",
			in: with(base, func(in *DecisionInput) {
				in.EventEnv = "production"
				in.Quiet = []string{"staging"}
				in.PrevEnvs = []string{"staging"}
			}),
			want: KindNew,
		},
		{
			name: "second event on open issue skips",
			in: with(base, func(in *DecisionInput) {
				in.EventEnv = "production"
				in.PrevEnvs = []string{"production"}
			}),
			want: KindNone,
		},
		{
			name: "regression posts",
			in: with(base, func(in *DecisionInput) {
				in.Regressed = true
				in.EventEnv = "prod"
				in.PrevEnvs = []string{"production"}
			}),
			want: KindRegression,
		},
		{
			name: "regression in quiet env skips",
			in: with(base, func(in *DecisionInput) {
				in.Regressed = true
				in.EventEnv = "staging"
				in.Quiet = []string{"STAGING"}
			}),
			want: KindNone,
		},
		{
			name: "muted skips",
			in: with(base, func(in *DecisionInput) {
				in.Created = true
				in.Status = "muted"
			}),
			want: KindNone,
		},
		{
			name: "missing token skips",
			in:   with(base, func(in *DecisionInput) { in.Token = ""; in.Created = true }),
			want: KindNone,
		},
		{
			name: "missing channel skips",
			in:   with(base, func(in *DecisionInput) { in.Channel = ""; in.Created = true }),
			want: KindNone,
		},
		{
			name: "empty env is eligible when quiet list is empty",
			in:   with(base, func(in *DecisionInput) { in.Created = true; in.EventEnv = "" }),
			want: KindNew,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Decide(tc.in); got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func with(in DecisionInput, fn func(*DecisionInput)) DecisionInput {
	fn(&in)
	return in
}

func TestIssueURL(t *testing.T) {
	t.Parallel()
	if got := IssueURL("http://localhost:5173/", "http://127.0.0.1:8080", "PAY-1"); got != "http://localhost:5173/issues/PAY-1" {
		t.Fatalf("frontend wins: %q", got)
	}
	if got := IssueURL("", "http://127.0.0.1:8080", "PAY-1"); got != "http://127.0.0.1:8080/issues/PAY-1" {
		t.Fatalf("public url fallback: %q", got)
	}
	if got := IssueURL("", "", "PAY-1"); got != "" {
		t.Fatalf("empty: %q", got)
	}
}

func TestPostIssue(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat.postMessage" {
			t.Errorf("path %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Errorf("json: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"channel":"C9","ts":"1.2"}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	posted, err := cli.PostIssue(context.Background(), NotifyJob{
		Token:       "xoxb-ok",
		Channel:     "#alerts",
		Kind:        KindNew,
		PublicID:    "PAY-12",
		Title:       "boom",
		Team:        "Payments",
		Service:     "checkout",
		Environment: "production",
		Release:     "1.2.0",
		Frame:       "cart.go:9",
		Count:       3,
		Link:        "http://localhost:5173/issues/PAY-12",
	})
	if err != nil {
		t.Fatal(err)
	}
	if posted.Channel != "C9" || posted.TS != "1.2" {
		t.Fatalf("posted %#v", posted)
	}
	if body["channel"] != "#alerts" {
		t.Fatalf("channel %v", body["channel"])
	}
	text, _ := body["text"].(string)
	if !strings.Contains(text, "New issue PAY-12") {
		t.Fatalf("text %q", text)
	}
	s := cardJSON(t, body)
	for _, want := range []string{"PAY-12", "Payments", "checkout", "production", "1.2.0", "cart.go:9", "Open in bugdocket", `"type":"button"`, `"type":"divider"`, colorNew} {
		if !strings.Contains(s, want) {
			t.Fatalf("card missing %q: %s", want, s)
		}
	}
}

func TestPostIssueHonoursMessageFields(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if _, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "#alerts", Kind: KindNew, PublicID: "PAY-12",
		Title: "boom", Team: "Payments", Service: "checkout", Environment: "production",
		Release: "1.2.0", Frame: "cart.go:9", Count: 3, Assignee: "Ada",
		Link: "http://localhost:5173/issues/PAY-12", Fields: []string{FieldTeam, FieldCount},
	}); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(body)
	s := string(raw)
	for _, want := range []string{"PAY-12", "Payments", "Count"} {
		if !strings.Contains(s, want) {
			t.Fatalf("blocks missing %q: %s", want, s)
		}
	}
	for _, skip := range []string{"boom", "checkout", "production", "1.2.0", "cart.go:9", "Ada", "Open in bugdocket"} {
		if strings.Contains(s, skip) {
			t.Fatalf("blocks still have %q: %s", skip, s)
		}
	}
	if strings.Contains(body["text"].(string), "boom") {
		t.Fatalf("fallback still has title: %v", body["text"])
	}
}

func TestPostIssueOmitsEmptyLink(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if _, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "C12345678", Kind: KindRegression, PublicID: "PAY-1", Count: 1,
	}); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), "Open in bugdocket") {
		t.Fatalf("unexpected link: %s", raw)
	}
	if !strings.Contains(body["text"].(string), "Regression") {
		t.Fatalf("text %v", body["text"])
	}
	if !strings.Contains(cardJSON(t, body), colorRegression) {
		t.Fatalf("regression colour missing: %s", raw)
	}
}

func TestPostIssueActionThreadIsShort(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind     Kind
		assignee string
		want     string
	}{
		{KindResolved, "", "Resolved"},
		{KindUnresolved, "", "Reopened"},
		{KindAssigned, "Ada", "Assigned to Ada"},
		{KindUnassigned, "", "Unassigned"},
		{KindMuted, "", "Muted forever"},
		{KindUnmuted, "", "Unmuted"},
	}
	for _, tc := range cases {
		var body map[string]any
		called := false
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			called = true
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"channel":"C1","ts":"9.9"}`))
		}))
		cli := New()
		cli.HTTP = srv.Client()
		cli.BaseURL = srv.URL
		if _, err := cli.PostIssue(context.Background(), NotifyJob{
			Token: "xoxb-ok", Channel: "C1", Kind: tc.kind, PublicID: "PAY-1", ThreadTS: "1.2",
			Assignee: tc.assignee, Link: "http://localhost:5173/issues/PAY-1", Count: 1, Team: "Payments",
		}); err != nil {
			srv.Close()
			t.Fatal(err)
		}
		srv.Close()
		if !called {
			t.Fatalf("%s: slack not called", tc.want)
		}
		if body["thread_ts"] != "1.2" {
			t.Fatalf("%s: thread_ts %v", tc.want, body["thread_ts"])
		}
		text, _ := body["text"].(string)
		if text != tc.want {
			t.Fatalf("text %q want %q", text, tc.want)
		}
		raw, _ := json.Marshal(body["blocks"])
		s := string(raw)
		if !strings.Contains(s, tc.want) || !strings.Contains(s, "PAY-1") {
			t.Fatalf("blocks %s", s)
		}
		if strings.Contains(s, "Payments") || strings.Contains(s, "New issue") {
			t.Fatalf("full card leaked: %s", s)
		}
	}
}

func TestPostIssueCommentThread(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"channel":"C1","ts":"9.9"}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if _, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "C1", Kind: KindCommented, PublicID: "PAY-1", ThreadTS: "1.2",
		CommentAuthor: "Ada", CommentBody: "Looked at the stack",
		Link: "http://localhost:5173/issues/PAY-1",
	}); err != nil {
		t.Fatal(err)
	}
	if body["thread_ts"] != "1.2" {
		t.Fatalf("thread_ts %v", body["thread_ts"])
	}
	text, _ := body["text"].(string)
	if text != "Comment from Ada: Looked at the stack" {
		t.Fatalf("text %q", text)
	}
}

func TestPostIssueCommentEditedThread(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"channel":"C1","ts":"9.9"}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if _, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "C1", Kind: KindCommentEdited, PublicID: "PAY-1", ThreadTS: "1.2",
		CommentAuthor: "Ada", CommentBody: "Looked again",
		Link: "http://localhost:5173/issues/PAY-1",
	}); err != nil {
		t.Fatal(err)
	}
	if body["thread_ts"] != "1.2" {
		t.Fatalf("thread_ts %v", body["thread_ts"])
	}
	text, _ := body["text"].(string)
	if text != "Comment edited by Ada: Looked again" {
		t.Fatalf("text %q", text)
	}
}

func TestPostIssueActionSkipsWithoutThread(t *testing.T) {
	t.Parallel()
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if _, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "#alerts", Kind: KindResolved, PublicID: "PAY-1",
	}); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("posted a top-level resolve")
	}
}

func TestRemoveReaction(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/reactions.remove" {
			t.Errorf("path %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":false,"error":"no_reaction"}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if err := cli.RemoveReaction(context.Background(), "xoxb-ok", "C1", "1.2", "white_check_mark"); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "white_check_mark" {
		t.Fatalf("body %#v", body)
	}
}

func TestAddReaction(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/reactions.add" {
			t.Errorf("path %s", r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":false,"error":"already_reacted"}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	if err := cli.AddReaction(context.Background(), "xoxb-ok", "C1", "1.2", "eyes"); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "eyes" || body["timestamp"] != "1.2" || body["channel"] != "C1" {
		t.Fatalf("body %#v", body)
	}
}

func TestReactionChange(t *testing.T) {
	t.Parallel()
	name, add := ReactionChange(KindAssigned)
	if name != "eyes" || !add {
		t.Fatalf("assigned %s %v", name, add)
	}
	name, add = ReactionChange(KindUnassigned)
	if name != "eyes" || add {
		t.Fatalf("unassigned %s %v", name, add)
	}
	name, add = ReactionChange(KindResolved)
	if name != "white_check_mark" || !add {
		t.Fatalf("resolved %s %v", name, add)
	}
	name, add = ReactionChange(KindUnresolved)
	if name != "white_check_mark" || add {
		t.Fatalf("unresolved %s %v", name, add)
	}
	name, add = ReactionChange(KindMuted)
	if name != "mute" || !add {
		t.Fatalf("muted %s %v", name, add)
	}
	name, add = ReactionChange(KindUnmuted)
	if name != "mute" || add {
		t.Fatalf("unmuted %s %v", name, add)
	}
	name, add = ReactionChange(KindNew)
	if name != "" || add {
		t.Fatalf("new %s %v", name, add)
	}
}

func TestPostIssueRejected(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":false,"error":"channel_not_found"}`))
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	_, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "#alerts", Kind: KindNew, PublicID: "PAY-1",
	})
	if err == nil || !strings.Contains(err.Error(), "channel_not_found") {
		t.Fatalf("got %v", err)
	}
}

func TestPostIssueUnreachable(t *testing.T) {
	t.Parallel()
	cli := New()
	cli.BaseURL = "http://127.0.0.1:1"
	cli.HTTP = &http.Client{Timeout: 200 * time.Millisecond}
	_, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "#alerts", Kind: KindNew, PublicID: "PAY-1",
	})
	if err == nil || !strings.Contains(err.Error(), "could not reach Slack") {
		t.Fatalf("got %v", err)
	}
}

func TestMuteText(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	if got := muteText(nil, now); got != "Muted forever" {
		t.Fatalf("forever %q", got)
	}
	hour := now.Add(time.Hour)
	if got := muteText(&hour, now); got != "Muted for 1 hour" {
		t.Fatalf("hour %q", got)
	}
	custom := now.Add(90 * time.Minute)
	if got := muteText(&custom, now); got != "Muted until 25 Nov 2026, 13:30 UTC" {
		t.Fatalf("custom %q", got)
	}
}
