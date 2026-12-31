package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bugdocket/internal/slack"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// Organisation is the API JSON for the single install organisation.
type Organisation struct {
	ID                        string   `json:"id"`
	Name                      string   `json:"name"`
	DefaultProjectID          *string  `json:"default_project_id"`
	LinearAPIKey              *string  `json:"linear_api_key,omitempty"`
	LinearTeamID              *string  `json:"linear_team_id"`
	LinearTeamName            *string  `json:"linear_team_name"`
	SlackBotToken             *string  `json:"slack_bot_token,omitempty"`
	SlackChannelID            *string  `json:"slack_channel_id,omitempty"`
	SlackNotifyResolved       bool     `json:"slack_notify_resolved"`
	SlackNotifyAssigned       bool     `json:"slack_notify_assigned"`
	SlackNotifyMuted          bool     `json:"slack_notify_muted"`
	SlackNotifyCommented      bool     `json:"slack_notify_commented"`
	SlackMessageFields        []string `json:"slack_message_fields"`
	LinearSyncComments        bool     `json:"linear_sync_comments"`
	LinearPollIntervalSeconds int      `json:"linear_poll_interval_seconds"`
}

func (s *Store) GetOrg(ctx context.Context, orgID string) (Organisation, error) {
	var o Organisation
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, default_project_id, linear_api_key, linear_team_id, linear_team_name,
			slack_bot_token, slack_channel_id,
			slack_notify_resolved, slack_notify_assigned, slack_notify_muted, slack_notify_commented,
			coalesce(slack_message_fields, '{}'), linear_sync_comments, linear_poll_interval_seconds
		FROM organisations WHERE id = $1`, orgID).
		Scan(&o.ID, &o.Name, &o.DefaultProjectID, &o.LinearAPIKey, &o.LinearTeamID, &o.LinearTeamName,
			&o.SlackBotToken, &o.SlackChannelID,
			&o.SlackNotifyResolved, &o.SlackNotifyAssigned, &o.SlackNotifyMuted, &o.SlackNotifyCommented,
			&o.SlackMessageFields, &o.LinearSyncComments, &o.LinearPollIntervalSeconds)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	if err != nil {
		return o, err
	}
	if o.LinearAPIKey, err = s.openSecretPtr(o.LinearAPIKey); err != nil {
		return o, err
	}
	if o.SlackBotToken, err = s.openSecretPtr(o.SlackBotToken); err != nil {
		return o, err
	}
	if o.SlackMessageFields == nil {
		o.SlackMessageFields = []string{}
	}
	return o, nil
}

func (s *Store) UpdateOrg(ctx context.Context, orgID, name string, defaultProjectID, linearAPIKey, linearTeamID, linearTeamName, slackBotToken, slackChannelID *string, slackNotifyResolved, slackNotifyAssigned, slackNotifyMuted, slackNotifyCommented, linearSyncComments bool, slackMessageFields []string) (Organisation, error) {
	if strings.TrimSpace(name) == "" {
		return Organisation{}, badRequest("name required")
	}
	channel := ""
	if slackChannelID != nil {
		channel = strings.TrimSpace(*slackChannelID)
	}
	if err := validateSlackChannel(channel); err != nil {
		return Organisation{}, err
	}
	if defaultProjectID != nil && *defaultProjectID != "" {
		var archived *time.Time
		err := s.pool.QueryRow(ctx, `
			SELECT archived_at FROM projects WHERE id = $1 AND organisation_id = $2`,
			*defaultProjectID, orgID).Scan(&archived)
		if errors.Is(err, pgx.ErrNoRows) {
			return Organisation{}, badRequest("default project not found")
		}
		if err != nil {
			return Organisation{}, err
		}
		if archived != nil {
			return Organisation{}, badRequest("default project is archived")
		}
	}
	encLinear, err := s.sealSecretArg(linearAPIKey)
	if err != nil {
		return Organisation{}, err
	}
	encSlack, err := s.sealSecretArg(slackBotToken)
	if err != nil {
		return Organisation{}, err
	}
	if slackMessageFields != nil {
		normalized, err := slack.NormalizeMessageFields(slackMessageFields)
		if err != nil {
			return Organisation{}, badRequest(err.Error())
		}
		slackMessageFields = normalized
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE organisations SET
			name = $2,
			default_project_id = $3,
			linear_api_key = $4,
			linear_team_id = $5,
			linear_team_name = $6,
			slack_bot_token = $7,
			slack_channel_id = $8,
			slack_notify_resolved = $9,
			slack_notify_assigned = $10,
			slack_notify_muted = $11,
			slack_notify_commented = $12,
			linear_sync_comments = $13,
			slack_message_fields = coalesce($14, slack_message_fields),
			updated_at = now()
		WHERE id = $1`,
		orgID, strings.TrimSpace(name), nilIfEmptyPtr(defaultProjectID), encLinear, nilIfEmptyPtr(linearTeamID), nilIfEmptyPtr(linearTeamName), encSlack, nullIfEmpty(channel), slackNotifyResolved, slackNotifyAssigned, slackNotifyMuted, slackNotifyCommented, linearSyncComments, slackMessageFields)
	if err != nil {
		return Organisation{}, err
	}
	return s.GetOrg(ctx, orgID)
}

const (
	DefaultLinearPollIntervalSeconds = 30
	MinLinearPollIntervalSeconds     = 1
	MaxLinearPollIntervalSeconds     = 3600
)

func ValidateLinearPollIntervalSeconds(seconds int) error {
	if seconds < MinLinearPollIntervalSeconds || seconds > MaxLinearPollIntervalSeconds {
		return badRequest("linear poll interval must be between 1 and 3600 seconds")
	}
	return nil
}

// UpdateLinearPollIntervalSeconds sets how often an open issue page rereads Linear.
func (s *Store) UpdateLinearPollIntervalSeconds(ctx context.Context, orgID string, seconds int) error {
	if err := ValidateLinearPollIntervalSeconds(seconds); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE organisations SET linear_poll_interval_seconds = $2, updated_at = now()
		WHERE id = $1`, orgID, seconds)
	return err
}

type UserAdmin struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Disabled  bool      `json:"disabled"`
	HasAvatar bool      `json:"has_avatar"`
	TeamIDs   []string  `json:"team_ids"`
	TeamNames []string  `json:"team_names"`
	CreatedAt time.Time `json:"created_at"`
}

// UserPublic is the directory a signed-in member may see.
type UserPublic struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	HasAvatar bool   `json:"has_avatar"`
}

func (s *Store) ListUsers(ctx context.Context, orgID string) ([]UserAdmin, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.name, u.email, m.role, m.disabled_at IS NOT NULL, u.avatar IS NOT NULL, u.created_at,
			coalesce(array_agg(t.id::text) FILTER (WHERE t.id IS NOT NULL), '{}'),
			coalesce(array_agg(t.name) FILTER (WHERE t.id IS NOT NULL), '{}')
		FROM organisation_members m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN team_members tm ON tm.user_id = u.id AND tm.organisation_id = m.organisation_id
		LEFT JOIN teams t ON t.id = tm.team_id AND t.organisation_id = m.organisation_id
		WHERE m.organisation_id = $1
		GROUP BY u.id, m.role, m.disabled_at
		ORDER BY u.email`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UserAdmin{}
	for rows.Next() {
		var u UserAdmin
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.Disabled, &u.HasAvatar, &u.CreatedAt, &u.TeamIDs, &u.TeamNames); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) ListUserDirectory(ctx context.Context, orgID string) ([]UserPublic, error) {
	list, err := s.ListUsers(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]UserPublic, 0, len(list))
	for _, u := range list {
		out = append(out, UserPublic{ID: u.ID, Name: u.Name, Email: u.Email, HasAvatar: u.HasAvatar})
	}
	return out, nil
}

func (s *Store) GetUser(ctx context.Context, orgID, userID string) (UserAdmin, error) {
	list, err := s.ListUsers(ctx, orgID)
	if err != nil {
		return UserAdmin{}, err
	}
	for _, u := range list {
		if u.ID == userID {
			return u, nil
		}
	}
	return UserAdmin{}, ErrNotFound
}

func (s *Store) UpdateUser(ctx context.Context, orgID, userID string, role *string, disabled *bool, teamIDs *[]string) (UserAdmin, error) {
	current, currentlyDisabled, err := s.memberState(ctx, orgID, userID)
	if err != nil {
		return UserAdmin{}, err
	}
	newRole, err := nextMemberRole(current.Role, role)
	if err != nil {
		return UserAdmin{}, err
	}
	willDisable := currentlyDisabled
	if disabled != nil {
		willDisable = *disabled
	}
	if err := s.guardLastOwner(ctx, orgID, current.Role, currentlyDisabled, newRole, willDisable); err != nil {
		return UserAdmin{}, err
	}
	if err := s.requireMemberTeams(ctx, orgID, userID, newRole, teamIDs); err != nil {
		return UserAdmin{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return UserAdmin{}, err
	}
	defer tx.Rollback(ctx)
	if err := writeMemberUpdate(ctx, tx, orgID, userID, newRole, willDisable, teamIDs); err != nil {
		return UserAdmin{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return UserAdmin{}, err
	}
	return s.userAdminByID(ctx, orgID, userID)
}

func (s *Store) memberState(ctx context.Context, orgID, userID string) (User, bool, error) {
	var current User
	var currentlyDisabled bool
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, m.organisation_id, u.email, m.role, m.disabled_at IS NOT NULL
		FROM organisation_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.user_id = $1 AND m.organisation_id = $2`, userID, orgID).
		Scan(&current.ID, &current.OrganisationID, &current.Email, &current.Role, &currentlyDisabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, false, ErrNotFound
	}
	return current, currentlyDisabled, err
}

func nextMemberRole(current string, role *string) (string, error) {
	if role == nil {
		return current, nil
	}
	if *role != "owner" && *role != "member" {
		return "", badRequest("role must be owner or member")
	}
	return *role, nil
}

func (s *Store) guardLastOwner(ctx context.Context, orgID, currentRole string, currentlyDisabled bool, newRole string, willDisable bool) error {
	if !((newRole != "owner" || willDisable) && currentRole == "owner" && !currentlyDisabled) {
		return nil
	}
	n, err := s.countLiveOwners(ctx, orgID)
	if err != nil {
		return err
	}
	if n <= 1 {
		return conflict("the install must keep at least one owner")
	}
	return nil
}

func writeMemberUpdate(ctx context.Context, tx pgx.Tx, orgID, userID, newRole string, willDisable bool, teamIDs *[]string) error {
	var disabledAt any
	if willDisable {
		disabledAt = time.Now()
	}
	if _, err := tx.Exec(ctx, `
		UPDATE organisation_members SET role = $3, disabled_at = $4
		WHERE user_id = $1 AND organisation_id = $2`,
		userID, orgID, newRole, disabledAt); err != nil {
		return err
	}
	if willDisable {
		_, _ = tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND organisation_id = $2`, userID, orgID)
		_, _ = tx.Exec(ctx, `DELETE FROM api_tokens WHERE user_id = $1 AND organisation_id = $2`, userID, orgID)
	}
	if teamIDs == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM team_members WHERE user_id = $1 AND organisation_id = $2`, userID, orgID); err != nil {
		return err
	}
	for _, tid := range *teamIDs {
		tag, err := tx.Exec(ctx, `
			INSERT INTO team_members (organisation_id, team_id, user_id)
			SELECT organisation_id, id, $2 FROM teams WHERE id = $1 AND organisation_id = $3 AND archived_at IS NULL`,
			tid, userID, orgID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return badRequest("That team is missing or archived. Choose a live team.")
		}
	}
	return nil
}

func (s *Store) requireInviteTeams(ctx context.Context, orgID, role string, teamIDs []string) error {
	if role == "member" && len(teamIDs) == 0 {
		return badRequest("Choose at least one team for this member.")
	}
	for _, tid := range teamIDs {
		ok, err := s.liveTeam(ctx, orgID, tid)
		if err != nil {
			return err
		}
		if !ok {
			return badRequest("That team is missing or archived. Choose a live team.")
		}
	}
	return nil
}

func (s *Store) requireMemberTeams(ctx context.Context, orgID, userID, role string, teamIDs *[]string) error {
	if role != "member" {
		if teamIDs == nil {
			return nil
		}
		for _, tid := range *teamIDs {
			ok, err := s.liveTeam(ctx, orgID, tid)
			if err != nil {
				return err
			}
			if !ok {
				return badRequest("That team is missing or archived. Choose a live team.")
			}
		}
		return nil
	}
	if teamIDs != nil {
		if len(*teamIDs) == 0 {
			return badRequest("Choose at least one team for this member.")
		}
		for _, tid := range *teamIDs {
			ok, err := s.liveTeam(ctx, orgID, tid)
			if err != nil {
				return err
			}
			if !ok {
				return badRequest("That team is missing or archived. Choose a live team.")
			}
		}
		return nil
	}
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM team_members tm
		JOIN teams t ON t.id = tm.team_id AND t.organisation_id = tm.organisation_id
		WHERE tm.user_id = $1 AND tm.organisation_id = $2 AND t.archived_at IS NULL`,
		userID, orgID).Scan(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		return badRequest("Choose at least one team for this member.")
	}
	return nil
}

func (s *Store) liveTeam(ctx context.Context, orgID, teamID string) (bool, error) {
	if _, err := strconv.ParseInt(teamID, 10, 64); err != nil {
		return false, nil
	}
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM teams WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`,
		teamID, orgID).Scan(&n)
	return n > 0, err
}

func (s *Store) userAdminByID(ctx context.Context, orgID, userID string) (UserAdmin, error) {
	list, err := s.ListUsers(ctx, orgID)
	if err != nil {
		return UserAdmin{}, err
	}
	for _, u := range list {
		if u.ID == userID {
			return u, nil
		}
	}
	return UserAdmin{}, ErrNotFound
}

func (s *Store) countLiveOwners(ctx context.Context, orgID string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM organisation_members
		WHERE organisation_id = $1 AND role = 'owner' AND disabled_at IS NULL`, orgID).Scan(&n)
	return n, err
}

type Invite struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	TeamIDs   []string  `json:"team_ids"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	Token     string    `json:"token,omitempty"`
}

type InvitePreview struct {
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	OrgName   string    `json:"org_name"`
	ExpiresAt time.Time `json:"expires_at"`
	Accepted  bool      `json:"accepted"`
}

func (s *Store) ListInvites(ctx context.Context, orgID string) ([]Invite, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT i.id, i.email, i.role, i.expires_at, i.created_at,
			coalesce(array_agg(it.team_id::text) FILTER (WHERE it.team_id IS NOT NULL), '{}')
		FROM invites i
		LEFT JOIN invite_teams it ON it.invite_id = i.id
		WHERE i.organisation_id = $1 AND i.accepted_at IS NULL AND i.expires_at > now()
		GROUP BY i.id
		ORDER BY i.created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Invite{}
	for rows.Next() {
		var inv Invite
		if err := rows.Scan(&inv.ID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt, &inv.TeamIDs); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (s *Store) RevokeInvite(ctx context.Context, orgID, inviteID string) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM invites
		WHERE id = $1 AND organisation_id = $2 AND accepted_at IS NULL`, inviteID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateInvite(ctx context.Context, orgID, createdBy, email, role string, teamIDs []string) (Invite, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return Invite{}, badRequest("email required")
	}
	if role == "" {
		role = "member"
	}
	if role != "owner" && role != "member" {
		return Invite{}, badRequest("role must be owner or member")
	}
	if err := s.requireInviteTeams(ctx, orgID, role, teamIDs); err != nil {
		return Invite{}, err
	}
	var exists int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM organisation_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.organisation_id = $1 AND u.email = $2 AND m.disabled_at IS NULL`,
		orgID, email).Scan(&exists)
	if err != nil {
		return Invite{}, err
	}
	if exists > 0 {
		return Invite{}, conflict("a user with that email already exists")
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Invite{}, err
	}
	token := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Invite{}, err
	}
	defer tx.Rollback(ctx)

	var inv Invite
	inv.Token = token
	err = tx.QueryRow(ctx, `
		INSERT INTO invites (organisation_id, email, role, token_hash, created_by, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, email, role, expires_at, created_at`,
		orgID, email, role, sum[:], createdBy, time.Now().Add(7*24*time.Hour)).
		Scan(&inv.ID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt)
	if err != nil {
		return Invite{}, err
	}
	for _, tid := range teamIDs {
		tag, err := tx.Exec(ctx, `
			INSERT INTO invite_teams (organisation_id, invite_id, team_id)
			SELECT organisation_id, $1, id FROM teams WHERE id = $2 AND organisation_id = $3 AND archived_at IS NULL`,
			inv.ID, tid, orgID)
		if err != nil {
			return Invite{}, err
		}
		if tag.RowsAffected() == 0 {
			return Invite{}, badRequest("That team is missing or archived. Choose a live team.")
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Invite{}, err
	}
	inv.TeamIDs = teamIDs
	if inv.TeamIDs == nil {
		inv.TeamIDs = []string{}
	}
	return inv, nil
}

func (s *Store) InvitePreview(ctx context.Context, token string) (InvitePreview, error) {
	var p InvitePreview
	sum := sha256.Sum256([]byte(token))
	var acceptedAt *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT i.email, i.role, o.name, i.expires_at, i.accepted_at
		FROM invites i
		JOIN organisations o ON o.id = i.organisation_id
		WHERE i.token_hash = $1`, sum[:]).
		Scan(&p.Email, &p.Role, &p.OrgName, &p.ExpiresAt, &acceptedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, conflict("invite is no longer valid")
	}
	if err != nil {
		return p, err
	}
	p.Accepted = acceptedAt != nil
	if p.Accepted || time.Now().After(p.ExpiresAt) {
		return p, conflict("invite is no longer valid")
	}
	return p, nil
}

func (s *Store) AcceptInvite(ctx context.Context, token, password string) (User, string, error) {
	if password == "" {
		return User{}, "", badRequest("password required")
	}
	if err := CheckPassword(password); err != nil {
		return User{}, "", err
	}
	sum := sha256.Sum256([]byte(token))
	hash, err := hashPassword(password)
	if err != nil {
		return User{}, "", err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, "", err
	}
	defer tx.Rollback(ctx)

	inv, err := lockInvite(ctx, tx, sum[:])
	if err != nil {
		return User{}, "", err
	}

	userID, err := inviteUserID(ctx, tx, inv.Email, password, string(hash))
	if err != nil {
		return User{}, "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO organisation_members (organisation_id, user_id, role)
		VALUES ($1, $2, $3)`, inv.OrgID, userID, inv.Role); err != nil {
		if strings.Contains(err.Error(), "unique") {
			return User{}, "", conflict("a user with that email already exists")
		}
		return User{}, "", err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO team_members (organisation_id, team_id, user_id)
		SELECT organisation_id, team_id, $2 FROM invite_teams WHERE invite_id = $1`, inv.ID, userID); err != nil {
		return User{}, "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE invites SET accepted_at = now() WHERE id = $1`, inv.ID); err != nil {
		return User{}, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, "", err
	}
	return s.Login(ctx, inv.Email, password)
}

// inviteRow is the locked invite used while accepting. DB row.
type inviteRow struct {
	ID, OrgID, Email, Role string
	ExpiresAt              time.Time
	AcceptedAt             *time.Time
}

func lockInvite(ctx context.Context, tx pgx.Tx, tokenHash []byte) (inviteRow, error) {
	var inv inviteRow
	err := tx.QueryRow(ctx, `
		SELECT id, organisation_id, email, role, expires_at, accepted_at
		FROM invites WHERE token_hash = $1 FOR UPDATE`, tokenHash).
		Scan(&inv.ID, &inv.OrgID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.AcceptedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return inviteRow{}, conflict("invite is no longer valid")
	}
	if err != nil {
		return inviteRow{}, err
	}
	if inv.AcceptedAt != nil || time.Now().After(inv.ExpiresAt) {
		return inviteRow{}, conflict("invite is no longer valid")
	}
	return inv, nil
}

// inviteUserID creates the user on first invite, or checks the existing password
// when the email already has an account on this install.
func inviteUserID(ctx context.Context, tx pgx.Tx, email, password, passwordHash string) (string, error) {
	var userID string
	err := tx.QueryRow(ctx, `SELECT id FROM users WHERE email = $1`, email).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`,
			email, passwordHash).Scan(&userID)
		return userID, err
	}
	if err != nil {
		return "", err
	}
	var existingHash string
	if err := tx.QueryRow(ctx, `SELECT coalesce(password_hash, '') FROM users WHERE id = $1`, userID).Scan(&existingHash); err != nil {
		return "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(existingHash), []byte(password)) != nil {
		return "", ErrUnauthorized
	}
	return userID, nil
}

// Team is the API JSON for a bugdocket team.
type Team struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Slug           string  `json:"slug"`
	LinearTeamID   *string `json:"linear_team_id"`
	LinearTeamName *string `json:"linear_team_name"`
	Archived       bool    `json:"archived"`
	MemberCount    int     `json:"member_count"`
	ProjectCount   int     `json:"project_count"`
}

func (s *Store) ListTeams(ctx context.Context, orgID string, includeArchived bool) ([]Team, error) {
	q := `
		SELECT t.id, t.name, t.slug, t.linear_team_id, t.linear_team_name, t.archived_at IS NOT NULL,
			(SELECT count(*) FROM team_members tm WHERE tm.team_id = t.id),
			(SELECT count(*) FROM projects p WHERE p.team_id = t.id AND p.archived_at IS NULL)
		FROM teams t
		WHERE t.organisation_id = $1`
	if !includeArchived {
		q += ` AND t.archived_at IS NULL`
	}
	q += ` ORDER BY t.name`
	rows, err := s.pool.Query(ctx, q, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Team{}
	for rows.Next() {
		var t Team
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.LinearTeamID, &t.LinearTeamName, &t.Archived, &t.MemberCount, &t.ProjectCount); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) CreateTeam(ctx context.Context, orgID, ownerID, name string) (Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Team{}, badRequest("name required")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Team{}, err
	}
	defer tx.Rollback(ctx)
	slug, err := uniqueSlug(ctx, tx, orgID, "teams", name)
	if err != nil {
		return Team{}, err
	}
	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO teams (organisation_id, name, slug) VALUES ($1, $2, $3) RETURNING id`,
		orgID, name, slug).Scan(&id); err != nil {
		return Team{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO team_members (organisation_id, team_id, user_id) VALUES ($1, $2, $3)`,
		orgID, id, ownerID); err != nil {
		return Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Team{}, err
	}
	return s.getTeam(ctx, orgID, id)
}

func (s *Store) UpdateTeam(ctx context.Context, orgID, teamID, name, linearID, linearName string) (Team, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Team{}, badRequest("name required")
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE teams SET name = $3, linear_team_id = NULLIF($4, ''), linear_team_name = NULLIF($5, ''), updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`,
		teamID, orgID, name, strings.TrimSpace(linearID), strings.TrimSpace(linearName))
	if err != nil {
		return Team{}, err
	}
	if tag.RowsAffected() == 0 {
		return Team{}, ErrNotFound
	}
	return s.getTeam(ctx, orgID, teamID)
}

func (s *Store) ArchiveTeam(ctx context.Context, orgID, teamID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var def *string
	if err := tx.QueryRow(ctx, `SELECT default_project_id FROM organisations WHERE id = $1`, orgID).Scan(&def); err != nil {
		return err
	}
	if def != nil {
		var n int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM projects WHERE team_id = $1 AND id = $2`, teamID, *def).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return conflict("choose another default project before archiving this team")
		}
	}
	ids, err := listLiveProjectIDs(ctx, tx, orgID, teamID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := archiveProjectTx(ctx, tx, orgID, id); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE teams SET archived_at = now(), updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`, teamID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return tx.Commit(ctx)
}

func listLiveProjectIDs(ctx context.Context, tx pgx.Tx, orgID, teamID string) ([]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT id FROM projects
		WHERE organisation_id = $1 AND team_id = $2 AND archived_at IS NULL`, orgID, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) GetTeam(ctx context.Context, orgID, teamID string) (Team, error) {
	return s.getTeam(ctx, orgID, teamID)
}

func (s *Store) getTeam(ctx context.Context, orgID, teamID string) (Team, error) {
	var t Team
	err := s.pool.QueryRow(ctx, `
		SELECT t.id, t.name, t.slug, t.linear_team_id, t.linear_team_name, t.archived_at IS NOT NULL,
			(SELECT count(*) FROM team_members tm WHERE tm.team_id = t.id),
			(SELECT count(*) FROM projects p WHERE p.team_id = t.id AND p.archived_at IS NULL)
		FROM teams t WHERE t.id = $1 AND t.organisation_id = $2`, teamID, orgID).
		Scan(&t.ID, &t.Name, &t.Slug, &t.LinearTeamID, &t.LinearTeamName, &t.Archived, &t.MemberCount, &t.ProjectCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrNotFound
	}
	return t, err
}

// Project is the API JSON for a bugdocket project.
type Project struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	Slug                   string   `json:"slug"`
	Key                    string   `json:"key"`
	TeamID                 string   `json:"team_id"`
	TeamName               string   `json:"team_name"`
	IsDefault              bool     `json:"is_default"`
	Archived               bool     `json:"archived"`
	OpenCount              int      `json:"open_count"`
	SlackChannelID         *string  `json:"slack_channel_id"`
	SlackQuietEnvironments []string `json:"slack_quiet_environments"`
	SlackNotifyResolved    *bool    `json:"slack_notify_resolved"`
	SlackNotifyAssigned    *bool    `json:"slack_notify_assigned"`
	SlackNotifyMuted       *bool    `json:"slack_notify_muted"`
	SlackNotifyCommented   *bool    `json:"slack_notify_commented"`
	SlackMessageFields     []string `json:"slack_message_fields"`
	LinearProjectID        *string  `json:"linear_project_id"`
	LinearProjectName      *string  `json:"linear_project_name"`
	LinearSyncComments     *bool    `json:"linear_sync_comments"`
}

func (s *Store) ListProjects(ctx context.Context, user User, includeArchived bool) ([]Project, error) {
	q := `
		SELECT p.id, p.name, p.slug, p.key, p.team_id, t.name, p.id = o.default_project_id, p.archived_at IS NOT NULL,
			(SELECT count(*) FROM issues i WHERE i.project_id = p.id AND (
				i.status = 'open' OR (i.status = 'muted' AND i.muted_until IS NOT NULL AND i.muted_until <= now())
			)),
			p.slack_channel_id, coalesce(p.slack_quiet_environments, '{}'),
			p.slack_notify_resolved, p.slack_notify_assigned, p.slack_notify_muted, p.slack_notify_commented,
			p.slack_message_fields,
			p.linear_project_id, p.linear_project_name, p.linear_sync_comments
		FROM projects p
		JOIN teams t ON t.id = p.team_id
		JOIN organisations o ON o.id = p.organisation_id
		WHERE p.organisation_id = $1`
	args := []any{user.OrganisationID}
	if user.Role != "owner" {
		q += ` AND t.id IN (SELECT team_id FROM team_members WHERE user_id = $2 AND organisation_id = $1)`
		args = append(args, user.ID)
	}
	if !includeArchived {
		q += ` AND p.archived_at IS NULL`
	}
	q += ` ORDER BY p.key`
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Key, &p.TeamID, &p.TeamName, &p.IsDefault, &p.Archived, &p.OpenCount, &p.SlackChannelID, &p.SlackQuietEnvironments, &p.SlackNotifyResolved, &p.SlackNotifyAssigned, &p.SlackNotifyMuted, &p.SlackNotifyCommented, &p.SlackMessageFields, &p.LinearProjectID, &p.LinearProjectName, &p.LinearSyncComments); err != nil {
			return nil, err
		}
		if p.SlackQuietEnvironments == nil {
			p.SlackQuietEnvironments = []string{}
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

var projectKeyRe = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,5}$`)

func (s *Store) CreateProject(ctx context.Context, orgID, teamID, name, key string) (Project, error) {
	name = strings.TrimSpace(name)
	key = strings.ToUpper(strings.TrimSpace(key))
	if name == "" {
		return Project{}, badRequest("name required")
	}
	if !projectKeyRe.MatchString(key) {
		return Project{}, badRequest("Key must be 2–6 characters, starting with A–Z, then A–Z or 0–9. Example: APP.")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Project{}, err
	}
	defer tx.Rollback(ctx)
	var live int
	err = tx.QueryRow(ctx, `
		SELECT count(*) FROM teams WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`,
		teamID, orgID).Scan(&live)
	if err != nil {
		return Project{}, err
	}
	if live == 0 {
		return Project{}, badRequest("team not found")
	}
	slug, err := uniqueSlug(ctx, tx, orgID, "projects", name)
	if err != nil {
		return Project{}, err
	}
	var id string
	err = tx.QueryRow(ctx, `
		INSERT INTO projects (organisation_id, team_id, name, slug, key)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, orgID, teamID, name, slug, key).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "projects_organisation_id_key_key") || strings.Contains(err.Error(), "unique") {
			return Project{}, conflict("project key already used")
		}
		return Project{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		if strings.Contains(err.Error(), "unique") {
			return Project{}, conflict("project key already used")
		}
		return Project{}, err
	}
	return s.getProject(ctx, orgID, id)
}

func (s *Store) UpdateProject(ctx context.Context, orgID, projectID, name, teamID, slackChannel string, quiet []string, slackNotifyResolved, slackNotifyAssigned, slackNotifyMuted, slackNotifyCommented *bool, slackMessageFields []string, linearProjectID, linearProjectName string, linearSyncComments *bool) (Project, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Project{}, badRequest("name required")
	}
	slackChannel = strings.TrimSpace(slackChannel)
	if err := validateSlackChannel(slackChannel); err != nil {
		return Project{}, err
	}
	quiet = parseQuietEnvironments(quiet)
	if slackMessageFields != nil {
		normalized, err := slack.NormalizeMessageFields(slackMessageFields)
		if err != nil {
			return Project{}, badRequest(err.Error())
		}
		slackMessageFields = normalized
	}
	var live int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM teams WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`,
		teamID, orgID).Scan(&live)
	if err != nil {
		return Project{}, err
	}
	if live == 0 {
		return Project{}, badRequest("team not found")
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE projects SET name = $3, team_id = $4, slack_channel_id = NULLIF($5, ''), slack_quiet_environments = $6,
			slack_notify_resolved = $7, slack_notify_assigned = $8, slack_notify_muted = $9,
			slack_notify_commented = $10,
			slack_message_fields = $11,
			linear_project_id = NULLIF($12, ''), linear_project_name = NULLIF($13, ''),
			linear_sync_comments = $14, updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`,
		projectID, orgID, name, teamID, slackChannel, quiet, slackNotifyResolved, slackNotifyAssigned, slackNotifyMuted, slackNotifyCommented, slackMessageFields, strings.TrimSpace(linearProjectID), strings.TrimSpace(linearProjectName), linearSyncComments)
	if err != nil {
		return Project{}, err
	}
	if tag.RowsAffected() == 0 {
		return Project{}, ErrNotFound
	}
	return s.getProject(ctx, orgID, projectID)
}

func (s *Store) ArchiveProject(ctx context.Context, orgID, projectID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := archiveProjectTx(ctx, tx, orgID, projectID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func archiveProjectTx(ctx context.Context, tx pgx.Tx, orgID, projectID string) error {
	var def *string
	if err := tx.QueryRow(ctx, `SELECT default_project_id FROM organisations WHERE id = $1`, orgID).Scan(&def); err != nil {
		return err
	}
	if def != nil && *def == projectID {
		return conflict("choose another default project before archiving this one")
	}
	if err := unassignProjectIssues(ctx, tx, projectID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE routing_rules SET enabled = false, updated_at = now()
		WHERE project_id = $1 AND organisation_id = $2`, projectID, orgID); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE projects SET archived_at = now(), updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`, projectID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func unassignProjectIssues(ctx context.Context, tx pgx.Tx, projectID string) error {
	rows, err := tx.Query(ctx, `
		SELECT src.id, dst.id, src.count, src.first_seen, src.last_seen, src.environments
		FROM issues src
		JOIN issues dst ON dst.organisation_id = src.organisation_id
			AND dst.fingerprint = src.fingerprint AND dst.project_id IS NULL
		WHERE src.project_id = $1`, projectID)
	if err != nil {
		return err
	}
	type collision struct {
		src, dst    string
		count       int64
		first, last time.Time
		envs        []string
	}
	var hits []collision
	for rows.Next() {
		var c collision
		if err := rows.Scan(&c.src, &c.dst, &c.count, &c.first, &c.last, &c.envs); err != nil {
			rows.Close()
			return err
		}
		hits = append(hits, c)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, c := range hits {
		if _, err := tx.Exec(ctx, `UPDATE events SET issue_id = $2, project_id = NULL WHERE issue_id = $1`, c.src, c.dst); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE issue_history SET issue_id = $2 WHERE issue_id = $1`, c.src, c.dst); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE issue_comments SET issue_id = $2 WHERE issue_id = $1`, c.src, c.dst); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE issues SET
				count = count + $2,
				first_seen = LEAST(first_seen, $3),
				last_seen = GREATEST(last_seen, $4),
				environments = ARRAY(SELECT DISTINCT e FROM unnest(COALESCE(environments, '{}') || COALESCE($5::text[], '{}')) AS e),
				updated_at = now()
			WHERE id = $1`, c.dst, c.count, c.first, c.last, c.envs); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM issues WHERE id = $1`, c.src); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE issues SET project_id = NULL, updated_at = now() WHERE project_id = $1`, projectID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE events SET project_id = NULL WHERE project_id = $1`, projectID)
	return err
}

func (s *Store) GetProject(ctx context.Context, user User, projectID string) (Project, error) {
	p, err := s.getProject(ctx, user.OrganisationID, projectID)
	if err != nil {
		return p, err
	}
	if user.Role == "owner" {
		return p, nil
	}
	var n int
	err = s.pool.QueryRow(ctx, `
		SELECT count(*) FROM team_members WHERE user_id = $1 AND team_id = $2 AND organisation_id = $3`, user.ID, p.TeamID, user.OrganisationID).Scan(&n)
	if err != nil {
		return p, err
	}
	if n == 0 {
		return Project{}, ErrNotFound
	}
	return p, nil
}

func (s *Store) getProject(ctx context.Context, orgID, projectID string) (Project, error) {
	var p Project
	err := s.pool.QueryRow(ctx, `
		SELECT p.id, p.name, p.slug, p.key, p.team_id, t.name, p.id = o.default_project_id, p.archived_at IS NOT NULL,
			(SELECT count(*) FROM issues i WHERE i.project_id = p.id AND (
				i.status = 'open' OR (i.status = 'muted' AND i.muted_until IS NOT NULL AND i.muted_until <= now())
			)),
			p.slack_channel_id, coalesce(p.slack_quiet_environments, '{}'),
			p.slack_notify_resolved, p.slack_notify_assigned, p.slack_notify_muted, p.slack_notify_commented,
			p.slack_message_fields,
			p.linear_project_id, p.linear_project_name, p.linear_sync_comments
		FROM projects p
		JOIN teams t ON t.id = p.team_id
		JOIN organisations o ON o.id = p.organisation_id
		WHERE p.id = $1 AND p.organisation_id = $2`, projectID, orgID).
		Scan(&p.ID, &p.Name, &p.Slug, &p.Key, &p.TeamID, &p.TeamName, &p.IsDefault, &p.Archived, &p.OpenCount, &p.SlackChannelID, &p.SlackQuietEnvironments, &p.SlackNotifyResolved, &p.SlackNotifyAssigned, &p.SlackNotifyMuted, &p.SlackNotifyCommented, &p.SlackMessageFields, &p.LinearProjectID, &p.LinearProjectName, &p.LinearSyncComments)
	if p.SlackQuietEnvironments == nil {
		p.SlackQuietEnvironments = []string{}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Store) CreateIngestKey(ctx context.Context, orgID, name, reach, publicURL, ingestURL string) (IngestKey, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return IngestKey{}, badRequest("name required")
	}
	if reach == "" {
		reach = ReachExternal
	}
	if !validReach(reach) {
		return IngestKey{}, badRequest("reach must be external, internal, or both")
	}
	pub, sec, err := randomKeyPair()
	if err != nil {
		return IngestKey{}, err
	}
	sealed, err := s.sealSecret(sec)
	if err != nil {
		return IngestKey{}, err
	}
	var k IngestKey
	err = s.pool.QueryRow(ctx, `
		INSERT INTO ingest_keys (organisation_id, name, public_key, secret_key, reach)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, dsn_id, public_key, reach`,
		orgID, name, pub, sealed, reach).Scan(&k.ID, &k.Name, &k.DSNID, &k.PublicKey, &k.Reach)
	if err != nil {
		return IngestKey{}, err
	}
	applyIngestDSNs(&k, publicURL, ingestURL, sec)
	return k, nil
}

func (s *Store) UpdateIngestKeyReach(ctx context.Context, orgID, keyID, reach, publicURL, ingestURL string) (IngestKey, error) {
	if !validReach(reach) {
		return IngestKey{}, badRequest("reach must be external, internal, or both")
	}
	var k IngestKey
	var secret string
	err := s.pool.QueryRow(ctx, `
		UPDATE ingest_keys SET reach = $3, updated_at = now()
		WHERE organisation_id = $1 AND id = $2 AND archived_at IS NULL
		RETURNING id, name, dsn_id, public_key, secret_key, reach`,
		orgID, keyID, reach).Scan(&k.ID, &k.Name, &k.DSNID, &k.PublicKey, &secret, &k.Reach)
	if errors.Is(err, pgx.ErrNoRows) {
		return k, ErrNotFound
	}
	if err != nil {
		return k, err
	}
	plain, err := s.openSecret(secret)
	if err != nil {
		return k, err
	}
	applyIngestDSNs(&k, publicURL, ingestURL, plain)
	return k, nil
}

func (s *Store) ArchiveIngestKey(ctx context.Context, orgID, keyID string) error {
	var n int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM ingest_keys WHERE organisation_id = $1 AND archived_at IS NULL`, orgID).Scan(&n); err != nil {
		return err
	}
	if n <= 1 {
		return conflict("keep at least one live ingest key")
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE ingest_keys SET archived_at = now(), updated_at = now()
		WHERE id = $1 AND organisation_id = $2 AND archived_at IS NULL`, keyID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RoutingRule is API JSON for one ordered ingest routing rule.
type RoutingRule struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	ProjectID   string          `json:"project_id"`
	ProjectName string          `json:"project_name"`
	Position    int             `json:"position"`
	Enabled     bool            `json:"enabled"`
	Conditions  json.RawMessage `json:"conditions"`
}

func (s *Store) ListRoutingRules(ctx context.Context, orgID string) ([]RoutingRule, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.name, r.project_id, p.name, r.position, r.enabled, r.conditions
		FROM routing_rules r
		JOIN projects p ON p.id = r.project_id
		WHERE r.organisation_id = $1
		ORDER BY r.position ASC, r.created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RoutingRule{}
	for rows.Next() {
		var r RoutingRule
		if err := rows.Scan(&r.ID, &r.Name, &r.ProjectID, &r.ProjectName, &r.Position, &r.Enabled, &r.Conditions); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) CreateRoutingRule(ctx context.Context, orgID, name, projectID string, enabled bool, conditions json.RawMessage) (RoutingRule, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return RoutingRule{}, badRequest("name required")
	}
	if err := validateConditions(conditions); err != nil {
		return RoutingRule{}, err
	}
	if err := s.liveProject(ctx, orgID, projectID); err != nil {
		return RoutingRule{}, err
	}
	var pos int
	if err := s.pool.QueryRow(ctx, `
		SELECT coalesce(max(position), -1) + 1 FROM routing_rules WHERE organisation_id = $1`, orgID).Scan(&pos); err != nil {
		return RoutingRule{}, err
	}
	var id string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO routing_rules (organisation_id, project_id, name, position, enabled, conditions)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		orgID, projectID, name, pos, enabled, conditions).Scan(&id)
	if err != nil {
		return RoutingRule{}, err
	}
	return s.getRoutingRule(ctx, orgID, id)
}

func (s *Store) UpdateRoutingRule(ctx context.Context, orgID, ruleID, name, projectID string, enabled bool, conditions json.RawMessage) (RoutingRule, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return RoutingRule{}, badRequest("name required")
	}
	if err := validateConditions(conditions); err != nil {
		return RoutingRule{}, err
	}
	if enabled {
		if err := s.liveProject(ctx, orgID, projectID); err != nil {
			return RoutingRule{}, err
		}
	} else if err := s.projectInOrg(ctx, orgID, projectID); err != nil {
		return RoutingRule{}, err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE routing_rules SET name = $3, project_id = $4, enabled = $5, conditions = $6, updated_at = now()
		WHERE id = $1 AND organisation_id = $2`, ruleID, orgID, name, projectID, enabled, conditions)
	if err != nil {
		return RoutingRule{}, err
	}
	if tag.RowsAffected() == 0 {
		return RoutingRule{}, ErrNotFound
	}
	return s.getRoutingRule(ctx, orgID, ruleID)
}

func (s *Store) DeleteRoutingRule(ctx context.Context, orgID, ruleID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM routing_rules WHERE id = $1 AND organisation_id = $2`, ruleID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ReorderRoutingRules(ctx context.Context, orgID string, ids []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for i, id := range ids {
		tag, err := tx.Exec(ctx, `
			UPDATE routing_rules SET position = $3, updated_at = now()
			WHERE id = $1 AND organisation_id = $2`, id, orgID, i)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) GetRoutingRule(ctx context.Context, orgID, id string) (RoutingRule, error) {
	return s.getRoutingRule(ctx, orgID, id)
}

func (s *Store) getRoutingRule(ctx context.Context, orgID, id string) (RoutingRule, error) {
	var r RoutingRule
	err := s.pool.QueryRow(ctx, `
		SELECT r.id, r.name, r.project_id, p.name, r.position, r.enabled, r.conditions
		FROM routing_rules r
		JOIN projects p ON p.id = r.project_id
		WHERE r.id = $1 AND r.organisation_id = $2`, id, orgID).
		Scan(&r.ID, &r.Name, &r.ProjectID, &r.ProjectName, &r.Position, &r.Enabled, &r.Conditions)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

func (s *Store) liveProject(ctx context.Context, orgID, projectID string) error {
	archived, err := s.projectArchived(ctx, orgID, projectID)
	if err != nil {
		return err
	}
	if archived {
		return badRequest("project is archived")
	}
	return nil
}

func (s *Store) projectInOrg(ctx context.Context, orgID, projectID string) error {
	_, err := s.projectArchived(ctx, orgID, projectID)
	return err
}

func (s *Store) projectArchived(ctx context.Context, orgID, projectID string) (bool, error) {
	var archived *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT archived_at FROM projects WHERE id = $1 AND organisation_id = $2`, projectID, orgID).Scan(&archived)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, badRequest("project not found")
	}
	if err != nil {
		return false, err
	}
	return archived != nil, nil
}

// validateConditions checks the stored routing predicate. Empty all never matches
// at ingest, so the API rejects it rather than saving a rule that cannot fire.
func validateConditions(raw json.RawMessage) error {
	var spec struct {
		All []struct {
			Field string `json:"field"`
			Key   string `json:"key"`
			Op    string `json:"op"`
			Value string `json:"value"`
		} `json:"all"`
	}
	if json.Unmarshal(raw, &spec) != nil || len(spec.All) == 0 {
		return badRequest("add at least one condition")
	}
	for _, c := range spec.All {
		if c.Op != "" && c.Op != "eq" {
			return badRequest("op must be eq")
		}
		switch c.Field {
		case "environment", "ingest_key_id":
			if strings.TrimSpace(c.Value) == "" {
				return badRequest("condition value required")
			}
		case "tag":
			if strings.TrimSpace(c.Key) == "" || strings.TrimSpace(c.Value) == "" {
				return badRequest("tag key and value required")
			}
		default:
			return badRequest("unknown condition field")
		}
	}
	return nil
}

func uniqueSlug(ctx context.Context, tx pgx.Tx, orgID, kind, name string) (string, error) {
	base := slugify(name)
	var q string
	switch kind {
	case "teams":
		q = `SELECT 1 FROM teams WHERE organisation_id = $1 AND slug = $2`
	case "projects":
		q = `SELECT 1 FROM projects WHERE organisation_id = $1 AND slug = $2`
	default:
		return "", badRequest("unknown slug table")
	}
	for i := 0; i < 100; i++ {
		cand := base
		if i > 0 {
			cand = fmt.Sprintf("%s-%d", base, i+1)
		}
		var one int
		err := tx.QueryRow(ctx, q, orgID, cand).Scan(&one)
		if errors.Is(err, pgx.ErrNoRows) {
			return cand, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", conflict("could not allocate a unique slug")
}

func validateSlackChannel(s string) error {
	if s == "" {
		return nil
	}
	if strings.Contains(s, "hooks.slack.com") {
		return badRequest("paste a channel id (C…) or #name, not an incoming webhook URL")
	}
	if strings.HasPrefix(s, "xoxb-") {
		return badRequest("the bot token belongs on organisation settings")
	}
	if strings.HasPrefix(s, "#") {
		if len(s) < 2 {
			return badRequest("slack channel name is empty")
		}
		return nil
	}
	if len(s) >= 9 {
		switch s[0] {
		case 'C', 'G', 'D', 'c', 'g', 'd':
			return nil
		}
	}
	return badRequest("slack channel should be a channel id (C…) or #name")
}

func parseQuietEnvironments(in []string) []string {
	out := []string{}
	for _, s := range in {
		for _, p := range strings.Split(s, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func nilIfEmptyPtr(s *string) any {
	if s == nil {
		return nil
	}
	if strings.TrimSpace(*s) == "" {
		return nil
	}
	return strings.TrimSpace(*s)
}
