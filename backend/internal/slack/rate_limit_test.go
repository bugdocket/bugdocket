package slack

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseRetryAfter(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		raw  string
		want time.Duration
		ok   bool
	}{
		{name: "missing", want: time.Second, ok: false},
		{name: "seconds", raw: "4", want: 4 * time.Second, ok: true},
		{name: "zero becomes one second", raw: "0", want: time.Second, ok: true},
		{name: "garbage", raw: "soon", want: time.Second, ok: false},
		{name: "negative", raw: "-1", want: time.Second, ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			hdr := http.Header{}
			if tc.name != "missing" {
				hdr.Set("Retry-After", tc.raw)
			}
			got, ok := parseRetryAfter(hdr)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("got %s ok=%v, want %s ok=%v", got, ok, tc.want, tc.ok)
			}
		})
	}
	if got, ok := parseRetryAfter(nil); ok || got != time.Second {
		t.Fatalf("nil header %s ok=%v", got, ok)
	}
}

func TestPostIssueRetriesRateLimit(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "2")
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"ok": false, "error": "ratelimited"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "channel": "C9", "ts": "1.2"})
	}))
	t.Cleanup(srv.Close)
	var waited []time.Duration
	cli := testClient(t, srv, &waited)
	posted, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "C9", Kind: KindNew, PublicID: "PAY-1",
	})
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	if posted.TS != "1.2" || calls.Load() != 2 {
		t.Fatalf("posted %+v calls %d", posted, calls.Load())
	}
	if len(waited) != 1 || waited[0] != 2*time.Second {
		t.Fatalf("waits %v", waited)
	}
}

func TestPostIssueCapsRetryAfter(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "90")
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"ok": false, "error": "ratelimited"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ts": "3"})
	}))
	t.Cleanup(srv.Close)
	var waited []time.Duration
	var buf lockBuf
	cli := testClient(t, srv, &waited)
	cli.Log = slog.New(slog.NewTextHandler(&buf, nil))
	if _, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-secret", Channel: "C1", Kind: KindNew, PublicID: "PAY-1",
	}); err != nil {
		t.Fatalf("post: %v", err)
	}
	if len(waited) != 1 || waited[0] != rateLimitMaxWait {
		t.Fatalf("waits %v", waited)
	}
	text := buf.String()
	if !strings.Contains(text, "slack retry-after capped") {
		t.Fatalf("log %s", text)
	}
	if strings.Contains(text, "xoxb-secret") {
		t.Fatalf("log leaked token %s", text)
	}
}

func TestPostIssueGivesUpOnRateLimit(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "1")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"ok": false, "error": "ratelimited"})
	}))
	t.Cleanup(srv.Close)
	var waited []time.Duration
	var buf lockBuf
	cli := testClient(t, srv, &waited)
	cli.Log = slog.New(slog.NewTextHandler(&buf, nil))
	_, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "C1", Kind: KindNew, PublicID: "PAY-9",
	})
	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("got %v", err)
	}
	if calls.Load() != rateLimitAttempts {
		t.Fatalf("calls %d", calls.Load())
	}
	if len(waited) != rateLimitAttempts-1 {
		t.Fatalf("waits %v", waited)
	}
	if !strings.Contains(buf.String(), "slack rate limit gave up") {
		t.Fatalf("log %s", buf.String())
	}
}

func TestPostIssueRetriesNonJSON429(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "soon")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte("slow down"))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "ts": "9"})
	}))
	t.Cleanup(srv.Close)
	var waited []time.Duration
	var buf lockBuf
	cli := testClient(t, srv, &waited)
	cli.Log = slog.New(slog.NewTextHandler(&buf, nil))
	posted, err := cli.PostIssue(context.Background(), NotifyJob{
		Token: "xoxb-ok", Channel: "C1", Kind: KindRegression, PublicID: "PAY-2",
	})
	if err != nil || posted.TS != "9" {
		t.Fatalf("posted %+v err %v", posted, err)
	}
	if len(waited) != 1 || waited[0] != time.Second {
		t.Fatalf("waits %v", waited)
	}
	if !strings.Contains(buf.String(), "slack retry-after unparsable") {
		t.Fatalf("log %s", buf.String())
	}
}

func testClient(t *testing.T, srv *httptest.Server, waited *[]time.Duration) *Client {
	t.Helper()
	var mu sync.Mutex
	cli := New()
	cli.HTTP = srv.Client()
	cli.BaseURL = srv.URL
	cli.sleep = func(context.Context, time.Duration) bool {
		return true
	}
	if waited != nil {
		cli.sleep = func(_ context.Context, d time.Duration) bool {
			mu.Lock()
			*waited = append(*waited, d)
			mu.Unlock()
			return true
		}
	}
	return cli
}
