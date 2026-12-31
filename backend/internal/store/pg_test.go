package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
)

// Postgres tests start postgres:17 with Docker (same image as local compose). Skip with go test -short.

var (
	pgOnce    sync.Once
	pgCtrID   string
	pgURL     string
	pgErr     error
	storeOnce sync.Once
	pgStore   *Store
	storeErr  error
	dbSeq     atomic.Int64
)

func TestMain(m *testing.M) {
	if os.Getenv("SECRET_KEY") == "" {
		_ = os.Setenv("SECRET_KEY", "test-secret-key-not-for-production-use")
	}
	code := m.Run()
	if pgStore != nil {
		pgStore.Close()
	}
	stopPostgres()
	os.Exit(code)
}

func stopPostgres() {
	if pgCtrID == "" {
		return
	}
	_ = exec.Command("docker", "rm", "-fv", pgCtrID).Run()
	pgCtrID = ""
}

func startPostgres(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("requires docker")
	}
	pgOnce.Do(func() {
		name := fmt.Sprintf("bugdocket-pgtest-%d", os.Getpid())
		cmd := exec.Command("docker", "run", "-d", "--rm",
			"--name", name,
			"-e", "POSTGRES_USER=bugdocket",
			"-e", "POSTGRES_PASSWORD=bugdocket",
			"-e", "POSTGRES_DB=bugdocket",
			"-p", "127.0.0.1::5432",
			"--tmpfs", "/var/lib/postgresql/data",
			"postgres:17",
		)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			pgErr = fmt.Errorf("docker run postgres:17: %w\n%s%s", err, stdout.Bytes(), stderr.Bytes())
			return
		}
		id, err := containerIDFromRun(stdout.String())
		if err != nil {
			pgErr = err
			return
		}
		pgCtrID = id
		port, err := waitMappedPostgresPort(pgCtrID)
		if err != nil {
			pgErr = err
			stopPostgres()
			return
		}
		pgURL = fmt.Sprintf("postgres://bugdocket:bugdocket@127.0.0.1:%s/bugdocket?sslmode=disable", port)
		deadline := time.Now().Add(30 * time.Second)
		var last error
		for time.Now().Before(deadline) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			conn, err := pgx.Connect(ctx, pgURL)
			cancel()
			if err == nil {
				conn.Close(context.Background())
				return
			}
			last = err
			time.Sleep(200 * time.Millisecond)
		}
		pgErr = fmt.Errorf("postgres did not become ready: %w", last)
		stopPostgres()
	})
	if pgErr != nil {
		t.Fatal(pgErr)
	}
	return pgURL
}

func containerIDFromRun(stdout string) (string, error) {
	id := strings.TrimSpace(stdout)
	if i := strings.LastIndex(id, "\n"); i >= 0 {
		id = strings.TrimSpace(id[i+1:])
	}
	if len(id) < 12 {
		return "", fmt.Errorf("docker run: no container id in %q", stdout)
	}
	return id, nil
}

func waitMappedPostgresPort(containerID string) (string, error) {
	deadline := time.Now().Add(10 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		port, err := mappedPostgresPort(containerID)
		if err == nil {
			return port, nil
		}
		last = err
		time.Sleep(100 * time.Millisecond)
	}
	if last == nil {
		last = fmt.Errorf("docker inspect: timed out")
	}
	return "", last
}

func mappedPostgresPort(containerID string) (string, error) {
	out, err := exec.Command("docker", "inspect", "-f",
		`{{(index (index .NetworkSettings.Ports "5432/tcp") 0).HostPort}}`,
		containerID).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker inspect: %w\n%s", err, out)
	}
	return hostPortFromInspect(string(out))
}

func hostPortFromInspect(out string) (string, error) {
	port := strings.TrimSpace(out)
	if port == "" || strings.Contains(port, "<no value>") {
		return "", fmt.Errorf("docker inspect: no host port in %q", out)
	}
	if _, err := strconv.Atoi(port); err != nil {
		return "", fmt.Errorf("docker inspect: %q", out)
	}
	return port, nil
}

func testStore(t *testing.T) *Store {
	t.Helper()
	startPostgres(t)
	storeOnce.Do(func() {
		ctx := context.Background()
		if err := Migrate(ctx, pgURL); err != nil {
			storeErr = err
			return
		}
		s, err := Connect(ctx, pgURL)
		if err != nil {
			storeErr = err
			return
		}
		pgStore = s
	})
	if storeErr != nil {
		t.Fatal(storeErr)
	}
	return pgStore
}

func newDatabase(t *testing.T) string {
	t.Helper()
	base := startPostgres(t)
	name := fmt.Sprintf("t%d", dbSeq.Add(1))
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	return u.String()
}

type install struct {
	t     *testing.T
	ctx   context.Context
	store *Store
	user  User
	dsnID int
	pub   string
	sec   string
}

func isolatedStore(t *testing.T) *Store {
	t.Helper()
	url := newDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, url); err != nil {
		t.Fatal(err)
	}
	s, err := Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func setupInstall(t *testing.T) *install {
	t.Helper()
	s := isolatedStore(t)
	ctx := context.Background()
	created, password, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("expected a new admin")
	}
	user, _, err := s.Login(ctx, AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	out, user, err := s.CompleteSetup(ctx, user, SetupInput{
		Name:        "Owner",
		Password:    "password12",
		OrgName:     t.Name(),
		TeamName:    "Engineering",
		ProjectName: "App",
		ProjectKey:  "APP",
	}, "http://127.0.0.1:8080")
	if err != nil {
		t.Fatal(err)
	}
	dsnID, pub, sec := parseTestDSN(t, out.DSN)
	return &install{t: t, ctx: ctx, store: s, user: user, dsnID: dsnID, pub: pub, sec: sec}
}

func (in *install) ingest(raw []byte) {
	in.t.Helper()
	if _, err := in.store.Ingest(in.ctx, in.dsnID, in.pub, in.sec, raw, ListenerPublic); err != nil {
		in.t.Fatal(err)
	}
}

func (in *install) list(status, env string, projects, assignees []string) []Issue {
	in.t.Helper()
	got, err := in.store.ListIssues(in.ctx, in.user, IssueListQuery{
		Statuses: []string{status}, Envs: []string{env}, ProjectKeys: projects, Assignees: assignees,
		Page: 1, PageSize: 100,
	})
	if err != nil {
		in.t.Fatal(err)
	}
	return got.Items
}

func (in *install) listQuery(q IssueListQuery) IssueList {
	in.t.Helper()
	if q.Page == 0 && q.PageSize == 0 {
		q.Page, q.PageSize = 1, 100
	}
	got, err := in.store.ListIssues(in.ctx, in.user, q)
	if err != nil {
		in.t.Fatal(err)
	}
	return got
}

func (in *install) issue(publicID string) Issue {
	in.t.Helper()
	got, err := in.store.lookupIssue(in.ctx, in.user, publicID)
	if err != nil {
		in.t.Fatal(err)
	}
	return got
}

func (in *install) detail(publicID string) IssueDetail {
	in.t.Helper()
	got, err := in.store.GetIssueDetail(in.ctx, in.user, publicID, "")
	if err != nil {
		in.t.Fatal(err)
	}
	return got
}

func (in *install) project(key string) Project {
	in.t.Helper()
	projects, err := in.store.ListProjects(in.ctx, in.user, false)
	if err != nil {
		in.t.Fatal(err)
	}
	for _, p := range projects {
		if p.Key == key {
			return p
		}
	}
	in.t.Fatalf("project %s not found", key)
	return Project{}
}

func (in *install) team(name string) Team {
	in.t.Helper()
	teams, err := in.store.ListTeams(in.ctx, in.user.OrganisationID, false)
	if err != nil {
		in.t.Fatal(err)
	}
	for _, tm := range teams {
		if tm.Name == name {
			return tm
		}
	}
	in.t.Fatalf("team %s not found", name)
	return Team{}
}

func (in *install) invite(email, role string, teamIDs []string) User {
	in.t.Helper()
	inv, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, email, role, teamIDs)
	if err != nil {
		in.t.Fatal(err)
	}
	user, _, err := in.store.AcceptInvite(in.ctx, inv.Token, "member-pass-1")
	if err != nil {
		in.t.Fatal(err)
	}
	return user
}

func testEmail(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	for _, r := range t.Name() {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteByte('-')
		}
	}
	return b.String() + "@example.com"
}

func parseTestDSN(t *testing.T, dsn string) (int, string, string) {
	t.Helper()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	id, err := strconv.Atoi(strings.TrimPrefix(u.Path, "/"))
	if err != nil {
		t.Fatal(err)
	}
	sec, _ := u.User.Password()
	return id, u.User.Username(), sec
}

func eventJSON(t *testing.T, extra map[string]any) []byte {
	t.Helper()
	m := map[string]any{
		"event_id":    randomHex(16),
		"platform":    "python",
		"environment": "production",
		"release":     "1.0.0",
		"level":       "error",
		"exception":   exceptionValues("ValueError", "user 42 failed"),
	}
	for k, v := range extra {
		m[k] = v
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func exceptionValues(typ, value string) map[string]any {
	return map[string]any{
		"values": []any{
			map[string]any{
				"type":  typ,
				"value": value,
				"stacktrace": map[string]any{
					"frames": []any{
						map[string]any{"filename": "app.py", "function": "charge", "in_app": true},
					},
				},
			},
		},
	}
}

func historyKinds(detail IssueDetail) []string {
	out := make([]string, len(detail.History))
	for i, h := range detail.History {
		out[i] = h.Kind
	}
	return out
}

func expiredUnmute(h HistoryEntry) bool {
	if h.Kind != "unmuted" {
		return false
	}
	var d struct {
		Reason string `json:"reason"`
	}
	return json.Unmarshal(h.Detail, &d) == nil && d.Reason == "expired"
}

func TestHostPortFromInspect(t *testing.T) {
	t.Parallel()
	port, err := hostPortFromInspect("  32768 \n")
	if err != nil || port != "32768" {
		t.Fatalf("got %q %v", port, err)
	}
	if _, err := hostPortFromInspect(""); err == nil {
		t.Fatal("empty")
	}
	if _, err := hostPortFromInspect("<no value>"); err == nil {
		t.Fatal("missing")
	}
}

func TestContainerIDFromRun(t *testing.T) {
	t.Parallel()
	id := "f67091b2f2c57b8ef74b6fa0ede8c16646c2ba588f37fb5fcdaf80b9e78167bb"
	got, err := containerIDFromRun("Unable to find image 'postgres:17' locally\n" + id + "\n")
	if err != nil || got != id {
		t.Fatalf("got %q %v", got, err)
	}
	got, err = containerIDFromRun(id)
	if err != nil || got != id {
		t.Fatalf("plain: %q %v", got, err)
	}
	if _, err := containerIDFromRun(""); err == nil {
		t.Fatal("empty")
	}
}

func TestEnsureAdminOnce(t *testing.T) {
	s := isolatedStore(t)
	ctx := context.Background()
	created, password, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !created || password == "" {
		t.Fatalf("created=%v password empty=%v", created, password == "")
	}
	again, againPassword, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if again || againPassword != "" {
		t.Fatalf("second seed created=%v password=%q", again, againPassword)
	}
	if _, _, err := s.Login(ctx, AdminEmail, password); err != nil {
		t.Fatalf("original password: %v", err)
	}
	needs, err := s.NeedsSetup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !needs {
		t.Fatal("seeded admin still needs setup")
	}
}

func TestCompleteSetup(t *testing.T) {
	s := isolatedStore(t)
	ctx := context.Background()
	_, password, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := s.Login(ctx, AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	out, user, err := s.CompleteSetup(ctx, user, SetupInput{
		Name: "Nick", Password: "password12", OrgName: "Acme",
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "http://127.0.0.1:8080")
	if err != nil {
		t.Fatal(err)
	}
	if out.ProjectKey != "APP" || out.DSN == "" {
		t.Fatalf("setup result: %+v", out)
	}
	if user.Name != "Nick" || user.Email != AdminEmail {
		t.Fatalf("user: %+v", user)
	}
	if _, _, err := s.Login(ctx, AdminEmail, password); err == nil {
		t.Fatal("generated password still worked")
	}
	if _, _, err := s.Login(ctx, AdminEmail, "password12"); err != nil {
		t.Fatalf("new password: %v", err)
	}
	needs, err := s.NeedsSetup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if needs {
		t.Fatal("setup still required")
	}
	onboarding, step, err := s.Onboarding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !onboarding || step != "dsn" {
		t.Fatalf("onboarding after setup: needs=%v step=%q", onboarding, step)
	}
	if err := s.SetOnboardingStep(ctx, user.OrganisationID, "teams"); err != nil {
		t.Fatal(err)
	}
	if err := s.CompleteOnboarding(ctx, user.OrganisationID); err != nil {
		t.Fatal(err)
	}
	onboarding, step, err = s.Onboarding(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if onboarding || step != "done" {
		t.Fatalf("onboarding after finish: needs=%v step=%q", onboarding, step)
	}
	if _, _, err := s.CompleteSetup(ctx, user, SetupInput{
		Name: "Nick", Password: "password12", OrgName: "Acme",
		TeamName: "Engineering", ProjectName: "App", ProjectKey: "APP",
	}, "http://127.0.0.1:8080"); err == nil {
		t.Fatal("second complete succeeded")
	}
}

func TestCompleteSetupRejectsShortPassword(t *testing.T) {
	s := isolatedStore(t)
	ctx := context.Background()
	_, password, err := s.EnsureAdmin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := s.Login(ctx, AdminEmail, password)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.CompleteSetup(ctx, user, SetupInput{
		Name: "Nick", Password: "secret12", OrgName: "Acme",
		TeamName: "Engineering", ProjectName: "App",
	}, "http://127.0.0.1:8080"); err == nil {
		t.Fatal("short password accepted")
	}
}

func TestAuthAttemptsThrottle(t *testing.T) {
	s := isolatedStore(t)
	ctx := context.Background()
	for i := 0; i < authAttemptLimit; i++ {
		s.RecordAuthFailure(ctx, "login-ip", "1.2.3.4")
	}
	if err := s.CheckAuthAttempts(ctx, "login-ip", "1.2.3.4"); err != ErrTooMany {
		t.Fatalf("got %v want %v", err, ErrTooMany)
	}
	if err := s.CheckAuthAttempts(ctx, "login-ip", "9.9.9.9"); err != nil {
		t.Fatal(err)
	}
	s.ClearAuthAttempts(ctx, "login-ip", "1.2.3.4")
	if err := s.CheckAuthAttempts(ctx, "login-ip", "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
}

func TestPasswordChangeRevokesOtherAccess(t *testing.T) {
	in := setupInstall(t)
	_, keep, err := in.store.Login(in.ctx, AdminEmail, "password12")
	if err != nil {
		t.Fatal(err)
	}
	_, other, err := in.store.Login(in.ctx, AdminEmail, "password12")
	if err != nil {
		t.Fatal(err)
	}
	tok, err := in.store.CreateAPIToken(in.ctx, in.user.ID, in.user.OrganisationID, "mcp", "password12")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, in.user.Name, in.user.Email, "password12", "password99", keep); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.UserBySession(in.ctx, keep); err != nil {
		t.Fatalf("current session: %v", err)
	}
	if _, err := in.store.UserBySession(in.ctx, other); err == nil {
		t.Fatal("other session still valid")
	}
	if _, err := in.store.UserByAPIToken(in.ctx, tok.Token); err == nil {
		t.Fatal("api token still valid")
	}
}

func TestIssuePreviewDefaultAndPatch(t *testing.T) {
	in := setupInstall(t)
	if !in.user.IssuePreview {
		t.Fatal("default issue_preview")
	}
	got, err := in.store.SetIssuePreview(in.ctx, in.user, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.IssuePreview {
		t.Fatal("issue_preview still true")
	}
	again, _, err := in.store.Login(in.ctx, in.user.Email, "password12")
	if err != nil {
		t.Fatal(err)
	}
	if again.IssuePreview {
		t.Fatal("login lost issue_preview")
	}
}

func TestUpdateMeEmailRequiresPassword(t *testing.T) {
	in := setupInstall(t)
	name, email := in.user.Name, in.user.Email
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, "Just a name", email, "", "", ""); err != nil {
		t.Fatalf("name only: %v", err)
	}
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, name, "other@example.com", "", "", ""); err == nil {
		t.Fatal("email change without password")
	}
	if _, err := in.store.UpdateMe(in.ctx, in.user.ID, name, "other@example.com", "wrong-password", "", ""); err == nil {
		t.Fatal("email change with wrong password")
	}
	got, err := in.store.UpdateMe(in.ctx, in.user.ID, name, "other@example.com", "password12", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != "other@example.com" {
		t.Fatalf("email: %q", got.Email)
	}
}

func TestCreateAPITokenRequiresPassword(t *testing.T) {
	in := setupInstall(t)
	if _, err := in.store.CreateAPIToken(in.ctx, in.user.ID, in.user.OrganisationID, "mcp", ""); err == nil {
		t.Fatal("empty password")
	}
	if _, err := in.store.CreateAPIToken(in.ctx, in.user.ID, in.user.OrganisationID, "mcp", "wrong-password"); err == nil {
		t.Fatal("wrong password")
	}
	if _, err := in.store.CreateAPIToken(in.ctx, in.user.ID, in.user.OrganisationID, "mcp", "password12"); err != nil {
		t.Fatal(err)
	}
}

func TestRevokeInvite(t *testing.T) {
	in := setupInstall(t)
	inv, err := in.store.CreateInvite(in.ctx, in.user.OrganisationID, in.user.ID, testEmail(t)+"@example.com", "member", []string{in.team("Engineering").ID})
	if err != nil {
		t.Fatal(err)
	}
	if err := in.store.RevokeInvite(in.ctx, in.user.OrganisationID, inv.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := in.store.InvitePreview(in.ctx, inv.Token); err == nil || !strings.Contains(err.Error(), "invite is no longer valid") {
		t.Fatalf("preview after revoke: %v", err)
	}
	if err := in.store.RevokeInvite(in.ctx, in.user.OrganisationID, inv.ID); err != ErrNotFound {
		t.Fatalf("second revoke: %v", err)
	}
}
