package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCheckBotToken(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		token   string
		handler http.HandlerFunc
		want    string
	}{
		{
			name:  "empty is ok",
			token: "",
			want:  "",
		},
		{
			name:  "rejects user tokens",
			token: "xoxp-not-a-bot",
			want:  "Bot User OAuth Token",
		},
		{
			name:  "rejects invalid auth",
			token: "xoxb-bad",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/auth.test" {
					t.Errorf("path %s", r.URL.Path)
				}
				writeJSON(w, 200, map[string]any{"ok": false, "error": "invalid_auth"})
			},
			want: "invalid or revoked",
		},
		{
			name:  "rejects non-bot token",
			token: "xoxb-user-shaped",
			handler: func(w http.ResponseWriter, r *http.Request) {
				writeJSON(w, 200, map[string]any{"ok": true, "user_id": "U1"})
			},
			want: "not a bot token",
		},
		{
			name:  "rejects missing chat:write",
			token: "xoxb-no-chat",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-OAuth-Scopes", "channels:read,identify")
				writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
			},
			want: "missing chat:write",
		},
		{
			name:  "does not treat chat:write.public as chat:write",
			token: "xoxb-public-only",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-OAuth-Scopes", "chat:write.public")
				writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
			},
			want: "missing chat:write",
		},
		{
			name:  "rejects missing channels:read",
			token: "xoxb-no-channels",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-OAuth-Scopes", "chat:write")
				writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
			},
			want: "missing channels:read",
		},
		{
			name:  "rejects missing reactions:write",
			token: "xoxb-no-reactions",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-OAuth-Scopes", "chat:write,channels:read")
				writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
			},
			want: "missing reactions:write",
		},
		{
			name:  "accepts bot with required scopes",
			token: "xoxb-good",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-OAuth-Scopes", "chat:write,channels:read,reactions:write")
				writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
			},
		},
		{
			name:  "falls back to method probes when scopes header is empty",
			token: "xoxb-probe",
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/auth.test":
					writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
				case "/chat.postMessage":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				case "/conversations.list":
					writeJSON(w, 200, map[string]any{"ok": true, "channels": []any{}})
				case "/reactions.add":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				default:
					t.Errorf("unexpected %s", r.URL.Path)
					writeJSON(w, 200, map[string]any{"ok": false, "error": "unknown_method"})
				}
			},
		},
		{
			name:  "probe reports missing chat:write",
			token: "xoxb-probe-missing-chat",
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/auth.test":
					writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
				case "/chat.postMessage":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "missing_scope"})
				case "/conversations.list":
					writeJSON(w, 200, map[string]any{"ok": true, "channels": []any{}})
				case "/reactions.add":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				default:
					writeJSON(w, 200, map[string]any{"ok": false, "error": "unknown_method"})
				}
			},
			want: "missing chat:write",
		},
		{
			name:  "probe reports missing channels:read even when chat:write works",
			token: "xoxb-probe-missing-channels",
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/auth.test":
					writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
				case "/chat.postMessage":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				case "/conversations.list":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "missing_scope"})
				case "/reactions.add":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				default:
					writeJSON(w, 200, map[string]any{"ok": false, "error": "unknown_method"})
				}
			},
			want: "missing channels:read",
		},
		{
			name:  "probe reports missing reactions:write",
			token: "xoxb-probe-missing-reactions",
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/auth.test":
					writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
				case "/chat.postMessage":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				case "/conversations.list":
					writeJSON(w, 200, map[string]any{"ok": true, "channels": []any{}})
				case "/reactions.add":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "missing_scope"})
				default:
					writeJSON(w, 200, map[string]any{"ok": false, "error": "unknown_method"})
				}
			},
			want: "missing reactions:write",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cli := New()
			if tc.handler != nil {
				srv := httptest.NewServer(tc.handler)
				t.Cleanup(srv.Close)
				cli.HTTP = srv.Client()
				cli.BaseURL = srv.URL
			}
			err := cli.CheckBotToken(context.Background(), tc.token)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}

func TestNewTalksToSlackAPI(t *testing.T) {
	t.Parallel()
	cli := New()
	if cli.BaseURL != defaultAPI {
		t.Fatalf("BaseURL %q", cli.BaseURL)
	}
}

func TestCheckBotTokenUnreachable(t *testing.T) {
	t.Parallel()
	cli := New()
	cli.BaseURL = "http://127.0.0.1:1"
	cli.HTTP = &http.Client{Timeout: 200 * time.Millisecond}
	err := cli.CheckBotToken(context.Background(), "xoxb-x")
	if err == nil || !strings.Contains(err.Error(), "could not reach Slack") {
		t.Fatalf("got %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
