package store

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMigrateFromLastRelease(t *testing.T) {
	dump := os.Getenv("UPGRADE_DUMP")
	if dump == "" {
		dump = "testdata/upgrade-v0.0.5.sql"
	}
	if _, err := os.Stat(dump); err != nil {
		t.Fatal(err)
	}

	dbURL := newDatabase(t)
	restoreDump(t, dbURL, dump)

	before := readUpgradeSeed(t, dbURL)
	if before.email == "" || before.fingerprint == "" || before.eventID == "" || before.comment == "" {
		t.Fatalf("dump is missing seeded rows: %+v", before)
	}

	ctx := context.Background()
	if err := Migrate(ctx, dbURL); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, dbURL); err != nil {
		t.Fatal("second migrate:", err)
	}

	after := readUpgradeSeed(t, dbURL)
	if after != before {
		t.Fatalf("seeded rows changed:\nbefore %+v\nafter  %+v", before, after)
	}
	if got, want := gooseVersion(t, dbURL), latestMigrationVersion(t); got != want {
		t.Fatalf("goose version %d, want %d", got, want)
	}
	if !hasColumn(t, dbURL, "users", "issue_preview") {
		t.Fatal("expected users.issue_preview after upgrade")
	}
	if !hasColumn(t, dbURL, "issues", "linear_synced_at") {
		t.Fatal("expected issues.linear_synced_at after upgrade")
	}
	if !hasColumn(t, dbURL, "organisations", "linear_poll_interval_seconds") {
		t.Fatal("expected organisations.linear_poll_interval_seconds after upgrade")
	}
	if hasColumn(t, dbURL, "organisations", "linear_poll_after") {
		t.Fatal("organisations.linear_poll_after should be dropped after upgrade")
	}

	db := openUpgradeDB(t, dbURL)
	defer db.Close()
	var preview bool
	if err := db.QueryRow(`SELECT issue_preview FROM users WHERE email = $1`, before.email).Scan(&preview); err != nil {
		t.Fatal(err)
	}
	if !preview {
		t.Fatal("expected users.issue_preview default true")
	}
	var interval int
	if err := db.QueryRow(`SELECT linear_poll_interval_seconds FROM organisations WHERE id = $1`, before.orgID).Scan(&interval); err != nil {
		t.Fatal(err)
	}
	if interval != 30 {
		t.Fatalf("linear_poll_interval_seconds %d, want 30", interval)
	}
}

type upgradeSeed struct {
	orgID       int64
	userID      int64
	email       string
	issueID     int64
	fingerprint string
	eventID     string
	comment     string
}

func readUpgradeSeed(t *testing.T, dbURL string) upgradeSeed {
	t.Helper()
	db := openUpgradeDB(t, dbURL)
	defer db.Close()
	var s upgradeSeed
	err := db.QueryRow(`
		SELECT u.id, u.email, o.id
		FROM users u
		JOIN organisation_members m ON m.user_id = u.id
		JOIN organisations o ON o.id = m.organisation_id
		WHERE u.email = 'admin@bugdocket'`).Scan(&s.userID, &s.email, &s.orgID)
	if err != nil {
		t.Fatal(err)
	}
	err = db.QueryRow(`
		SELECT id, fingerprint FROM issues
		WHERE organisation_id = $1
		ORDER BY id LIMIT 1`, s.orgID).Scan(&s.issueID, &s.fingerprint)
	if err != nil {
		t.Fatal(err)
	}
	err = db.QueryRow(`
		SELECT event_id::text FROM events
		WHERE issue_id = $1
		ORDER BY id LIMIT 1`, s.issueID).Scan(&s.eventID)
	if err != nil {
		t.Fatal(err)
	}
	err = db.QueryRow(`
		SELECT body FROM issue_comments
		WHERE issue_id = $1
		ORDER BY id LIMIT 1`, s.issueID).Scan(&s.comment)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func restoreDump(t *testing.T, dbURL, path string) {
	t.Helper()
	if pgCtrID == "" {
		t.Fatal("postgres container is not running")
	}
	u, err := url.Parse(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	name := strings.TrimPrefix(u.Path, "/")
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cmd := exec.Command("docker", "exec", "-i", pgCtrID, "psql", "-U", "bugdocket", "-d", name, "-v", "ON_ERROR_STOP=1")
	cmd.Stdin = f
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("restore %s: %v\n%s", path, err, out)
	}
}

func openUpgradeDB(t *testing.T, dbURL string) *sql.DB {
	t.Helper()
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		t.Fatal(err)
	}
	return db
}
