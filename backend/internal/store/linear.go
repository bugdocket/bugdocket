package store

import (
	"context"
	"strings"
)

// EffectiveLinearTeam returns the Linear team id and display name for a
// bugdocket team. A team override wins; otherwise the organisation default.
func EffectiveLinearTeam(orgTeamID, orgTeamName, overrideID, overrideName *string) (string, string) {
	if id := trimPtr(overrideID); id != "" {
		return id, trimPtr(overrideName)
	}
	return trimPtr(orgTeamID), trimPtr(orgTeamName)
}

func trimPtr(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

// LinearBinding is the decrypted key and effective Linear team for one bugdocket team.
type LinearBinding struct {
	APIKey   string
	TeamID   string
	TeamName string
}

// LinearBindingFor loads the org key and the effective Linear team for a bugdocket team.
func (s *Store) LinearBindingFor(ctx context.Context, orgID, teamID string) (LinearBinding, error) {
	var zero LinearBinding
	org, err := s.GetOrg(ctx, orgID)
	if err != nil {
		return zero, err
	}
	team, err := s.GetTeam(ctx, orgID, teamID)
	if err != nil {
		return zero, err
	}
	id, name := EffectiveLinearTeam(org.LinearTeamID, org.LinearTeamName, team.LinearTeamID, team.LinearTeamName)
	key := ""
	if org.LinearAPIKey != nil {
		key = strings.TrimSpace(*org.LinearAPIKey)
	}
	return LinearBinding{APIKey: key, TeamID: id, TeamName: name}, nil
}

// ClaimLinearIssue reserves the issue so only one create can call Linear.
// The claim is not a Linear id. CompleteLinearIssue replaces it, or
// ReleaseLinearClaim clears it when Linear itself did not create a ticket.
func (s *Store) ClaimLinearIssue(ctx context.Context, orgID, issueID, claim string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE issues SET linear_issue_id = $3, updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND linear_issue_id IS NULL`,
		issueID, orgID, claim)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("this issue already has a Linear issue")
	}
	return nil
}

// CompleteLinearIssue stores the Linear link for a claim. A missing claim is a conflict.
func (s *Store) CompleteLinearIssue(ctx context.Context, orgID, issueID, claim, linearID, linearURL string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE issues
		SET linear_issue_id = $4, linear_issue_url = $5, linear_created_at = now(), updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND linear_issue_id = $3`,
		issueID, orgID, claim, linearID, linearURL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("this issue already has a Linear issue")
	}
	return nil
}

// ReleaseLinearClaim drops a claim that never received a Linear ticket.
func (s *Store) ReleaseLinearClaim(ctx context.Context, orgID, issueID, claim string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE issues SET linear_issue_id = NULL, updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND linear_issue_id = $3 AND linear_issue_url IS NULL`,
		issueID, orgID, claim)
	return err
}

// AttachLinearIssue stores the Linear link once. A second attach is a conflict.
func (s *Store) AttachLinearIssue(ctx context.Context, orgID, issueID, linearID, linearURL string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE issues
		SET linear_issue_id = $3, linear_issue_url = $4, linear_created_at = now(), updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND linear_issue_id IS NULL`,
		issueID, orgID, linearID, linearURL)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return conflict("this issue already has a Linear issue")
	}
	return nil
}
