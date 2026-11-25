package store

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"bugdocket/migrations"

	"github.com/pressly/goose/v3"
)

func TestMigrateAppliesAllAndIsIdempotent(t *testing.T) {
	url := newDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, url); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, url); err != nil {
		t.Fatal("second migrate:", err)
	}
	if !hasColumn(t, url, "issues", "muted_until") {
		t.Fatal("expected issues.muted_until after all migrations")
	}
	if !hasColumn(t, url, "issue_history", "detail") {
		t.Fatal("expected issue_history.detail after all migrations")
	}
	if !hasColumn(t, url, "organisations", "slack_notify_resolved") {
		t.Fatal("expected organisations.slack_notify_resolved after all migrations")
	}
	if !hasColumn(t, url, "organisations", "slack_notify_muted") {
		t.Fatal("expected organisations.slack_notify_muted after all migrations")
	}
	if !hasColumn(t, url, "issues", "slack_ts") {
		t.Fatal("expected issues.slack_ts after all migrations")
	}
	if got, want := gooseVersion(t, url), int64(migrationCount(t)); got != want {
		t.Fatalf("goose version %d, want %d", got, want)
	}
}

func TestMigrateUpgradeFromV1(t *testing.T) {
	url := newDatabase(t)
	ctx := context.Background()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if hasColumn(t, url, "issues", "muted_until") {
		t.Fatal("muted_until should not exist after 001")
	}
	if hasColumn(t, url, "issue_history", "detail") {
		t.Fatal("issue_history.detail should not exist after 001")
	}
	if err := Migrate(ctx, url); err != nil {
		t.Fatal("upgrade migrate:", err)
	}
	if !hasColumn(t, url, "issues", "muted_until") {
		t.Fatal("expected issues.muted_until after upgrade")
	}
	if !hasColumn(t, url, "issue_history", "detail") {
		t.Fatal("expected issue_history.detail after upgrade")
	}
	if got, want := gooseVersion(t, url), int64(migrationCount(t)); got != want {
		t.Fatalf("goose version %d, want %d", got, want)
	}
}

func hasColumn(t *testing.T, url, table, column string) bool {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT count(*) FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2`,
		table, column).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func gooseVersion(t *testing.T, url string) int64 {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var v int64
	err = db.QueryRow(`SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func migrationCount(t *testing.T) int {
	t.Helper()
	ents, err := migrations.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".sql") {
			n++
		}
	}
	if n == 0 {
		t.Fatal("no migration files")
	}
	return n
}
