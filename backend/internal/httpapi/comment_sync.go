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

func linearCommentAttribution(name, email string) string {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	switch {
	case name != "" && email != "":
		return "From " + name + " (" + email + ") via Bugdocket"
	case name != "":
		return "From " + name + " via Bugdocket"
	case email != "":
		return "From " + email + " via Bugdocket"
	default:
		return "From Bugdocket"
	}
}

func linearCommentBody(name, email, publicID, link, body string) string {
	var b strings.Builder
	b.WriteString(linearCommentAttribution(name, email))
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
	s.pushLinearComment(ctx, publicID, entry, push, u.Name, u.Email, edited)
}

func (s *Server) pushLinearComment(ctx context.Context, publicID string, entry store.HistoryEntry, push store.CommentPush, name, email string, edited bool) {
	if edited {
		if authorName, authorEmail, err := s.Store.CommentAuthor(ctx, entry.ID); err != nil {
			s.log().Warn("comment author lookup failed", "err", err, "issue", publicID)
		} else {
			name, email = authorName, authorEmail
		}
	}
	link := slack.IssueURL(s.Frontend, s.PublicURL, push.PublicID)
	body := linearCommentBody(name, email, push.PublicID, link, *entry.Body)
	linearCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if edited && s.updateExistingLinearComment(linearCtx, publicID, entry.ID, push.LinearKey, body) {
		return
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

// updateExistingLinearComment reports whether an edit was applied to a stored
// Linear comment. A missing id means the original copy never landed, so the
// caller should create a new comment instead.
func (s *Server) updateExistingLinearComment(ctx context.Context, publicID, entryID, key, body string) bool {
	linearID, err := s.Store.CommentLinearID(ctx, entryID)
	if err != nil {
		s.log().Warn("linear comment id lookup failed", "err", err, "issue", publicID)
		return true
	}
	if linearID == "" {
		return false
	}
	if err := s.linearAPI().UpdateComment(ctx, key, linearID, body); err != nil {
		s.log().Warn("linear comment update dropped", "err", err, "issue", publicID)
	}
	return true
}
