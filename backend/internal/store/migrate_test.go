package store

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"bugdocket/migrations"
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
	if !hasColumn(t, url, "organisations", "slack_message_fields") {
		t.Fatal("expected organisations.slack_message_fields after all migrations")
	}
	if !hasColumn(t, url, "organisations", "slack_notify_commented") {
		t.Fatal("expected organisations.slack_notify_commented after all migrations")
	}
	if !hasColumn(t, url, "organisations", "linear_sync_comments") {
		t.Fatal("expected organisations.linear_sync_comments after all migrations")
	}
	if !hasColumn(t, url, "projects", "slack_notify_commented") {
		t.Fatal("expected projects.slack_notify_commented after all migrations")
	}
	if !hasColumn(t, url, "projects", "linear_sync_comments") {
		t.Fatal("expected projects.linear_sync_comments after all migrations")
	}
	if !hasColumn(t, url, "projects", "slack_message_fields") {
		t.Fatal("expected projects.slack_message_fields after all migrations")
	}
	if !hasColumn(t, url, "issues", "slack_ts") {
		t.Fatal("expected issues.slack_ts after all migrations")
	}
	if !hasTable(t, url, "issue_comments") {
		t.Fatal("expected issue_comments after all migrations")
	}
	if !hasColumn(t, url, "issue_comments", "linear_comment_id") {
		t.Fatal("expected issue_comments.linear_comment_id after all migrations")
	}
	if !hasColumn(t, url, "issues", "linear_synced_at") {
		t.Fatal("expected issues.linear_synced_at after all migrations")
	}
	if !hasColumn(t, url, "issues", "linear_updated_at") {
		t.Fatal("expected issues.linear_updated_at after all migrations")
	}
	if hasColumn(t, url, "organisations", "linear_poll_after") {
		t.Fatal("did not expect organisations.linear_poll_after after all migrations")
	}
	if !hasColumn(t, url, "organisations", "linear_poll_interval_seconds") {
		t.Fatal("expected organisations.linear_poll_interval_seconds after all migrations")
	}
	if !hasColumn(t, url, "users", "issue_preview") {
		t.Fatal("expected users.issue_preview after all migrations")
	}
	if !hasColumn(t, url, "organisations", "onboarding_complete") {
		t.Fatal("expected organisations.onboarding_complete after all migrations")
	}
	if !hasColumn(t, url, "organisations", "onboarding_step") {
		t.Fatal("expected organisations.onboarding_step after all migrations")
	}
	for _, name := range []string{
		"events_org_received_idx",
		"events_project_idx",
		"events_routing_rule_idx",
	} {
		if !hasIndex(t, url, name) {
			t.Fatalf("expected index %s", name)
		}
	}
	if got, want := gooseVersion(t, url), latestMigrationVersion(t); got != want {
		t.Fatalf("goose version %d, want %d", got, want)
	}
}

func TestMigrateDay1HasCurrentSchema(t *testing.T) {
	url := newDatabase(t)
	ctx := context.Background()
	if err := Migrate(ctx, url); err != nil {
		t.Fatal(err)
	}
	for _, col := range [][2]string{
		{"users", "must_change_password"},
		{"issues", "muted_until"},
		{"issues", "slack_ts"},
		{"issue_history", "detail"},
		{"organisations", "slack_bot_token"},
		{"organisations", "slack_notify_muted"},
		{"organisations", "slack_message_fields"},
		{"organisations", "slack_notify_commented"},
		{"organisations", "linear_sync_comments"},
		{"projects", "slack_quiet_environments"},
		{"projects", "slack_message_fields"},
		{"projects", "slack_notify_commented"},
		{"projects", "linear_sync_comments"},
		{"ingest_keys", "reach"},
		{"organisations", "linear_team_id"},
		{"projects", "linear_project_id"},
		{"issue_comments", "linear_comment_id"},
		{"issues", "linear_synced_at"},
		{"issues", "linear_updated_at"},
		{"organisations", "linear_poll_interval_seconds"},
	} {
		if !hasColumn(t, url, col[0], col[1]) {
			t.Fatalf("expected %s.%s in 001", col[0], col[1])
		}
	}
	if got := columnType(t, url, "organisations", "id"); got != "bigint" {
		t.Fatalf("organisations.id type %s", got)
	}
	if got := columnType(t, url, "events", "event_id"); got != "uuid" {
		t.Fatalf("events.event_id type %s", got)
	}
	if !hasTable(t, url, "auth_attempts") {
		t.Fatal("expected auth_attempts")
	}
	if !hasTable(t, url, "grouping_rewrite_rules") {
		t.Fatal("expected grouping_rewrite_rules")
	}
	if !hasTable(t, url, "grouping_fingerprint_rules") {
		t.Fatal("expected grouping_fingerprint_rules")
	}
	if !hasColumn(t, url, "events", "grouping_source") {
		t.Fatal("expected events.grouping_source")
	}
	if !hasTable(t, url, "organisation_members") {
		t.Fatal("expected organisation_members")
	}
	if !hasTable(t, url, "issue_comments") {
		t.Fatal("expected issue_comments")
	}
	if hasColumn(t, url, "users", "organisation_id") {
		t.Fatal("users must not have organisation_id")
	}
	if !hasColumn(t, url, "sessions", "organisation_id") {
		t.Fatal("expected sessions.organisation_id")
	}
	if !hasColumn(t, url, "issue_history", "organisation_id") {
		t.Fatal("expected issue_history.organisation_id")
	}
	if got, want := gooseVersion(t, url), latestMigrationVersion(t); got != want {
		t.Fatalf("goose version %d, want %d", got, want)
	}
}

func hasTable(t *testing.T, url, table string) bool {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name = $1`, table).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func columnType(t *testing.T, url, table, column string) string {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var typ string
	err = db.QueryRow(`
		SELECT data_type FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = $1 AND column_name = $2`,
		table, column).Scan(&typ)
	if err != nil {
		t.Fatal(err)
	}
	return typ
}

func hasIndex(t *testing.T, url, name string) bool {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT count(*) FROM pg_indexes
		WHERE schemaname = 'public' AND indexname = $1`, name).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n == 1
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

func latestMigrationVersion(t *testing.T) int64 {
	t.Helper()
	ents, err := migrations.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var max int64
	n := 0
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		n++
		var v int64
		for _, r := range e.Name() {
			if r < '0' || r > '9' {
				break
			}
			v = v*10 + int64(r-'0')
		}
		if v > max {
			max = v
		}
	}
	if n == 0 || max == 0 {
		t.Fatal("no migration files")
	}
	return max
}
