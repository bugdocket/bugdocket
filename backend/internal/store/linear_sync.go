package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// LinearSyncIssue is the filed Linear link and local owner/status for one issue.
type LinearSyncIssue struct {
	ID              string
	PublicID        string
	OrganisationID  string
	ProjectID       *string
	Status          string
	AssigneeID      *string
	AssigneeEmail   string
	LinearIssueID   string
	LinearIssueURL  string
	APIKey          string
	TeamID          string
	UpdatedAt       time.Time
	LinearSyncedAt  *time.Time
	LinearUpdatedAt *time.Time
}

// LinearPollOrg is an organisation that can poll Linear.
type LinearPollOrg struct {
	ID        string
	APIKey    string
	PollAfter *time.Time
}

// LinearSyncForPublicID loads the filed Linear issue for outbound sync.
func (s *Store) LinearSyncForPublicID(ctx context.Context, orgID, publicID string) (LinearSyncIssue, error) {
	return s.scanLinearSync(ctx, `
		WHERE i.organisation_id = $1 AND i.public_id = $2`, orgID, publicID)
}

// LinearSyncForLinearID loads a filed issue by Linear id.
func (s *Store) LinearSyncForLinearID(ctx context.Context, orgID, linearID string) (LinearSyncIssue, error) {
	return s.scanLinearSync(ctx, `
		WHERE i.organisation_id = $1 AND i.linear_issue_id = $2`, orgID, linearID)
}

func (s *Store) scanLinearSync(ctx context.Context, where string, args ...any) (LinearSyncIssue, error) {
	var zero LinearSyncIssue
	var key *string
	var teamID, overrideID *string
	var assigneeEmail *string
	var linearID, linearURL *string
	err := s.pool.QueryRow(ctx, `
		SELECT i.id, i.public_id, i.organisation_id, i.project_id, i.status, i.assignee_id, u.email,
			i.linear_issue_id, i.linear_issue_url, o.linear_api_key,
			o.linear_team_id, t.linear_team_id, i.updated_at, i.linear_synced_at, i.linear_updated_at
		FROM issues i
		JOIN organisations o ON o.id = i.organisation_id
		LEFT JOIN projects p ON p.id = i.project_id
		LEFT JOIN teams t ON t.id = p.team_id
		LEFT JOIN users u ON u.id = i.assignee_id
		`+where, args...).Scan(
		&zero.ID, &zero.PublicID, &zero.OrganisationID, &zero.ProjectID, &zero.Status, &zero.AssigneeID, &assigneeEmail,
		&linearID, &linearURL, &key,
		&teamID, &overrideID, &zero.UpdatedAt, &zero.LinearSyncedAt, &zero.LinearUpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LinearSyncIssue{}, ErrNotFound
	}
	if err != nil {
		return LinearSyncIssue{}, err
	}
	if key != nil {
		plain, err := s.openSecret(*key)
		if err != nil {
			return LinearSyncIssue{}, err
		}
		zero.APIKey = strings.TrimSpace(plain)
	}
	zero.TeamID, _ = EffectiveLinearTeam(teamID, nil, overrideID, nil)
	zero.AssigneeEmail = strings.TrimSpace(deref(assigneeEmail))
	zero.LinearIssueID = strings.TrimSpace(deref(linearID))
	zero.LinearIssueURL = strings.TrimSpace(deref(linearURL))
	if strings.HasPrefix(zero.LinearIssueID, "pending:") {
		zero.LinearIssueID = ""
		zero.LinearIssueURL = ""
	}
	return zero, nil
}

// ListLinearPollOrgs returns organisations that have a Linear API key.
func (s *Store) ListLinearPollOrgs(ctx context.Context) ([]LinearPollOrg, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, linear_api_key, linear_poll_after
		FROM organisations
		WHERE linear_api_key IS NOT NULL AND linear_api_key <> ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LinearPollOrg
	for rows.Next() {
		var org LinearPollOrg
		var key string
		if err := rows.Scan(&org.ID, &key, &org.PollAfter); err != nil {
			return nil, err
		}
		plain, err := s.openSecret(key)
		if err != nil {
			return nil, err
		}
		org.APIKey = strings.TrimSpace(plain)
		if org.APIKey == "" {
			continue
		}
		out = append(out, org)
	}
	return out, rows.Err()
}

// ListFiledLinearIDs returns Linear ids for issues that already have a URL.
func (s *Store) ListFiledLinearIDs(ctx context.Context, orgID string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT linear_issue_id FROM issues
		WHERE organisation_id = $1
		  AND linear_issue_url IS NOT NULL AND linear_issue_url <> ''
		  AND linear_issue_id IS NOT NULL AND linear_issue_id <> ''
		  AND linear_issue_id NOT LIKE 'pending:%'`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	if out == nil {
		out = []string{}
	}
	return out, rows.Err()
}

// MarkLinearSynced records a successful outbound or inbound sync.
func (s *Store) MarkLinearSynced(ctx context.Context, issueID string, linearUpdatedAt time.Time) error {
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx, `
		UPDATE issues SET linear_synced_at = $2, linear_updated_at = $3
		WHERE id = $1`, issueID, now, linearUpdatedAt.UTC())
	return err
}

// SetLinearPollAfter stores the last successful poll cursor for an organisation.
func (s *Store) SetLinearPollAfter(ctx context.Context, orgID string, at time.Time) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE organisations SET linear_poll_after = $2 WHERE id = $1`, orgID, at.UTC())
	return err
}

// PersonByEmail finds an assignable person on the issue's project by email.
func (s *Store) PersonByEmail(ctx context.Context, orgID string, projectID *string, email string) (*Person, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil, nil
	}
	people, err := s.listAssigneesForProject(ctx, orgID, projectID)
	if err != nil {
		return nil, err
	}
	want := strings.ToLower(email)
	for i := range people {
		if strings.ToLower(people[i].Email) == want {
			return &people[i], nil
		}
	}
	return nil, nil
}

// UserEmail returns one user's email.
func (s *Store) UserEmail(ctx context.Context, userID string) (string, error) {
	var email string
	err := s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return email, err
}

// IssuePublicID returns the public id for an internal issue id.
func (s *Store) IssuePublicID(ctx context.Context, issueID string) (string, string, error) {
	var publicID, orgID string
	err := s.pool.QueryRow(ctx, `SELECT public_id, organisation_id FROM issues WHERE id = $1`, issueID).Scan(&publicID, &orgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return publicID, orgID, err
}

// ApplyLinearInbound writes Linear owner and done state onto a Bugdocket issue.
// It does not talk to Linear. Unmatched assignees are left unchanged.
func (s *Store) ApplyLinearInbound(ctx context.Context, issue LinearSyncIssue, wantResolved bool, assigneeEmail string, linearUpdatedAt time.Time) error {
	now := time.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	status := issue.Status
	if wantResolved && status != "resolved" {
		if _, err := tx.Exec(ctx, `
			UPDATE issues SET status = 'resolved', resolved_at = $2, muted_at = NULL, muted_until = NULL, updated_at = $2
			WHERE id = $1`, issue.ID, now); err != nil {
			return err
		}
		if err := insertHistoryDetail(ctx, tx, issue.ID, "resolved", nil, now, map[string]any{"source": "linear"}); err != nil {
			return err
		}
		status = "resolved"
	} else if !wantResolved && (status == "resolved" || status == "archived") {
		if _, err := tx.Exec(ctx, `
			UPDATE issues SET status = 'open', resolved_at = NULL, updated_at = $2
			WHERE id = $1`, issue.ID, now); err != nil {
			return err
		}
		kind := "unresolved"
		if issue.Status == "archived" {
			kind = "unarchived"
		}
		if err := insertHistoryDetail(ctx, tx, issue.ID, kind, nil, now, map[string]any{"source": "linear"}); err != nil {
			return err
		}
		status = "open"
	}

	if err := s.applyLinearAssignee(ctx, tx, issue, assigneeEmail, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE issues SET linear_synced_at = $2, linear_updated_at = $3 WHERE id = $1`,
		issue.ID, now, linearUpdatedAt.UTC()); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) applyLinearAssignee(ctx context.Context, tx pgx.Tx, issue LinearSyncIssue, email string, now time.Time) error {
	email = strings.TrimSpace(email)
	if email == "" {
		if issue.AssigneeID == nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE issues SET assignee_id = NULL, updated_at = $2 WHERE id = $1`, issue.ID, now); err != nil {
			return err
		}
		return insertHistoryDetail(ctx, tx, issue.ID, "unassigned", nil, now, map[string]any{"source": "linear"})
	}
	person, err := s.PersonByEmail(ctx, issue.OrganisationID, issue.ProjectID, email)
	if err != nil {
		return err
	}
	if person == nil {
		return nil
	}
	if issue.AssigneeID != nil && *issue.AssigneeID == person.ID {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE issues SET assignee_id = $2, updated_at = $3 WHERE id = $1`, issue.ID, person.ID, now); err != nil {
		return err
	}
	return insertHistoryDetail(ctx, tx, issue.ID, "assigned", nil, now, map[string]any{
		"source": "linear", "assignee_id": person.ID, "assignee_name": person.Name, "assignee_email": person.Email,
	})
}
