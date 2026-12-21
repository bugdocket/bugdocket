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
	s.syncIssueComment(ctx, u, publicID, entry, false)
}

// pushIssueCommentEdit posts a Slack thread reply for the edit and updates
// the original Linear comment when those destinations are enabled.
func (s *Server) pushIssueCommentEdit(ctx context.Context, u store.User, publicID string, entry store.HistoryEntry) {
	s.syncIssueComment(ctx, u, publicID, entry, true)
}

func (s *Server) syncIssueComment(ctx context.Context, u store.User, publicID string, entry store.HistoryEntry, edited bool) {
	if s.Store == nil || entry.Body == nil {
		return
	}
	slackAuthor := commentAuthor(u)
	push, err := s.Store.CommentPushFor(ctx, u, publicID, slackAuthor, *entry.Body, edited)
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
	linearAuthor := slackAuthor
	if edited {
		if name, err := s.Store.CommentAuthorLabel(ctx, entry.ID); err != nil {
			s.log().Warn("comment author lookup failed", "err", err, "issue", publicID)
		} else if name != "" {
			linearAuthor = name
		}
	}
	link := slack.IssueURL(s.Frontend, s.PublicURL, push.PublicID)
	body := linearCommentBody(linearAuthor, push.PublicID, link, *entry.Body)
	linearCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if edited {
		linearID, err := s.Store.CommentLinearID(ctx, entry.ID)
		if err != nil {
			s.log().Warn("linear comment id lookup failed", "err", err, "issue", publicID)
			return
		}
		if linearID != "" {
			if err := s.linearAPI().UpdateComment(linearCtx, push.LinearKey, linearID, body); err != nil {
				s.log().Warn("linear comment update dropped", "err", err, "issue", publicID)
			}
			return
		}
	}
	id, err := s.linearAPI().CreateComment(linearCtx, push.LinearKey, push.LinearIssueID, body)
	if err != nil {
		s.log().Warn("linear comment dropped", "err", err, "issue", publicID)
		return
	}
	if err := s.Store.SaveCommentLinearID(ctx, entry.ID, id); err != nil {
		s.log().Warn("linear comment id not stored", "err", err, "issue", publicID)
	}
}
