// Package slack checks Slack bot tokens against the Web API.
package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RequiredBotScopes are the bot token scopes bugdocket needs to post.
var RequiredBotScopes = []string{"chat:write"}

const defaultAPI = "https://slack.com/api"

// Client calls Slack Web API methods.
type Client struct {
	HTTP    *http.Client
	BaseURL string
}

// New returns a Client with a 10s timeout, talking to api.slack.com.
func New() *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		BaseURL: defaultAPI,
	}
}

type apiResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
	BotID string `json:"bot_id"`
}

// CheckBotToken verifies token is a bot token with RequiredBotScopes.
// An empty token is valid (Slack disconnected). The token is not stored here.
func (c *Client) CheckBotToken(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	if !strings.HasPrefix(token, "xoxb-") {
		return fmt.Errorf("use a Bot User OAuth Token (starts with xoxb-)")
	}

	resp, hdr, err := c.call(ctx, "auth.test", token, nil)
	if err != nil {
		return fmt.Errorf("could not reach Slack to verify the bot token")
	}
	if !resp.OK {
		return fmt.Errorf("Slack rejected the bot token (%s)", slackErr(resp.Error))
	}
	if resp.BotID == "" {
		return fmt.Errorf("this is not a bot token; paste the Bot User OAuth Token from OAuth & Permissions")
	}

	have := parseScopes(hdr.Get("X-OAuth-Scopes"))
	if len(have) == 0 {
		return c.probeChatWrite(ctx, token)
	}
	missing := missingScopes(have, RequiredBotScopes)
	if len(missing) == 0 {
		return nil
	}
	return missingScopesError(missing)
}

func (c *Client) probeChatWrite(ctx context.Context, token string) error {
	resp, _, err := c.call(ctx, "chat.postMessage", token, map[string]string{
		"channel": "BUGDOCKET_SCOPE_CHECK",
		"text":    "bugdocket scope check",
	})
	if err != nil {
		return fmt.Errorf("could not reach Slack to verify the bot token")
	}
	if resp.OK {
		return nil
	}
	switch resp.Error {
	case "missing_scope":
		return missingScopesError(RequiredBotScopes)
	case "channel_not_found", "not_in_channel", "invalid_arguments", "invalid_channel":
		return nil
	default:
		return fmt.Errorf("Slack rejected the bot token (%s)", slackErr(resp.Error))
	}
}

func missingScopesError(missing []string) error {
	list := strings.Join(missing, ", ")
	return fmt.Errorf("Slack bot token is missing %s. Add %s under Bot Token Scopes, reinstall the app, and paste the new token", list, list)
}

func (c *Client) call(ctx context.Context, method, token string, payload map[string]string) (apiResponse, http.Header, error) {
	base := c.BaseURL
	if base == "" {
		base = defaultAPI
	}
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return apiResponse{}, nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/"+method, body)
	if err != nil {
		return apiResponse{}, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return apiResponse{}, nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return apiResponse{}, nil, err
	}
	var out apiResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		return apiResponse{}, nil, fmt.Errorf("decode Slack response: %w", err)
	}
	return out, res.Header, nil
}

func parseScopes(header string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, p := range strings.Split(header, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out[p] = struct{}{}
	}
	return out
}

func missingScopes(have map[string]struct{}, need []string) []string {
	var missing []string
	for _, s := range need {
		if _, ok := have[s]; !ok {
			missing = append(missing, s)
		}
	}
	return missing
}

func slackErr(code string) string {
	switch code {
	case "invalid_auth", "not_authed", "token_revoked", "token_expired":
		return "invalid or revoked"
	case "account_inactive":
		return "workspace inactive"
	case "":
		return "unknown error"
	default:
		return code
	}
}
