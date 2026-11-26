// Package slack checks Slack bot tokens against the Web API.
package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// RequiredBotScopes are the bot token scopes bugdocket needs to post, look
// up public channels, and react on the original message. Slack grants these
// on the *installed* token, not on the app's current scope list — changing
// scopes without reinstalling leaves the old grants on the existing xoxb-
// token.
var RequiredBotScopes = []string{"chat:write", "channels:read", "reactions:write"}

const defaultAPI = "https://slack.com/api"

// Client calls Slack Web API methods.
type Client struct {
	HTTP    *http.Client
	BaseURL string
	// Log receives rate-limit warnings. Nil uses slog.Default.
	Log *slog.Logger
	// sleep waits out a Retry-After. Nil uses a timer. Tests set it so they do not block.
	sleep func(context.Context, time.Duration) bool
}

// rateLimitAttempts is the total tries for one Web API call, including the first.
// A stuck Slack then holds the channel lane for at most two capped waits, not forever.
const rateLimitAttempts = 3

// rateLimitMaxWait caps Retry-After. A longer pause would stall every later post
// on that channel, so we drop this message instead.
const rateLimitMaxWait = 30 * time.Second

// New returns a Client with a 10s timeout, talking to api.slack.com.
func New() *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		BaseURL: defaultAPI,
	}
}

type apiResponse struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error"`
	BotID   string `json:"bot_id"`
	Channel string `json:"channel"`
	TS      string `json:"ts"`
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
		return c.probeRequiredScopes(ctx, token)
	}
	missing := missingScopes(have, RequiredBotScopes)
	if len(missing) == 0 {
		return nil
	}
	return missingScopesError(missing)
}

// probeRequiredScopes is used when Slack omits X-OAuth-Scopes. Each method
// is checked independently so a successful chat:write probe cannot mask a
// missing channels:read grant.
func (c *Client) probeRequiredScopes(ctx context.Context, token string) error {
	var missing []string
	ok, err := c.methodHasScope(ctx, token, "chat.postMessage", map[string]any{
		"channel": "BUGDOCKET_SCOPE_CHECK",
		"text":    "bugdocket scope check",
	}, "channel_not_found", "not_in_channel", "invalid_arguments", "invalid_channel")
	if err != nil {
		return err
	}
	if !ok {
		missing = append(missing, "chat:write")
	}
	ok, err = c.methodHasScope(ctx, token, "conversations.list", map[string]any{
		"limit": 1,
		"types": "public_channel",
	})
	if err != nil {
		return err
	}
	if !ok {
		missing = append(missing, "channels:read")
	}
	ok, err = c.methodHasScope(ctx, token, "reactions.add", map[string]any{
		"channel":   "BUGDOCKET_SCOPE_CHECK",
		"timestamp": "0",
		"name":      "eyes",
	}, "channel_not_found", "message_not_found", "invalid_arguments", "invalid_name", "bad_timestamp")
	if err != nil {
		return err
	}
	if !ok {
		missing = append(missing, "reactions:write")
	}
	if len(missing) == 0 {
		return nil
	}
	return missingScopesError(missing)
}

func (c *Client) methodHasScope(ctx context.Context, token, method string, payload map[string]any, okErrors ...string) (bool, error) {
	resp, _, err := c.call(ctx, method, token, payload)
	if err != nil {
		return false, fmt.Errorf("could not reach Slack to verify the bot token")
	}
	if resp.OK {
		return true, nil
	}
	if resp.Error == "missing_scope" {
		return false, nil
	}
	for _, e := range okErrors {
		if resp.Error == e {
			return true, nil
		}
	}
	return false, fmt.Errorf("Slack rejected the bot token (%s)", slackErr(resp.Error))
}

func missingScopesError(missing []string) error {
	list := strings.Join(missing, ", ")
	return fmt.Errorf("Slack bot token is missing %s. Add %s under Bot Token Scopes, reinstall the app, and paste the new token", list, list)
}

func (c *Client) call(ctx context.Context, method, token string, payload map[string]any) (apiResponse, http.Header, error) {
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
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			// A 429 is still a rate limit when the body is not JSON.
			if res.StatusCode == http.StatusTooManyRequests {
				return apiResponse{Error: "ratelimited"}, res.Header, nil
			}
			return apiResponse{}, res.Header, fmt.Errorf("decode Slack response: %w", err)
		}
	}
	if res.StatusCode == http.StatusTooManyRequests {
		out.Error = "ratelimited"
	}
	return out, res.Header, nil
}

// callWithRateLimit retries one method call when Slack returns 429.
// The retry wraps this call only. Repeating a whole notify after the post
// had succeeded would send a second message.
// Each attempt is bounded by the HTTP client timeout. The wait between
// attempts is not, so a short caller timeout cannot cancel Retry-After.
func (c *Client) callWithRateLimit(ctx context.Context, method, token string, payload map[string]any) (apiResponse, error) {
	var channel string
	if payload != nil {
		channel, _ = payload["channel"].(string)
	}
	for attempt := 1; attempt <= rateLimitAttempts; attempt++ {
		resp, hdr, err := c.call(ctx, method, token, payload)
		if err != nil {
			return apiResponse{}, err
		}
		if resp.Error != "ratelimited" {
			return resp, nil
		}
		wait, ok := parseRetryAfter(hdr)
		if !ok {
			raw := ""
			if hdr != nil {
				raw = hdr.Get("Retry-After")
			}
			c.log().Warn("slack retry-after unparsable", "method", method, "channel", channel, "retry_after", raw)
		}
		if wait > rateLimitMaxWait {
			c.log().Warn("slack retry-after capped", "method", method, "channel", channel, "retry_after", wait.String(), "cap", rateLimitMaxWait.String())
			wait = rateLimitMaxWait
		}
		if attempt == rateLimitAttempts {
			c.log().Warn("slack rate limit gave up", "method", method, "channel", channel, "attempts", attempt)
			return resp, nil
		}
		c.log().Warn("slack rate limited", "method", method, "channel", channel, "attempt", attempt, "retry_after", wait.String())
		if err := c.wait(ctx, wait); err != nil {
			return apiResponse{}, err
		}
	}
	return apiResponse{}, fmt.Errorf("Slack rate limited the request")
}

// parseRetryAfter reads Slack's Retry-After header (integer seconds).
// Missing or garbage values report ok=false and a one-second fallback.
// Zero is accepted but raised to one second so a retry does not tight-loop.
func parseRetryAfter(hdr http.Header) (time.Duration, bool) {
	if hdr == nil {
		return time.Second, false
	}
	raw := strings.TrimSpace(hdr.Get("Retry-After"))
	if raw == "" {
		return time.Second, false
	}
	secs, err := strconv.Atoi(raw)
	if err != nil || secs < 0 {
		return time.Second, false
	}
	if secs == 0 {
		return time.Second, true
	}
	return time.Duration(secs) * time.Second, true
}

func (c *Client) wait(ctx context.Context, d time.Duration) error {
	if c.sleep != nil {
		if c.sleep(ctx, d) {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("slack rate limit wait cancelled")
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) log() *slog.Logger {
	if c != nil && c.Log != nil {
		return c.Log
	}
	return slog.Default()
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
