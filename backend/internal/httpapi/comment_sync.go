package httpapi

import (
	"context"
	"strings"
	"time"

	"bugdocket/internal/slack"
	"bugdocket/internal/store"
)

func commentAuthor(u store.User) string {
	if name := strings.TrimSpace(u.Name); name != "" {
		return name
	}
	return strings.TrimSpace(u.Email)
}

func linearCommentBody(author, publicID, link, body string) string {
	var b strings.Builder
	b.WriteString("From Bugdocket")
	if author != "" {
		b.WriteString(" · ")
		b.WriteString(author)
	}
	b.WriteString("\n\n")
	b.WriteString(strings.TrimSpace(body))
	if link != "" && publicID != "" {
		b.WriteString("\n\n[")
		b.WriteString(publicID)
		b.WriteString("](")
		b.WriteString(link)
		b.WriteString(")")
	}
	return b.String()
}

// pushIssueComment copies a saved comment to Slack and Linear when those
// destinations are enabled. Failures are logged; the comment itself stays.
func (s *Server) pushIssueComment(ctx context.Context, u store.User, publicID string, entry store.HistoryEntry) {
	if s.Store == nil || entry.Body == nil {
		return
	}
	author := commentAuthor(u)
	push, err := s.Store.CommentPushFor(ctx, u, publicID, author, *entry.Body)
	if err != nil {
		s.log().Warn("comment outbound lookup failed", "err", err, "issue", publicID)
		return
	}
	if push.Slack != nil {
		s.notifySlack(push.Slack)
	}
	if push.LinearKey == "" || push.LinearIssueID == "" {
		return
	}
	link := slack.IssueURL(s.Frontend, s.PublicURL, push.PublicID)
	body := linearCommentBody(author, push.PublicID, link, *entry.Body)
	linearCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := s.linearAPI().CreateComment(linearCtx, push.LinearKey, push.LinearIssueID, body); err != nil {
		s.log().Warn("linear comment dropped", "err", err, "issue", publicID)
	}
}
