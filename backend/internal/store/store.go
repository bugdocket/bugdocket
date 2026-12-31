// Package store is the Postgres persistence layer for bugdocket.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"bugdocket/internal/slack"
	"bugdocket/migrations"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"golang.org/x/crypto/bcrypt"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")
var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
var ErrBadRequest = errors.New("bad request")

// ErrIngestReach means the key authenticated, but this listener does not accept it.
var ErrIngestReach = errors.New("not accepted on this listener")

const (
	ReachExternal = "external"
	ReachInternal = "internal"
	ReachBoth     = "both"

	ListenerPublic  = "public"
	ListenerPrivate = "private"
)

func badRequest(msg string) error {
	return fmt.Errorf("%w: %s", ErrBadRequest, msg)
}

func conflict(msg string) error {
	return fmt.Errorf("%w: %s", ErrConflict, msg)
}

// isFingerprintConflict reports a unique violation on the issue fingerprint indexes.
// Those indexes decide the winner when two transactions create the same issue.
func isFingerprintConflict(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false
	}
	return pgErr.ConstraintName == "issues_project_fingerprint_uidx" ||
		pgErr.ConstraintName == "issues_unassigned_fingerprint_uidx"
}

func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrForbidden) || errors.Is(err, ErrConflict) || errors.Is(err, ErrBadRequest) || errors.Is(err, ErrTooMany) || errors.Is(err, ErrIngestReach) {
		return err
	}
	return fmt.Errorf("%s: %w", op, err)
}

type Store struct {
	pool    *pgxpool.Pool
	secrets *SecretBox
}

func Connect(ctx context.Context, url string) (*Store, error) {
	secret, err := ResolveSecretKey()
	if err != nil {
		return nil, wrap("secret key", err)
	}
	box, err := NewSecretBox(secret)
	if err != nil {
		return nil, wrap("secret key", err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, wrap("parse database url", err)
	}
	cfg.AfterConnect = func(_ context.Context, conn *pgx.Conn) error {
		registerIDCodec(conn.TypeMap())
		return nil
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, wrap("connect database", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, wrap("ping database", err)
	}
	return &Store{pool: pool, secrets: box}, nil
}

func (s *Store) Close() { s.pool.Close() }

func Migrate(ctx context.Context, url string) error {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return wrap("migrate open", err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return wrap("migrate ping", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return wrap("migrate provider", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return wrap("migrate up", err)
	}
	return nil
}

const AdminEmail = "admin@bugdocket"

const ensureAdminLock int64 = 87201433

func (s *Store) NeedsSetup(ctx context.Context) (bool, error) {
	var needs bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE must_change_password)`).Scan(&needs)
	return needs, wrap("needs setup", err)
}

func (s *Store) SetupLoginEmail(ctx context.Context) (string, error) {
	var email string
	err := s.pool.QueryRow(ctx, `SELECT email FROM users WHERE must_change_password LIMIT 1`).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return email, wrap("setup login email", err)
}

// EnsureAdmin inserts admin@bugdocket when the users table is empty.
// The plaintext password is returned only when this call created the row.
func (s *Store) EnsureAdmin(ctx context.Context) (created bool, password string, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, "", wrap("ensure admin", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, ensureAdminLock); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	if n > 0 {
		if err := tx.Commit(ctx); err != nil {
			return false, "", wrap("ensure admin", err)
		}
		return false, "", nil
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	password = hex.EncodeToString(raw)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return false, "", wrap("ensure admin", err)
	}

	var orgID, userID string
	if err := tx.QueryRow(ctx, `INSERT INTO organisations (name) VALUES ($1) RETURNING id`, "bugdocket").Scan(&orgID); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, must_change_password)
		VALUES ($1, $2, true) RETURNING id`, AdminEmail, string(hash)).Scan(&userID); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO organisation_members (organisation_id, user_id, role)
		VALUES ($1, $2, 'owner')`, orgID, userID); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, "", wrap("ensure admin", err)
	}
	return true, password, nil
}

type SetupInput struct {
	Name        string
	Password    string
	OrgName     string
	TeamName    string
	ProjectName string
	ProjectKey  string
}

type SetupResult struct {
	DSN        string
	PublicKey  string
	ProjectKey string
}

func validateSetupInput(in SetupInput) error {
	if in.Password == "" || in.OrgName == "" || in.TeamName == "" || in.ProjectName == "" {
		return badRequest("missing fields")
	}
	return CheckPassword(in.Password)
}

func setupProjectKey(in SetupInput) string {
	key := strings.ToUpper(strings.TrimSpace(in.ProjectKey))
	if key == "" {
		return projectKeyFromName(in.ProjectName)
	}
	return key
}

func (s *Store) CompleteSetup(ctx context.Context, user User, in SetupInput, publicURL string) (SetupResult, User, error) {
	var out SetupResult
	var u User
	if err := validateSetupInput(in); err != nil {
		return out, u, err
	}
	hash, err := hashPassword(in.Password)
	if err != nil {
		return out, u, err
	}
	pub, sec, err := randomKeyPair()
	if err != nil {
		return out, u, err
	}
	key := setupProjectKey(in)
	if !projectKeyRe.MatchString(key) {
		return out, u, badRequest("Key must be 2–6 characters, starting with A–Z, then A–Z or 0–9. Example: APP.")
	}
	slug := slugify(in.ProjectName)
	teamSlug := slugify(in.TeamName)
	userID := user.ID
	orgID := user.OrganisationID

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return out, u, err
	}
	defer tx.Rollback(ctx)

	var mustChange bool
	err = tx.QueryRow(ctx, `
		SELECT u.must_change_password
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = $2
		WHERE u.id = $1 AND m.disabled_at IS NULL
		FOR UPDATE OF u`, userID, orgID).
		Scan(&mustChange)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, u, ErrUnauthorized
	}
	if err != nil {
		return out, u, err
	}
	if !mustChange {
		return out, u, conflict("already set up")
	}
	dsnID, err := s.writeSetupRows(ctx, tx, userID, orgID, in, hash, pub, sec, key, slug, teamSlug)
	if err != nil {
		return out, u, err
	}
	if err := tx.Commit(ctx); err != nil {
		return out, u, err
	}
	u, err = s.userByID(ctx, userID, orgID)
	if err != nil {
		return out, u, err
	}
	out.DSN = formatDSN(publicURL, pub, sec, dsnID)
	out.PublicKey = pub
	out.ProjectKey = key
	return out, u, nil
}

func (s *Store) writeSetupRows(ctx context.Context, tx pgx.Tx, userID, orgID string, in SetupInput, hash []byte, pub, sec, key, slug, teamSlug string) (int, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE users SET name = $2, password_hash = $3, must_change_password = false, updated_at = now()
		WHERE id = $1`, userID, strings.TrimSpace(in.Name), string(hash)); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `UPDATE organisations SET name = $2, updated_at = now() WHERE id = $1`, orgID, in.OrgName); err != nil {
		return 0, err
	}
	var teamID, projectID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO teams (organisation_id, name, slug) VALUES ($1, $2, $3) RETURNING id`,
		orgID, in.TeamName, teamSlug).Scan(&teamID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO team_members (organisation_id, team_id, user_id) VALUES ($1, $2, $3)`,
		orgID, teamID, userID); err != nil {
		return 0, err
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO projects (organisation_id, team_id, name, slug, key)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		orgID, teamID, in.ProjectName, slug, key).Scan(&projectID); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE organisations
		SET default_project_id = $1, onboarding_complete = false, onboarding_step = 'dsn', updated_at = now()
		WHERE id = $2`, projectID, orgID); err != nil {
		return 0, err
	}
	sealed, err := s.sealSecret(sec)
	if err != nil {
		return 0, err
	}
	var dsnID int
	if err := tx.QueryRow(ctx, `
		INSERT INTO ingest_keys (organisation_id, name, public_key, secret_key)
		VALUES ($1, 'Default', $2, $3) RETURNING dsn_id`, orgID, pub, sealed).Scan(&dsnID); err != nil {
		return 0, err
	}
	return dsnID, nil
}

type User struct {
	ID             string `json:"id"`
	OrganisationID string `json:"organisation_id"`
	Email          string `json:"email"`
	Name           string `json:"name"`
	Role           string `json:"role"`
	HasAvatar      bool   `json:"has_avatar"`
	IssuePreview   bool   `json:"issue_preview"`
}

func (s *Store) Login(ctx context.Context, email, password string) (User, string, error) {
	var u User
	var hash string
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, m.organisation_id, u.email, u.name, m.role, u.password_hash, u.avatar IS NOT NULL, u.issue_preview
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id
		WHERE u.email = $1 AND m.disabled_at IS NULL
		ORDER BY m.created_at ASC
		LIMIT 1`, email).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.Name, &u.Role, &hash, &u.HasAvatar, &u.IssuePreview)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, "", ErrUnauthorized
	}
	if err != nil {
		return u, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return u, "", ErrUnauthorized
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return u, "", err
	}
	token := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sessions (organisation_id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`, u.OrganisationID, u.ID, sum[:], time.Now().Add(30*24*time.Hour))
	return u, token, err
}

func (s *Store) UserBySession(ctx context.Context, token string) (User, error) {
	var u User
	if token == "" {
		return u, ErrUnauthorized
	}
	sum := sha256.Sum256([]byte(token))
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, s.organisation_id, u.email, u.name, m.role, u.avatar IS NOT NULL, u.issue_preview
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = s.organisation_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND m.disabled_at IS NULL`, sum[:]).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.Name, &u.Role, &u.HasAvatar, &u.IssuePreview)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrUnauthorized
	}
	return u, err
}

func (s *Store) UpdateMe(ctx context.Context, userID, name, email, currentPassword, newPassword, keepSession string) (User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if name == "" {
		return User{}, badRequest("Enter a name.")
	}
	if email == "" {
		return User{}, badRequest("Enter an email.")
	}

	var hash string
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, m.organisation_id, u.email, u.name, m.role, coalesce(u.password_hash, ''), u.avatar IS NOT NULL, u.issue_preview
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id
		WHERE u.id = $1 AND m.disabled_at IS NULL
		ORDER BY m.created_at ASC
		LIMIT 1`, userID).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.Name, &u.Role, &hash, &u.HasAvatar, &u.IssuePreview)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	if err != nil {
		return User{}, err
	}

	if err := confirmSensitiveAccountChange(u.Email, email, currentPassword, newPassword, hash); err != nil {
		return User{}, err
	}
	newHash, err := hashOptionalPassword(newPassword)
	if err != nil {
		return User{}, err
	}

	tag, err := s.pool.Exec(ctx, `
		UPDATE users
		SET name = $2, email = $3, password_hash = coalesce($4, password_hash), updated_at = now()
		WHERE id = $1`,
		userID, name, email, newHash)
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			return User{}, conflict("a user with that email already exists")
		}
		return User{}, err
	}
	if tag.RowsAffected() == 0 {
		return User{}, ErrUnauthorized
	}
	if newHash != nil || !strings.EqualFold(email, u.Email) {
		if err := s.revokeOtherAccess(ctx, userID, keepSession); err != nil {
			return User{}, err
		}
	}
	return s.userByID(ctx, userID, u.OrganisationID)
}

func (s *Store) SetIssuePreview(ctx context.Context, user User, preview bool) (User, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET issue_preview = $2, updated_at = now()
		WHERE id = $1`, user.ID, preview)
	if err != nil {
		return User{}, err
	}
	if tag.RowsAffected() == 0 {
		return User{}, ErrUnauthorized
	}
	return s.userByID(ctx, user.ID, user.OrganisationID)
}

func confirmSensitiveAccountChange(currentEmail, email, currentPassword, newPassword, hash string) error {
	if strings.EqualFold(email, currentEmail) && newPassword == "" {
		return nil
	}
	if currentPassword == "" {
		return badRequest("current password required")
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(currentPassword)) != nil {
		return badRequest("current password is wrong")
	}
	return nil
}

func hashOptionalPassword(newPassword string) (*string, error) {
	if newPassword == "" {
		return nil, nil
	}
	if err := CheckPassword(newPassword); err != nil {
		return nil, err
	}
	b, err := hashPassword(newPassword)
	if err != nil {
		return nil, err
	}
	h := string(b)
	return &h, nil
}

func (s *Store) GetOrgMemberAvatar(ctx context.Context, orgID, userID string) ([]byte, string, error) {
	return s.getAvatar(ctx, `
		SELECT u.avatar, u.avatar_type
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = $2
		WHERE u.id = $1 AND m.disabled_at IS NULL`, userID, orgID)
}

func (s *Store) GetAvatar(ctx context.Context, userID string) ([]byte, string, error) {
	return s.getAvatar(ctx, `
		SELECT avatar, avatar_type FROM users WHERE id = $1`, userID)
}

func (s *Store) getAvatar(ctx context.Context, q string, args ...any) ([]byte, string, error) {
	var data []byte
	var typ *string
	err := s.pool.QueryRow(ctx, q, args...).Scan(&data, &typ)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 {
		return nil, "", ErrNotFound
	}
	ct := "image/jpeg"
	if typ != nil && *typ != "" {
		ct = *typ
	}
	return data, ct, nil
}

func (s *Store) SetAvatar(ctx context.Context, user User, data []byte, contentType string) (User, error) {
	if len(data) == 0 {
		return User{}, badRequest("picture required")
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE users SET avatar = $2, avatar_type = $3, updated_at = now()
		WHERE id = $1`, user.ID, data, contentType)
	if err != nil {
		return User{}, err
	}
	return s.userByID(ctx, user.ID, user.OrganisationID)
}

func (s *Store) ClearAvatar(ctx context.Context, user User) (User, error) {
	_, err := s.pool.Exec(ctx, `
		UPDATE users SET avatar = NULL, avatar_type = NULL, updated_at = now()
		WHERE id = $1`, user.ID)
	if err != nil {
		return User{}, err
	}
	return s.userByID(ctx, user.ID, user.OrganisationID)
}

func (s *Store) userByID(ctx context.Context, userID, orgID string) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, m.organisation_id, u.email, u.name, m.role, u.avatar IS NOT NULL, u.issue_preview
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = $2
		WHERE u.id = $1 AND m.disabled_at IS NULL`, userID, orgID).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.Name, &u.Role, &u.HasAvatar, &u.IssuePreview)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthorized
	}
	return u, err
}

func (s *Store) DeleteSession(ctx context.Context, token string) error {
	sum := sha256.Sum256([]byte(token))
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, sum[:])
	return err
}

func (s *Store) revokeOtherAccess(ctx context.Context, userID, keepSession string) error {
	if keepSession != "" {
		sum := sha256.Sum256([]byte(keepSession))
		if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND token_hash <> $2`, userID, sum[:]); err != nil {
			return err
		}
	} else if _, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	_, err := s.pool.Exec(ctx, `DELETE FROM api_tokens WHERE user_id = $1`, userID)
	return err
}

const apiTokenPrefix = "bdkt_"

type APIToken struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	TokenPrefix string     `json:"token_prefix"`
	Token       string     `json:"token,omitempty"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

func (s *Store) UserByAPIToken(ctx context.Context, token string) (User, error) {
	var u User
	if token == "" {
		return u, ErrUnauthorized
	}
	sum := sha256.Sum256([]byte(token))
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, t.organisation_id, u.email, u.name, m.role, u.avatar IS NOT NULL, u.issue_preview
		FROM api_tokens t
		JOIN users u ON u.id = t.user_id
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = t.organisation_id
		WHERE t.token_hash = $1 AND m.disabled_at IS NULL`, sum[:]).
		Scan(&u.ID, &u.OrganisationID, &u.Email, &u.Name, &u.Role, &u.HasAvatar, &u.IssuePreview)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrUnauthorized
	}
	if err != nil {
		return u, err
	}
	_, _ = s.pool.Exec(ctx, `UPDATE api_tokens SET last_used_at = now() WHERE token_hash = $1`, sum[:])
	return u, nil
}

func (s *Store) ListAPITokens(ctx context.Context, userID, orgID string) ([]APIToken, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, token_prefix, last_used_at, created_at
		FROM api_tokens WHERE user_id = $1 AND organisation_id = $2
		ORDER BY created_at DESC`, userID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []APIToken{}
	for rows.Next() {
		var t APIToken
		if err := rows.Scan(&t.ID, &t.Name, &t.TokenPrefix, &t.LastUsedAt, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) CreateAPIToken(ctx context.Context, userID, orgID, name, password string) (APIToken, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return APIToken{}, badRequest("name required")
	}
	if password == "" {
		return APIToken{}, badRequest("current password required")
	}
	var hash string
	err := s.pool.QueryRow(ctx, `
		SELECT coalesce(u.password_hash, '')
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id AND m.organisation_id = $2
		WHERE u.id = $1 AND m.disabled_at IS NULL`, userID, orgID).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return APIToken{}, ErrUnauthorized
	}
	if err != nil {
		return APIToken{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return APIToken{}, badRequest("current password is wrong")
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return APIToken{}, err
	}
	secret := apiTokenPrefix + hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(secret))
	prefix := secret[:12]
	var t APIToken
	err = s.pool.QueryRow(ctx, `
		INSERT INTO api_tokens (organisation_id, user_id, name, token_prefix, token_hash)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, token_prefix, last_used_at, created_at`,
		orgID, userID, name, prefix, sum[:]).
		Scan(&t.ID, &t.Name, &t.TokenPrefix, &t.LastUsedAt, &t.CreatedAt)
	if err != nil {
		return APIToken{}, err
	}
	t.Token = secret
	return t, nil
}

func (s *Store) RevokeAPIToken(ctx context.Context, userID, orgID, tokenID string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM api_tokens WHERE id = $1 AND user_id = $2 AND organisation_id = $3`, tokenID, userID, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// IngestKey is API JSON for an organisation DSN.
type IngestKey struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DSNID       int    `json:"dsn_id"`
	PublicKey   string `json:"public_key"`
	Reach       string `json:"reach"`
	DSN         string `json:"dsn,omitempty"`
	InternalDSN string `json:"internal_dsn,omitempty"`
}

func (s *Store) ListIngestKeys(ctx context.Context, orgID, publicURL, ingestURL string) ([]IngestKey, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, dsn_id, public_key, secret_key, reach
		FROM ingest_keys WHERE organisation_id = $1 AND archived_at IS NULL
		ORDER BY dsn_id`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []IngestKey{}
	for rows.Next() {
		var k IngestKey
		var secret string
		if err := rows.Scan(&k.ID, &k.Name, &k.DSNID, &k.PublicKey, &secret, &k.Reach); err != nil {
			return nil, err
		}
		plain, err := s.openSecret(secret)
		if err != nil {
			return nil, err
		}
		applyIngestDSNs(&k, publicURL, ingestURL, plain)
		out = append(out, k)
	}
	return out, rows.Err()
}

func (s *Store) GetIngestKey(ctx context.Context, orgID, keyID, publicURL, ingestURL string) (IngestKey, error) {
	var k IngestKey
	var secret string
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, dsn_id, public_key, secret_key, reach
		FROM ingest_keys WHERE organisation_id = $1 AND id = $2 AND archived_at IS NULL`,
		orgID, keyID).Scan(&k.ID, &k.Name, &k.DSNID, &k.PublicKey, &secret, &k.Reach)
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

type Issue struct {
	ID                    string     `json:"id"`
	PublicID              string     `json:"public_id"`
	ProjectID             *string    `json:"project_id"`
	ProjectName           *string    `json:"project_name"`
	ProjectKey            *string    `json:"project_key"`
	TeamName              *string    `json:"team_name"`
	Status                string     `json:"status"`
	Title                 string     `json:"title"`
	ExceptionType         *string    `json:"exception_type"`
	Culprit               *string    `json:"culprit"`
	Level                 *string    `json:"level"`
	Count                 int64      `json:"count"`
	CountInCurrentRelease int64      `json:"count_in_current_release"`
	FirstSeen             time.Time  `json:"first_seen"`
	LastSeen              time.Time  `json:"last_seen"`
	FirstRelease          *string    `json:"first_release"`
	LastRelease           *string    `json:"last_release"`
	LastEnvironment       *string    `json:"last_environment"`
	Environments          []string   `json:"environments"`
	Handled               bool       `json:"handled"`
	AssigneeID            *string    `json:"assignee_id"`
	Fingerprint           string     `json:"fingerprint"`
	MutedUntil            *time.Time `json:"muted_until"`
	LinearIssueURL        *string    `json:"linear_issue_url"`
	LinearFile            string     `json:"linear_file"`
}

func parseProjectFilter(projectKeys []string) (keys []string, includeUnassigned bool) {
	seen := map[string]bool{}
	for _, raw := range projectKeys {
		for _, part := range strings.Split(raw, ",") {
			k := strings.TrimSpace(part)
			if k == "" {
				continue
			}
			id := strings.ToLower(k)
			if seen[id] {
				continue
			}
			seen[id] = true
			if id == "unassigned" {
				includeUnassigned = true
				continue
			}
			keys = append(keys, strings.ToUpper(k))
		}
	}
	return keys, includeUnassigned
}

func parseAssigneeFilter(raw []string) (ids []string, includeUnassigned bool) {
	seen := map[string]bool{}
	for _, r := range raw {
		for _, part := range strings.Split(r, ",") {
			s := strings.TrimSpace(part)
			if s == "" {
				continue
			}
			id := strings.ToLower(s)
			if seen[id] {
				continue
			}
			seen[id] = true
			if id == "unassigned" {
				includeUnassigned = true
				continue
			}
			if !assigneeIDRe.MatchString(s) {
				continue
			}
			ids = append(ids, strings.ToLower(s))
		}
	}
	return ids, includeUnassigned
}

func parseStatusFilter(raw []string) (statuses []string, all bool) {
	if len(raw) == 0 {
		return []string{"open"}, false
	}
	seen := map[string]bool{}
	for _, r := range raw {
		for _, part := range strings.Split(r, ",") {
			s := strings.ToLower(strings.TrimSpace(part))
			if s == "" {
				continue
			}
			if s == "all" {
				return nil, true
			}
			if s != "open" && s != "muted" && s != "resolved" && s != "archived" {
				continue
			}
			if seen[s] {
				continue
			}
			seen[s] = true
			statuses = append(statuses, s)
		}
	}
	if len(statuses) == 0 {
		return []string{"open"}, false
	}
	return statuses, false
}

func parseEnvFilter(raw []string) (names []string, all, prod bool) {
	if len(raw) == 0 {
		return nil, false, true
	}
	seen := map[string]bool{}
	for _, r := range raw {
		for _, part := range strings.Split(r, ",") {
			s := strings.TrimSpace(part)
			if s == "" {
				prod = true
				continue
			}
			lower := strings.ToLower(s)
			if lower == "all" {
				return nil, true, false
			}
			if lower == "production" || lower == "prod" {
				prod = true
				continue
			}
			if seen[lower] {
				continue
			}
			seen[lower] = true
			names = append(names, s)
		}
	}
	if !prod && len(names) == 0 {
		return nil, false, true
	}
	return names, false, prod
}

var assigneeIDRe = regexp.MustCompile(`^[1-9][0-9]*$`)

const (
	defaultIssuePageSize = 25
	maxIssuePageSize     = 100
)

func clampIssuePage(page, pageSize int) (int, int) {
	if pageSize < 1 {
		pageSize = defaultIssuePageSize
	}
	if pageSize > maxIssuePageSize {
		pageSize = maxIssuePageSize
	}
	if page < 1 {
		page = 1
	}
	return page, pageSize
}

func likeContains(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return "%" + s + "%"
}

func parseIssueSort(sort, order string) (orderBy string, joinUsers bool, err error) {
	sort = strings.ToLower(strings.TrimSpace(sort))
	order = strings.ToLower(strings.TrimSpace(order))
	if sort == "" {
		sort = "last_seen"
	}
	if order == "" {
		order = "desc"
	}
	if order != "asc" && order != "desc" {
		return "", false, badRequest("order must be asc or desc")
	}
	dir := "ASC"
	if order == "desc" {
		dir = "DESC"
	}
	switch sort {
	case "id":
		return "ORDER BY COALESCE(p.key, 'U') " + dir + ", i.short_id " + dir + ", i.id", false, nil
	case "title":
		return "ORDER BY LOWER(i.title) " + dir + ", i.id", false, nil
	case "status":
		return "ORDER BY CASE i.status WHEN 'open' THEN 0 WHEN 'muted' THEN 1 WHEN 'resolved' THEN 2 WHEN 'archived' THEN 3 ELSE 4 END " + dir + ", i.id", false, nil
	case "assignee":
		return "ORDER BY NULLIF(LOWER(COALESCE(NULLIF(u.name, ''), u.email)), '') " + dir + " NULLS LAST, i.id", true, nil
	case "count":
		return "ORDER BY i.count " + dir + ", i.id", false, nil
	case "last_seen":
		return "ORDER BY i.last_seen " + dir + ", i.id", false, nil
	default:
		return "", false, badRequest("sort must be id, title, status, assignee, count, or last_seen")
	}
}

func issueListScope(user User, query IssueListQuery) (where string, args []any, err error) {
	q := strings.TrimSpace(query.Q)
	if utf8.RuneCountInString(q) > 200 {
		return "", nil, badRequest("Search must be at most 200 characters.")
	}
	where = `
		WHERE i.organisation_id = $1`
	args = []any{user.OrganisationID}
	n := 2
	where, args, n = appendMemberScope(where, args, n, user)
	where, args, n = appendProjectScope(where, args, n, query.ProjectKeys)
	where, args, n = appendAssigneeScope(where, args, n, query.Assignees)
	where, args, n = appendStatusScope(where, args, n, query.Statuses)
	where, args, n = appendEnvScope(where, args, n, query.Envs)
	where, args = appendSearchScope(where, args, n, q)
	return where, args, nil
}

func appendMemberScope(where string, args []any, n int, user User) (string, []any, int) {
	if user.Role == "owner" {
		return where, args, n
	}
	// Members still see unassigned issues; those have no team to join against.
	where += ` AND (i.project_id IS NULL OR t.id IN (SELECT team_id FROM team_members WHERE user_id = $` + itoa(n) + ` AND organisation_id = $1))`
	return where, append(args, user.ID), n + 1
}

func appendProjectScope(where string, args []any, n int, projectKeys []string) (string, []any, int) {
	keys, includeUnassigned := parseProjectFilter(projectKeys)
	if includeUnassigned && len(keys) > 0 {
		where += ` AND (i.project_id IS NULL OR p.key = ANY($` + itoa(n) + `))`
		return where, append(args, keys), n + 1
	}
	if includeUnassigned {
		return where + ` AND i.project_id IS NULL`, args, n
	}
	if len(keys) > 0 {
		where += ` AND p.key = ANY($` + itoa(n) + `)`
		return where, append(args, keys), n + 1
	}
	return where, args, n
}

func appendAssigneeScope(where string, args []any, n int, assignees []string) (string, []any, int) {
	ids, includeUnassigned := parseAssigneeFilter(assignees)
	if includeUnassigned && len(ids) > 0 {
		where += ` AND (i.assignee_id IS NULL OR i.assignee_id::text = ANY($` + itoa(n) + `))`
		return where, append(args, ids), n + 1
	}
	if includeUnassigned {
		return where + ` AND i.assignee_id IS NULL`, args, n
	}
	if len(ids) > 0 {
		where += ` AND i.assignee_id::text = ANY($` + itoa(n) + `)`
		return where, append(args, ids), n + 1
	}
	return where, args, n
}

func appendStatusScope(where string, args []any, n int, statuses []string) (string, []any, int) {
	statusList, all := parseStatusFilter(statuses)
	if all {
		return where, args, n
	}
	where += ` AND i.status = ANY($` + itoa(n) + `)`
	return where, append(args, statusList), n + 1
}

func appendEnvScope(where string, args []any, n int, envs []string) (string, []any, int) {
	names, all, prod := parseEnvFilter(envs)
	if all {
		return where, args, n
	}
	if prod && len(names) > 0 {
		where += ` AND (i.environments && ARRAY['production','prod'] OR i.environments && $` + itoa(n) + `)`
		return where, append(args, names), n + 1
	}
	if prod {
		return where + ` AND i.environments && ARRAY['production','prod']`, args, n
	}
	where += ` AND i.environments && $` + itoa(n)
	return where, append(args, names), n + 1
}

func appendSearchScope(where string, args []any, n int, q string) (string, []any) {
	if q == "" {
		return where, args
	}
	where += ` AND (i.public_id ILIKE $` + itoa(n) + ` ESCAPE '\' OR i.title ILIKE $` + itoa(n) + ` ESCAPE '\')`
	return where, append(args, likeContains(q))
}

func (s *Store) ListIssues(ctx context.Context, user User, query IssueListQuery) (IssueList, error) {
	var out IssueList
	if err := s.expireMutes(ctx, user.OrganisationID); err != nil {
		return out, err
	}
	orderBy, joinUsers, err := parseIssueSort(query.Sort, query.Order)
	if err != nil {
		return out, err
	}
	page, pageSize := clampIssuePage(query.Page, query.PageSize)
	where, args, err := issueListScope(user, query)
	if err != nil {
		return out, err
	}
	countQ := `SELECT COUNT(*) FROM issues i
		LEFT JOIN projects p ON p.id = i.project_id
		LEFT JOIN teams t ON t.id = p.team_id` + where
	if err := s.pool.QueryRow(ctx, countQ, args...).Scan(&out.Total); err != nil {
		return out, err
	}
	pageCount := 1
	if out.Total > 0 {
		pageCount = (out.Total + pageSize - 1) / pageSize
	}
	if page > pageCount {
		page = pageCount
	}
	out.Page = page
	out.PageSize = pageSize
	from := issueSelect
	if joinUsers {
		from += `
		LEFT JOIN users u ON u.id = i.assignee_id`
	}
	n := len(args) + 1
	q := from + where + ` ` + orderBy + ` LIMIT $` + itoa(n) + ` OFFSET $` + itoa(n+1)
	rows, err := s.pool.Query(ctx, q, append(args, pageSize, (page-1)*pageSize)...)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	items, err := scanIssues(rows)
	if err != nil {
		return out, err
	}
	if items == nil {
		items = []Issue{}
	}
	out.Items = items
	return out, nil
}

func (s *Store) expireMutes(ctx context.Context, orgID string) error {
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx, `
		WITH expired AS (
			UPDATE issues
			SET status = 'open', muted_at = NULL, muted_until = NULL, updated_at = $2
			WHERE organisation_id = $1
			  AND status = 'muted'
			  AND muted_until IS NOT NULL
			  AND muted_until <= $2
			RETURNING id
		)
		INSERT INTO issue_history (organisation_id, issue_id, kind, actor_id, created_at, detail)
		SELECT $1, id, 'unmuted', NULL, $2, '{"reason":"expired"}'::jsonb FROM expired`,
		orgID, now)
	return wrap("expire mutes", err)
}

// ParseMutedUntil turns a mute request timestamp into a UTC end time. Nil or empty means forever.
func ParseMutedUntil(raw *string, now time.Time) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(*raw))
	if err != nil {
		t, err = time.Parse(time.RFC3339, strings.TrimSpace(*raw))
	}
	if err != nil {
		return nil, badRequest("muted_until must be an RFC3339 timestamp")
	}
	t = t.UTC()
	if !t.After(now) {
		return nil, badRequest("muted_until must be in the future")
	}
	return &t, nil
}

// SetIssueStatus applies resolve, mute, archive, and their reverses.
// Repeating the current state is a no-op so the UI can retry without a second history row.
func (s *Store) SetIssueStatus(ctx context.Context, user User, publicID, action string, mutedUntil *time.Time) (Issue, *slack.NotifyJob, error) {
	issue, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return issue, nil, err
	}
	kind, err := statusHistoryKind(action)
	if err != nil {
		return issue, nil, err
	}
	if statusActionNoop(issue.Status, action) {
		return issue, nil, nil
	}
	now := time.Now().UTC()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return issue, nil, err
	}
	defer tx.Rollback(ctx)
	if err := applyIssueStatus(ctx, tx, issue.ID, action, mutedUntil, now); err != nil {
		return issue, nil, err
	}
	if err := writeStatusHistory(ctx, tx, issue.ID, user.ID, action, kind, mutedUntil, now); err != nil {
		return issue, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return issue, nil, err
	}
	out, err := s.lookupIssue(ctx, user, publicID)
	if err != nil {
		return out, nil, err
	}
	slackKind, ok := slackKindForStatusAction(action)
	if !ok {
		return out, nil, nil
	}
	job, jerr := s.slackActionJob(ctx, out.ID, slackKind)
	if jerr != nil {
		return out, nil, nil
	}
	return out, job, nil
}

func statusHistoryKind(action string) (string, error) {
	switch action {
	case "resolve":
		return "resolved", nil
	case "unresolve":
		return "unresolved", nil
	case "mute":
		return "muted", nil
	case "unmute":
		return "unmuted", nil
	case "archive":
		return "archived", nil
	case "unarchive":
		return "unarchived", nil
	default:
		return "", fmt.Errorf("unknown action")
	}
}

func statusActionNoop(status, action string) bool {
	if status == "resolved" && action == "resolve" ||
		status == "muted" && action == "mute" ||
		status == "archived" && action == "archive" {
		return true
	}
	return status == "open" && (action == "unresolve" || action == "unmute" || action == "unarchive")
}

func applyIssueStatus(ctx context.Context, tx pgx.Tx, issueID, action string, mutedUntil *time.Time, now time.Time) error {
	var err error
	switch action {
	case "resolve":
		_, err = tx.Exec(ctx, `UPDATE issues SET status = 'resolved', resolved_at = $2, muted_at = NULL, muted_until = NULL, updated_at = $2 WHERE id = $1`, issueID, now)
	case "unresolve":
		_, err = tx.Exec(ctx, `UPDATE issues SET status = 'open', resolved_at = NULL, updated_at = $2 WHERE id = $1`, issueID, now)
	case "mute":
		_, err = tx.Exec(ctx, `UPDATE issues SET status = 'muted', muted_at = $2, muted_until = $3, updated_at = $2 WHERE id = $1`, issueID, now, mutedUntil)
	case "unmute":
		_, err = tx.Exec(ctx, `UPDATE issues SET status = 'open', muted_at = NULL, muted_until = NULL, updated_at = $2 WHERE id = $1`, issueID, now)
	case "archive":
		_, err = tx.Exec(ctx, `UPDATE issues SET status = 'archived', muted_at = NULL, muted_until = NULL, updated_at = $2 WHERE id = $1`, issueID, now)
	case "unarchive":
		_, err = tx.Exec(ctx, `UPDATE issues SET status = 'open', updated_at = $2 WHERE id = $1`, issueID, now)
	}
	return err
}

func writeStatusHistory(ctx context.Context, tx pgx.Tx, issueID, actorID, action, kind string, mutedUntil *time.Time, now time.Time) error {
	actor := actorID
	if action != "mute" {
		return insertHistory(ctx, tx, issueID, kind, &actor, now)
	}
	detail := map[string]any{}
	if mutedUntil != nil {
		detail["muted_until"] = mutedUntil.UTC().Format(time.RFC3339)
	} else {
		detail["forever"] = true
	}
	return insertHistoryDetail(ctx, tx, issueID, kind, &actor, now, detail)
}

func slackKindForStatusAction(action string) (slack.Kind, bool) {
	switch action {
	case "resolve":
		return slack.KindResolved, true
	case "unresolve":
		return slack.KindUnresolved, true
	case "mute":
		return slack.KindMuted, true
	case "unmute":
		return slack.KindUnmuted, true
	default:
		return "", false
	}
}

const issueSelect = `
		SELECT i.id, i.public_id, i.project_id, p.name, p.key, t.name, i.status, i.title,
		       i.exception_type, i.culprit, i.level, i.count, i.count_in_current_release,
		       i.first_seen, i.last_seen, i.first_release, i.last_release, i.last_environment,
		       i.environments, i.handled, i.assignee_id, i.fingerprint, i.muted_until,
		       i.linear_issue_url,
		       CASE
		         WHEN i.project_id IS NULL THEN 'unassigned'
		         WHEN nullif(i.linear_issue_id, '') IS NOT NULL AND i.linear_issue_url IS NULL THEN 'pending'
		         WHEN o.linear_api_key IS NULL THEN 'no_key'
		         WHEN coalesce(nullif(t.linear_team_id, ''), nullif(o.linear_team_id, '')) IS NULL THEN 'no_team'
		         WHEN nullif(p.linear_project_id, '') IS NULL THEN 'no_mapping'
		         ELSE 'ready'
		       END
		FROM issues i
		LEFT JOIN projects p ON p.id = i.project_id
		LEFT JOIN teams t ON t.id = p.team_id
		LEFT JOIN organisations o ON o.id = i.organisation_id`

func scanIssues(rows pgx.Rows) ([]Issue, error) {
	var out []Issue
	for rows.Next() {
		var i Issue
		if err := rows.Scan(
			&i.ID, &i.PublicID, &i.ProjectID, &i.ProjectName, &i.ProjectKey, &i.TeamName, &i.Status, &i.Title,
			&i.ExceptionType, &i.Culprit, &i.Level, &i.Count, &i.CountInCurrentRelease,
			&i.FirstSeen, &i.LastSeen, &i.FirstRelease, &i.LastRelease, &i.LastEnvironment,
			&i.Environments, &i.Handled, &i.AssigneeID, &i.Fingerprint, &i.MutedUntil,
			&i.LinearIssueURL, &i.LinearFile,
		); err != nil {
			return nil, err
		}
		if i.Environments == nil {
			i.Environments = []string{}
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func issuePublicID(projectKey string, shortID int) string {
	if projectKey == "" {
		return fmt.Sprintf("U-%d", shortID)
	}
	return fmt.Sprintf("%s-%d", projectKey, shortID)
}

func applyIngestDSNs(k *IngestKey, publicURL, ingestURL, secret string) {
	switch k.Reach {
	case ReachInternal:
		if ingestURL != "" {
			k.InternalDSN = formatDSN(ingestURL, k.PublicKey, secret, k.DSNID)
		}
	case ReachBoth:
		k.DSN = formatDSN(publicURL, k.PublicKey, secret, k.DSNID)
		if ingestURL != "" {
			k.InternalDSN = formatDSN(ingestURL, k.PublicKey, secret, k.DSNID)
		}
	default:
		k.DSN = formatDSN(publicURL, k.PublicKey, secret, k.DSNID)
	}
}

func formatDSN(publicURL, pub, sec string, dsnID int) string {
	host := strings.TrimRight(publicURL, "/")
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	scheme := "http"
	if strings.HasPrefix(publicURL, "https://") {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s:%s@%s/%d", scheme, pub, sec, host, dsnID)
}

func randomKeyPair() (string, string, error) {
	return randomHex(16), randomHex(16), nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
			continue
		}
		if !prevDash {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "project"
	}
	return out
}

func projectKeyFromName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(name) {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
		if r >= '0' && r <= '9' && b.Len() > 0 {
			b.WriteRune(r)
		}
		if b.Len() == 6 {
			break
		}
	}
	k := b.String()
	if len(k) < 2 {
		k = (k + "APP")[:3]
		k = strings.ToUpper(k)
		if !regexp.MustCompile(`^[A-Z][A-Z0-9]{1,5}$`).MatchString(k) {
			return "APP"
		}
	}
	return k
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func eqFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }
