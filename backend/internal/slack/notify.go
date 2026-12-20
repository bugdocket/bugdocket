package slack

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Kind is why a Slack message would fire.
type Kind string

const (
	KindNone       Kind = ""
	KindNew        Kind = "new"
	KindRegression Kind = "regression"
	KindResolved   Kind = "resolved"
	KindUnresolved Kind = "unresolved"
	KindAssigned   Kind = "assigned"
	KindUnassigned Kind = "unassigned"
	KindMuted      Kind = "muted"
	KindUnmuted    Kind = "unmuted"
)

// DecisionInput is the ingest snapshot used to decide whether to post.
type DecisionInput struct {
	Token     string
	Channel   string
	Quiet     []string
	EventEnv  string
	Status    string
	Created   bool
	Regressed bool
	PrevEnvs  []string
}

// Decide returns whether this ingest should post, and why.
func Decide(in DecisionInput) Kind {
	if strings.TrimSpace(in.Token) == "" || strings.TrimSpace(in.Channel) == "" {
		return KindNone
	}
	if in.Status == "muted" {
		return KindNone
	}
	if envQuiet(in.EventEnv, in.Quiet) {
		return KindNone
	}
	if in.Created {
		return KindNew
	}
	if in.Regressed {
		return KindRegression
	}
	if !anyEligible(in.PrevEnvs, in.Quiet) {
		return KindNew
	}
	return KindNone
}

func envQuiet(env string, quiet []string) bool {
	for _, q := range quiet {
		if strings.EqualFold(strings.TrimSpace(q), strings.TrimSpace(env)) {
			return true
		}
	}
	return false
}

func anyEligible(envs []string, quiet []string) bool {
	for _, e := range envs {
		if !envQuiet(e, quiet) {
			return true
		}
	}
	return false
}

// NotifyJob is a Slack post after ingest or an issue action. Link is filled
// by the HTTP layer. ThreadTS is the original ingest message, when we have it.
type NotifyJob struct {
	Token       string
	Channel     string
	Kind        Kind
	IssueID     string
	PublicID    string
	Title       string
	Team        string
	Service     string
	Environment string
	Release     string
	Frame       string
	Count       int64
	Assignee    string
	Link        string
	ThreadTS    string
	MuteUntil   *time.Time
	Fields      []string
}

// PostResult is the Slack channel id and message ts from chat.postMessage.
type PostResult struct {
	Channel string
	TS      string
}

func isThreadAction(kind Kind) bool {
	switch kind {
	case KindResolved, KindUnresolved, KindAssigned, KindUnassigned, KindMuted, KindUnmuted:
		return true
	default:
		return false
	}
}

// ReactionChange is the emoji to add or remove on the original ingest message.
func ReactionChange(kind Kind) (name string, add bool) {
	switch kind {
	case KindAssigned:
		return "eyes", true
	case KindUnassigned:
		return "eyes", false
	case KindResolved:
		return "white_check_mark", true
	case KindUnresolved:
		return "white_check_mark", false
	case KindMuted:
		return "mute", true
	case KindUnmuted:
		return "mute", false
	default:
		return "", false
	}
}

// IssueURL is the SPA issue page. Frontend origin wins; PUBLIC_URL is fallback.
func IssueURL(frontend, publicURL, publicID string) string {
	base := strings.TrimRight(strings.TrimSpace(frontend), "/")
	if base == "" {
		base = strings.TrimRight(strings.TrimSpace(publicURL), "/")
	}
	if base == "" || publicID == "" {
		return ""
	}
	return base + "/issues/" + publicID
}

// PostIssue sends a Block Kit message for a notify job. Resolve, unresolve,
// assign, unassign, mute, and unmute are short thread replies under ThreadTS;
// they do not post a new top-level message.
func (c *Client) PostIssue(ctx context.Context, job NotifyJob) (PostResult, error) {
	if job.Token == "" || job.Channel == "" {
		return PostResult{}, nil
	}
	if isThreadAction(job.Kind) {
		return c.postThreadAction(ctx, job)
	}
	return c.postIssueCard(ctx, job)
}

func (c *Client) postThreadAction(ctx context.Context, job NotifyJob) (PostResult, error) {
	if job.ThreadTS == "" {
		return PostResult{}, nil
	}
	text := actionText(job)
	fallback := text
	if job.Link != "" && job.PublicID != "" {
		text += " · <" + job.Link + "|" + job.PublicID + ">"
	}
	return c.postMessage(ctx, job.Token, map[string]any{
		"channel":   job.Channel,
		"thread_ts": job.ThreadTS,
		"text":      fallback,
		"blocks": []any{
			map[string]any{
				"type": "section",
				"text": map[string]any{"type": "mrkdwn", "text": text},
			},
		},
	})
}

func (c *Client) postIssueCard(ctx context.Context, job NotifyJob) (PostResult, error) {
	heading := actionHeading(job)
	fallback := heading + " " + job.PublicID
	if HasMessageField(job.Fields, FieldTitle) && job.Title != "" {
		fallback += ": " + job.Title
	}
	blocks := []any{
		map[string]any{
			"type": "header",
			"text": map[string]any{"type": "plain_text", "text": truncateRunes(heading, 150), "emoji": true},
		},
	}
	title := "*" + job.PublicID + "*"
	if HasMessageField(job.Fields, FieldTitle) && job.Title != "" {
		title += "\n" + job.Title
	}
	blocks = append(blocks, map[string]any{
		"type": "section",
		"text": map[string]any{"type": "mrkdwn", "text": title},
	})
	var fields []any
	addField := func(label, value string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		fields = append(fields, map[string]any{
			"type": "mrkdwn",
			"text": "*" + label + "*\n" + value,
		})
	}
	if HasMessageField(job.Fields, FieldTeam) {
		addField("Team", job.Team)
	}
	if HasMessageField(job.Fields, FieldService) {
		addField("Service", job.Service)
	}
	if HasMessageField(job.Fields, FieldEnvironment) {
		addField("Environment", job.Environment)
	}
	if HasMessageField(job.Fields, FieldRelease) {
		addField("Release", job.Release)
	}
	if HasMessageField(job.Fields, FieldFrame) {
		addField("Frame", job.Frame)
	}
	if HasMessageField(job.Fields, FieldAssignee) {
		addField("Assignee", job.Assignee)
	}
	if HasMessageField(job.Fields, FieldCount) && job.Count > 0 {
		addField("Count", fmt.Sprintf("%d", job.Count))
	}
	if len(fields) > 0 {
		blocks = append(blocks, map[string]any{"type": "section", "fields": fields})
	}
	if HasMessageField(job.Fields, FieldLink) && job.Link != "" {
		blocks = append(blocks, map[string]any{
			"type": "section",
			"text": map[string]any{"type": "mrkdwn", "text": "<" + job.Link + "|Open in bugdocket>"},
		})
	}
	return c.postMessage(ctx, job.Token, map[string]any{
		"channel": job.Channel,
		"text":    fallback,
		"blocks":  blocks,
	})
}

func (c *Client) postMessage(ctx context.Context, token string, payload map[string]any) (PostResult, error) {
	resp, err := c.callWithRateLimit(ctx, "chat.postMessage", token, payload)
	if err != nil {
		if ctx.Err() != nil {
			return PostResult{}, err
		}
		return PostResult{}, fmt.Errorf("could not reach Slack to post")
	}
	if resp.Error == "ratelimited" {
		return PostResult{}, fmt.Errorf("Slack rate limited the message")
	}
	if !resp.OK {
		return PostResult{}, fmt.Errorf("Slack rejected the message (%s)", slackErr(resp.Error))
	}
	return PostResult{Channel: resp.Channel, TS: resp.TS}, nil
}

func react(ctx context.Context, c *Client, method, token, channel, timestamp, name, okErr string) error {
	if token == "" || channel == "" || timestamp == "" || name == "" {
		return nil
	}
	resp, err := c.callWithRateLimit(ctx, method, token, map[string]any{
		"channel":   channel,
		"timestamp": timestamp,
		"name":      name,
	})
	if err != nil {
		if ctx.Err() != nil {
			return err
		}
		return fmt.Errorf("could not reach Slack to update a reaction")
	}
	if resp.OK || resp.Error == okErr {
		return nil
	}
	return fmt.Errorf("Slack rejected the reaction (%s)", slackErr(resp.Error))
}

// AddReaction puts an emoji on a message. already_reacted is success.
func (c *Client) AddReaction(ctx context.Context, token, channel, timestamp, name string) error {
	return react(ctx, c, "reactions.add", token, channel, timestamp, name, "already_reacted")
}

// RemoveReaction takes an emoji off a message. no_reaction is success.
func (c *Client) RemoveReaction(ctx context.Context, token, channel, timestamp, name string) error {
	return react(ctx, c, "reactions.remove", token, channel, timestamp, name, "no_reaction")
}

func actionHeading(job NotifyJob) string {
	if job.Kind == KindRegression {
		return "Regression"
	}
	return "New issue"
}

func actionText(job NotifyJob) string {
	switch job.Kind {
	case KindResolved:
		return "Resolved"
	case KindUnresolved:
		return "Reopened"
	case KindAssigned:
		if name := strings.TrimSpace(job.Assignee); name != "" {
			return "Assigned to " + name
		}
		return "Assigned"
	case KindUnassigned:
		return "Unassigned"
	case KindMuted:
		return muteText(job.MuteUntil, time.Now().UTC())
	case KindUnmuted:
		return "Unmuted"
	default:
		return ""
	}
}

func muteText(until *time.Time, now time.Time) string {
	if until == nil {
		return "Muted forever"
	}
	d := until.Sub(now)
	switch {
	case nearDuration(d, time.Hour):
		return "Muted for 1 hour"
	case nearDuration(d, 4*time.Hour):
		return "Muted for 4 hours"
	case nearDuration(d, 24*time.Hour):
		return "Muted for 1 day"
	case nearDuration(d, 7*24*time.Hour):
		return "Muted for 1 week"
	default:
		return "Muted until " + until.UTC().Format("2 Jan 2006, 15:04 UTC")
	}
}

func nearDuration(got, want time.Duration) bool {
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	return diff < 2*time.Minute
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
