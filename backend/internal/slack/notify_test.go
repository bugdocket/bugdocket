package slack

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
	raw, _ := json.Marshal(body["blocks"])
	s := string(raw)
	for _, want := range []string{"PAY-12", "Payments", "checkout", "production", "1.2.0", "cart.go:9", "Open in bugdocket"} {
		if !strings.Contains(s, want) {
			t.Fatalf("blocks missing %q: %s", want, s)
		}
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
}

func TestPostIssueResolvedAndAssignedHeadings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		kind     Kind
		assignee string
		want     string
	}{
		{KindResolved, "", "✅ Issue resolved"},
		{KindAssigned, "Ada", "👀 Issue assigned"},
		{KindAssigned, "", "👀 Issue unassigned"},
	}
	for _, tc := range cases {
		var body map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		cli := New()
		cli.HTTP = srv.Client()
		cli.BaseURL = srv.URL
		if _, err := cli.PostIssue(context.Background(), NotifyJob{
			Token: "xoxb-ok", Channel: "#alerts", Kind: tc.kind, PublicID: "PAY-1", Assignee: tc.assignee, Count: 1,
		}); err != nil {
			srv.Close()
			t.Fatal(err)
		}
		srv.Close()
		text, _ := body["text"].(string)
		if !strings.Contains(text, tc.want) {
			t.Fatalf("%s: text %q", tc.want, text)
		}
	}
}

func TestPostIssueThreadsUnderOriginal(t *testing.T) {
	t.Parallel()
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat.postMessage" {
			t.Errorf("path %s", r.URL.Path)
		}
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
		Token: "xoxb-ok", Channel: "C1", Kind: KindAssigned, PublicID: "PAY-1", ThreadTS: "1.2", Assignee: "Ada",
	}); err != nil {
		t.Fatal(err)
	}
	if body["thread_ts"] != "1.2" {
		t.Fatalf("thread_ts %v", body["thread_ts"])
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

func TestReactionFor(t *testing.T) {
	t.Parallel()
	if got := ReactionFor(KindAssigned); got != "eyes" {
		t.Fatalf("assigned %q", got)
	}
	if got := ReactionFor(KindResolved); got != "white_check_mark" {
		t.Fatalf("resolved %q", got)
	}
	if got := ReactionFor(KindNew); got != "" {
		t.Fatalf("new %q", got)
	}
}
