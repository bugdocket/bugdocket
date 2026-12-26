package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListChannels(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations.list" {
			t.Errorf("path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer xoxb-good" {
			t.Errorf("auth %s", got)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		cursor, _ := body["cursor"].(string)
		if cursor == "" {
			writeJSON(w, 200, map[string]any{
				"ok": true,
				"channels": []map[string]any{
					{"id": "C2", "name": "zeta"},
					{"id": "C3", "name": "old", "is_archived": true},
				},
				"response_metadata": map[string]any{"next_cursor": "page2"},
			})
			return
		}
		writeJSON(w, 200, map[string]any{
			"ok": true,
			"channels": []map[string]any{
				{"id": "C1", "name": "alerts"},
			},
			"response_metadata": map[string]any{"next_cursor": ""},
		})
	}))
	t.Cleanup(srv.Close)

	cli := New()
	cli.BaseURL = srv.URL
	cli.HTTP = srv.Client()
	got, err := cli.ListChannels(context.Background(), "xoxb-good")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "alerts" || got[1].Name != "zeta" {
		t.Fatalf("channels %+v", got)
	}
}

func TestListChannelsRejectsBadToken(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": false, "error": "invalid_auth"})
	}))
	t.Cleanup(srv.Close)
	cli := New()
	cli.BaseURL = srv.URL
	cli.HTTP = srv.Client()
	_, err := cli.ListChannels(context.Background(), "xoxb-bad")
	if err == nil || !strings.Contains(err.Error(), "invalid or revoked") {
		t.Fatalf("got %v", err)
	}
}
