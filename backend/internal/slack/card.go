package slack

import (
	"fmt"
	"strings"
)

const (
	colorNew        = "#E01E5A"
	colorRegression = "#ECB22E"
)

func issueCardPayload(job NotifyJob) map[string]any {
	heading := actionHeading(job)
	fallback := heading + " " + job.PublicID
	if HasMessageField(job.Fields, FieldTitle) && job.Title != "" {
		fallback += ": " + job.Title
	}
	return map[string]any{
		"channel": job.Channel,
		"text":    fallback,
		"attachments": []any{
			map[string]any{
				"color":  issueCardColor(job),
				"blocks": issueCardBlocks(job),
			},
		},
	}
}

func issueCardColor(job NotifyJob) string {
	if job.Kind == KindRegression {
		return colorRegression
	}
	return colorNew
}

func issueCardBlocks(job NotifyJob) []any {
	heading := actionHeading(job)
	blocks := []any{
		map[string]any{
			"type": "header",
			"text": map[string]any{"type": "plain_text", "text": truncateRunes(heading, 150), "emoji": true},
		},
	}
	title := "*" + escapeMrkdwn(job.PublicID) + "*"
	if HasMessageField(job.Fields, FieldTitle) && job.Title != "" {
		title += "\n" + formatIssueTitle(job.Title)
	}
	blocks = append(blocks, map[string]any{
		"type": "section",
		"text": map[string]any{"type": "mrkdwn", "text": title},
	})
	if fields := issueCardFields(job); len(fields) > 0 {
		blocks = append(blocks, map[string]any{"type": "divider"})
		blocks = append(blocks, map[string]any{"type": "section", "fields": fields})
	}
	if HasMessageField(job.Fields, FieldLink) && job.Link != "" {
		blocks = append(blocks, map[string]any{
			"type": "actions",
			"elements": []any{
				map[string]any{
					"type": "button",
					"text": map[string]any{"type": "plain_text", "text": "Open in bugdocket", "emoji": true},
					"url":  job.Link,
				},
			},
		})
	}
	return blocks
}

func issueCardFields(job NotifyJob) []any {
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
		addField("Team", escapeMrkdwn(job.Team))
	}
	if HasMessageField(job.Fields, FieldService) {
		addField("Service", escapeMrkdwn(job.Service))
	}
	if HasMessageField(job.Fields, FieldEnvironment) {
		addField("Environment", escapeMrkdwn(job.Environment))
	}
	if HasMessageField(job.Fields, FieldRelease) {
		addField("Release", escapeMrkdwn(job.Release))
	}
	if HasMessageField(job.Fields, FieldFrame) {
		addField("Frame", codeMrkdwn(job.Frame))
	}
	if HasMessageField(job.Fields, FieldAssignee) {
		addField("Assignee", escapeMrkdwn(job.Assignee))
	}
	if HasMessageField(job.Fields, FieldCount) && job.Count > 0 {
		addField("Count", fmt.Sprintf("%d", job.Count))
	}
	return fields
}

func formatIssueTitle(title string) string {
	title = strings.TrimSpace(title)
	kind, msg, ok := strings.Cut(title, ": ")
	if ok && kind != "" && msg != "" && !strings.Contains(kind, " ") {
		return codeMrkdwn(kind) + "\n" + escapeMrkdwn(msg)
	}
	return escapeMrkdwn(title)
}

func escapeMrkdwn(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

func codeMrkdwn(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "`", "'")
	return "`" + escapeMrkdwn(s) + "`"
}
