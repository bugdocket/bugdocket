package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
			name:  "accepts bot with chat:write",
			token: "xoxb-good",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-OAuth-Scopes", "chat:write,channels:read")
				writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
			},
		},
		{
			name:  "falls back to chat.postMessage when scopes header is empty",
			token: "xoxb-probe",
			handler: func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/auth.test":
					writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
				case "/chat.postMessage":
					writeJSON(w, 200, map[string]any{"ok": false, "error": "channel_not_found"})
				default:
					t.Errorf("unexpected %s", r.URL.Path)
					writeJSON(w, 200, map[string]any{"ok": false, "error": "unknown_method"})
				}
			},
		},
		{
			name:  "probe reports missing_scope",
			token: "xoxb-probe-missing",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/auth.test" {
					writeJSON(w, 200, map[string]any{"ok": true, "bot_id": "B1"})
					return
				}
				writeJSON(w, 200, map[string]any{"ok": false, "error": "missing_scope"})
			},
			want: "missing chat:write",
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

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
