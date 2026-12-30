package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
)

const maxChannelPages = 40

// Channel is a public Slack channel the bot token can list.
type Channel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ListChannels returns public channels visible to token, sorted by name.
// Archived channels are omitted. An empty token is an error.
func (c *Client) ListChannels(ctx context.Context, token string) ([]Channel, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, fmt.Errorf("Slack bot token required")
	}
	var all []Channel
	cursor := ""
	for page := 0; page < maxChannelPages; page++ {
		payload := map[string]any{
			"limit":            200,
			"types":            "public_channel",
			"exclude_archived": true,
		}
		if cursor != "" {
			payload["cursor"] = cursor
		}
		var resp channelListResponse
		if err := c.callJSON(ctx, "conversations.list", token, payload, &resp); err != nil {
			return nil, err
		}
		if !resp.OK {
			if resp.Error == "missing_scope" {
				return nil, missingScopesError([]string{"channels:read"})
			}
			return nil, fmt.Errorf("Slack rejected the bot token (%s)", slackErr(resp.Error))
		}
		for _, ch := range resp.Channels {
			if ch.IsArchived || strings.TrimSpace(ch.ID) == "" || strings.TrimSpace(ch.Name) == "" {
				continue
			}
			all = append(all, Channel{ID: ch.ID, Name: ch.Name})
		}
		next := strings.TrimSpace(resp.ResponseMetadata.NextCursor)
		if next == "" {
			sort.Slice(all, func(i, j int) bool { return all[i].Name < all[j].Name })
			if all == nil {
				return []Channel{}, nil
			}
			return all, nil
		}
		if next == cursor {
			return nil, fmt.Errorf("could not reach Slack to list channels")
		}
		cursor = next
	}
	return nil, fmt.Errorf("could not reach Slack to list channels")
}

type channelListResponse struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	Channels []struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		IsArchived bool   `json:"is_archived"`
	} `json:"channels"`
	ResponseMetadata struct {
		NextCursor string `json:"next_cursor"`
	} `json:"response_metadata"`
}

func (c *Client) callJSON(ctx context.Context, method, token string, payload map[string]any, dest any) error {
	for attempt := 1; attempt <= rateLimitAttempts; attempt++ {
		base := c.BaseURL
		if base == "" {
			base = defaultAPI
		}
		var body io.Reader
		if payload != nil {
			b, err := json.Marshal(payload)
			if err != nil {
				return err
			}
			body = bytes.NewReader(b)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/"+method, body)
		if err != nil {
			return err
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
			return fmt.Errorf("could not reach Slack to list channels")
		}
		raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		res.Body.Close()
		if err != nil {
			return fmt.Errorf("could not reach Slack to list channels")
		}
		if res.StatusCode == http.StatusTooManyRequests {
			wait, _ := parseRetryAfter(res.Header)
			if wait > rateLimitMaxWait {
				wait = rateLimitMaxWait
			}
			if attempt == rateLimitAttempts {
				return fmt.Errorf("Slack rate limited the request")
			}
			if err := c.wait(ctx, wait); err != nil {
				return err
			}
			continue
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			return fmt.Errorf("could not reach Slack to list channels")
		}
		if err := json.Unmarshal(raw, dest); err != nil {
			return fmt.Errorf("decode Slack response: %w", err)
		}
		return nil
	}
	return fmt.Errorf("Slack rate limited the request")
}
