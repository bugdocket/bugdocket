package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bugdocket/internal/linear"
	"bugdocket/internal/slack"
	"bugdocket/internal/store"
)

func TestPreviewLinearTeamsUsesPastedKey(t *testing.T) {
	linearSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "lin_api_preview" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"message":"Authentication failed"}]}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), "teams(") {
			t.Errorf("query %s", raw)
		}
		_, _ = w.Write([]byte(`{"data":{"teams":{"nodes":[{"id":"eng","name":"Engineering"}],"pageInfo":{"hasNextPage":false,"endCursor":null}}}}`))
	}))
	t.Cleanup(linearSrv.Close)

	_, st, _ := groupingAPIServer(t)
	handler := (&Server{
		Store:     st,
		PublicURL: "https://bugs.example.com",
		Frontend:  "https://bugs.example.com",
		Linear:    &linear.Client{HTTP: linearSrv.Client(), BaseURL: linearSrv.URL},
	}).Handler()

	cookie := loginCookie(t, handler, store.AdminEmail, "password12")
	code, body := groupingJSON(t, handler, http.MethodPost, "/api/linear/teams", cookie, map[string]any{
		"linear_api_key": "lin_api_preview",
	})
	if code != http.StatusOK {
		t.Fatalf("preview: %d %s", code, body)
	}
	var teams []linear.Team
	if err := json.Unmarshal([]byte(body), &teams); err != nil {
		t.Fatal(err)
	}
	if len(teams) != 1 || teams[0].ID != "eng" || teams[0].Name != "Engineering" {
		t.Fatalf("teams %+v", teams)
	}

	code, body = groupingJSON(t, handler, http.MethodPost, "/api/linear/teams", cookie, map[string]any{
		"linear_api_key": "lin_api_nope",
	})
	if code != http.StatusBadRequest || !strings.Contains(body, "Linear rejected the API key") {
		t.Fatalf("bad key: %d %s", code, body)
	}

	code, body = groupingJSON(t, handler, http.MethodGet, "/api/linear/teams", cookie, nil)
	if code != http.StatusBadRequest || !strings.Contains(body, "add Linear under Integrations first") {
		t.Fatalf("saved key missing: %d %s", code, body)
	}
}

func TestPreviewSlackChannelsUsesPastedToken(t *testing.T) {
	slackSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer xoxb-preview" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":false,"error":"invalid_auth"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/auth.test":
			w.Header().Set("X-OAuth-Scopes", "chat:write,channels:read,reactions:write")
			_, _ = w.Write([]byte(`{"ok":true,"bot_id":"B1"}`))
		case "/conversations.list":
			_, _ = w.Write([]byte(`{"ok":true,"channels":[{"id":"C1","name":"alerts"}],"response_metadata":{"next_cursor":""}}`))
		default:
			_, _ = w.Write([]byte(`{"ok":false,"error":"unknown_method"}`))
		}
	}))
	t.Cleanup(slackSrv.Close)

	_, st, _ := groupingAPIServer(t)
	handler := (&Server{
		Store:     st,
		PublicURL: "https://bugs.example.com",
		Frontend:  "https://bugs.example.com",
		Slack:     &slack.Client{HTTP: slackSrv.Client(), BaseURL: slackSrv.URL},
	}).Handler()

	cookie := loginCookie(t, handler, store.AdminEmail, "password12")
	code, body := groupingJSON(t, handler, http.MethodPost, "/api/slack/channels", cookie, map[string]any{
		"slack_bot_token": "xoxb-preview",
	})
	if code != http.StatusOK {
		t.Fatalf("preview: %d %s", code, body)
	}
	var channels []slack.Channel
	if err := json.Unmarshal([]byte(body), &channels); err != nil {
		t.Fatal(err)
	}
	if len(channels) != 1 || channels[0].ID != "C1" || channels[0].Name != "alerts" {
		t.Fatalf("channels %+v", channels)
	}

	code, body = groupingJSON(t, handler, http.MethodPost, "/api/slack/channels", cookie, map[string]any{
		"slack_bot_token": "xoxb-bad",
	})
	if code != http.StatusBadRequest || !strings.Contains(body, "Slack rejected the bot token") {
		t.Fatalf("bad token: %d %s", code, body)
	}

	code, body = groupingJSON(t, handler, http.MethodGet, "/api/slack/channels", cookie, nil)
	if code != http.StatusBadRequest || !strings.Contains(body, "add Slack under Notifications first") {
		t.Fatalf("saved token missing: %d %s", code, body)
	}
}
