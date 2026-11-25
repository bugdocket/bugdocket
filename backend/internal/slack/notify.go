package slack

import (
	"context"
	"fmt"
	"strings"
)

// Kind is why a Slack message would fire.
type Kind string

const (
	KindNone       Kind = ""
	KindNew        Kind = "new"
	KindRegression Kind = "regression"
	KindResolved   Kind = "resolved"
	KindAssigned   Kind = "assigned"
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

// NotifyJob is a Slack post after ingest. Link is filled by the HTTP layer.
type NotifyJob struct {
	Token       string
	Channel     string
	Kind        Kind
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

// PostIssue sends a Block Kit message for a notify job.
func (c *Client) PostIssue(ctx context.Context, job NotifyJob) error {
	if job.Token == "" || job.Channel == "" {
		return nil
	}
	heading := actionHeading(job)
	fallback := heading + " " + job.PublicID
	if job.Title != "" {
		fallback += ": " + job.Title
	}
	blocks := []any{
		map[string]any{
			"type": "header",
			"text": map[string]any{"type": "plain_text", "text": truncateRunes(heading, 150), "emoji": true},
		},
	}
	title := "*" + job.PublicID + "*"
	if job.Title != "" {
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
	addField("Team", job.Team)
	addField("Service", job.Service)
	addField("Environment", job.Environment)
	addField("Release", job.Release)
	addField("Frame", job.Frame)
	addField("Assignee", job.Assignee)
	if job.Count > 0 {
		addField("Count", fmt.Sprintf("%d", job.Count))
	}
	if len(fields) > 0 {
		blocks = append(blocks, map[string]any{"type": "section", "fields": fields})
	}
	if job.Link != "" {
		blocks = append(blocks, map[string]any{
			"type": "section",
			"text": map[string]any{"type": "mrkdwn", "text": "<" + job.Link + "|Open in bugdocket>"},
		})
	}
	resp, _, err := c.call(ctx, "chat.postMessage", job.Token, map[string]any{
		"channel": job.Channel,
		"text":    fallback,
		"blocks":  blocks,
	})
	if err != nil {
		return fmt.Errorf("could not reach Slack to post")
	}
	if !resp.OK {
		return fmt.Errorf("Slack rejected the message (%s)", slackErr(resp.Error))
	}
	return nil
}

func actionHeading(job NotifyJob) string {
	switch job.Kind {
	case KindRegression:
		return "Regression"
	case KindResolved:
		return "Issue resolved"
	case KindAssigned:
		if strings.TrimSpace(job.Assignee) == "" {
			return "Issue unassigned"
		}
		return "Issue assigned"
	default:
		return "New issue"
	}
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
