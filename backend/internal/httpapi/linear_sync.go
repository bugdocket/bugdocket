package httpapi

import (
	"context"
	"strings"
	"time"

	"bugdocket/internal/linear"
	"bugdocket/internal/store"

	"github.com/gin-gonic/gin"
)

const defaultLinearPoll = 30 * time.Second

func (s *Server) linearPollInterval(c *gin.Context, orgID string) time.Duration {
	if s.Store == nil || strings.TrimSpace(orgID) == "" {
		return defaultLinearPoll
	}
	org, err := s.Store.GetOrg(c.Request.Context(), orgID)
	if err != nil || org.LinearPollIntervalSeconds <= 0 {
		return defaultLinearPoll
	}
	return time.Duration(org.LinearPollIntervalSeconds) * time.Second
}

// pullLinearIssue reads one filed Linear issue and applies owner or done
// changes. Failures are logged; the Bugdocket issue is still returned.
func (s *Server) pullLinearIssue(ctx context.Context, orgID, publicID string) {
	if s.Store == nil || strings.TrimSpace(publicID) == "" {
		return
	}
	issue, err := s.Store.LinearSyncForPublicID(ctx, orgID, publicID)
	if err != nil || issue.LinearIssueURL == "" || issue.LinearIssueID == "" || issue.APIKey == "" {
		return
	}
	linearCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	snaps, err := s.linearAPI().IssuesByIDs(linearCtx, issue.APIKey, []string{issue.LinearIssueID}, nil)
	if err != nil {
		s.log().Warn("linear pull failed", "err", err, "issue", publicID)
		return
	}
	if len(snaps) == 1 {
		s.applyLinearSnapshot(ctx, orgID, snaps[0])
	}
}

func (s *Server) pushLinearIssue(ctx context.Context, orgID, publicID string) {
	if s.Store == nil || strings.TrimSpace(publicID) == "" {
		return
	}
	issue, err := s.Store.LinearSyncForPublicID(ctx, orgID, publicID)
	if err != nil || issue.LinearIssueURL == "" || issue.APIKey == "" || issue.TeamID == "" {
		return
	}
	s.markLinearBusy(issue.ID, true)
	defer s.markLinearBusy(issue.ID, false)
	linearCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := s.writeLinearIssue(linearCtx, issue); err != nil {
		s.log().Warn("linear sync dropped", "err", err, "issue", publicID)
	}
}

func (s *Server) writeLinearIssue(ctx context.Context, issue store.LinearSyncIssue) error {
	users, err := s.linearAPI().Users(ctx, issue.APIKey)
	if err != nil {
		return err
	}
	states, err := s.linearAPI().TeamStates(ctx, issue.APIKey, issue.TeamID)
	if err != nil {
		return err
	}
	snaps, err := s.linearAPI().IssuesByIDs(ctx, issue.APIKey, []string{issue.LinearIssueID}, nil)
	if err != nil {
		return err
	}
	linearType := ""
	linearEmail := ""
	if len(snaps) == 1 {
		if snaps[0].State != nil {
			linearType = snaps[0].State.Type
		}
		if snaps[0].Assignee != nil {
			linearEmail = snaps[0].Assignee.Email
		}
	}
	in := linear.UpdateInput{StateID: linear.OutboundStateID(issue.Status, linearType, states)}
	if issue.AssigneeID == nil {
		if linearEmail != "" {
			in.ClearAssignee = true
		}
	} else if user, ok := linear.UserByEmail(users, issue.AssigneeEmail); ok {
		if !strings.EqualFold(linearEmail, issue.AssigneeEmail) {
			id := user.ID
			in.AssigneeID = &id
		}
	}
	if in.StateID == "" && in.AssigneeID == nil && !in.ClearAssignee {
		if len(snaps) == 1 {
			return s.Store.MarkLinearSynced(ctx, issue.ID, snaps[0].UpdatedAt)
		}
		return nil
	}
	updated, err := s.linearAPI().UpdateIssue(ctx, issue.APIKey, issue.LinearIssueID, in)
	if err != nil {
		return err
	}
	return s.Store.MarkLinearSynced(ctx, issue.ID, updated.UpdatedAt)
}

func (s *Server) applyLinearSnapshot(ctx context.Context, orgID string, snap linear.IssueSnapshot) {
	issue, err := s.Store.LinearSyncForLinearID(ctx, orgID, snap.ID)
	if err != nil {
		return
	}
	if s.isLinearBusy(issue.ID) {
		s.pushLinearIssue(ctx, orgID, issue.PublicID)
		return
	}
	linearType := ""
	if snap.State != nil {
		linearType = snap.State.Type
	}
	linearEmail := ""
	if snap.Assignee != nil {
		linearEmail = snap.Assignee.Email
	}
	wantResolved := linear.LinearDone(linearType)
	localDone := linear.BugdocketDone(issue.Status)
	sameDone := wantResolved == localDone
	sameOwner := sameLinearOwner(issue, linearEmail)
	if sameDone && sameOwner {
		_ = s.Store.MarkLinearSynced(ctx, issue.ID, snap.UpdatedAt)
		return
	}
	if localWins(issue, snap.UpdatedAt) {
		s.pushLinearIssue(ctx, orgID, issue.PublicID)
		return
	}
	if err := s.Store.ApplyLinearInbound(ctx, issue, wantResolved, linearEmail, snap.UpdatedAt); err != nil {
		s.log().Warn("linear inbound dropped", "err", err, "issue", issue.PublicID)
	}
}

func sameLinearOwner(issue store.LinearSyncIssue, linearEmail string) bool {
	local := strings.TrimSpace(issue.AssigneeEmail)
	remote := strings.TrimSpace(linearEmail)
	if local == "" && remote == "" {
		return true
	}
	if local == "" || remote == "" {
		return false
	}
	return strings.EqualFold(local, remote)
}

func localWins(issue store.LinearSyncIssue, linearUpdated time.Time) bool {
	if issue.LinearSyncedAt == nil {
		return issue.UpdatedAt.After(linearUpdated)
	}
	localChanged := issue.UpdatedAt.After(*issue.LinearSyncedAt)
	linearChanged := issue.LinearUpdatedAt == nil || linearUpdated.After(*issue.LinearUpdatedAt)
	if localChanged && linearChanged {
		return issue.UpdatedAt.After(linearUpdated)
	}
	return localChanged && !linearChanged
}

func (s *Server) markLinearBusy(issueID string, busy bool) {
	if busy {
		s.linearBusy.Store(issueID, struct{}{})
		return
	}
	s.linearBusy.Delete(issueID)
}

func (s *Server) isLinearBusy(issueID string) bool {
	_, ok := s.linearBusy.Load(issueID)
	return ok
}

func (s *Server) pushLinearIssues(ctx context.Context, orgID string, publicIDs []string) {
	for _, id := range publicIDs {
		s.pushLinearIssue(ctx, orgID, id)
	}
}

func linearPatchNeedsSync(p store.IssuePatch) bool {
	if p.HasAssignee {
		return true
	}
	if p.Status == nil {
		return false
	}
	switch strings.TrimSpace(*p.Status) {
	case "open", "resolved", "archived":
		return true
	default:
		return false
	}
}

func (s *Server) fillLinearCreate(ctx context.Context, bind store.LinearBinding, issue store.Issue, in *linear.CreateInput) {
	if in == nil {
		return
	}
	if issue.AssigneeID != nil {
		email, err := s.Store.UserEmail(ctx, *issue.AssigneeID)
		if err == nil {
			users, uerr := s.linearAPI().Users(ctx, bind.APIKey)
			if uerr == nil {
				if user, ok := linear.UserByEmail(users, email); ok {
					in.AssigneeID = user.ID
				}
			}
		}
	}
	if issue.Status == "resolved" || issue.Status == "archived" {
		states, err := s.linearAPI().TeamStates(ctx, bind.APIKey, bind.TeamID)
		if err == nil {
			in.StateID = linear.StateIDForStatus(issue.Status, states)
		}
	}
}
