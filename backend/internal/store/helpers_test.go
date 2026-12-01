package store

import (
	"errors"
	"strings"
	"testing"
	"time"

	"bugdocket/internal/grouping"
)

func TestWrap(t *testing.T) {
	t.Parallel()
	if wrap("op", nil) != nil {
		t.Fatal("nil stays nil")
	}
	if got := wrap("list", ErrNotFound); !errors.Is(got, ErrNotFound) || got.Error() != ErrNotFound.Error() {
		t.Fatalf("sentinel wrapping: %v", got)
	}
	if got := wrap("ingest", ErrIngestReach); !errors.Is(got, ErrIngestReach) || got.Error() != ErrIngestReach.Error() {
		t.Fatalf("reach sentinel: %v", got)
	}
	inner := errors.New("connection reset")
	got := wrap("ping database", inner)
	if !errors.Is(got, inner) {
		t.Fatal("should unwrap")
	}
	if got.Error() != "ping database: connection reset" {
		t.Fatalf("got %q", got.Error())
	}
}

func TestIssuePublicID(t *testing.T) {
	t.Parallel()
	if got := issuePublicID("APP", 12); got != "APP-12" {
		t.Fatalf("assigned: %q", got)
	}
	if got := issuePublicID("", 3); got != "U-3" {
		t.Fatalf("unassigned: %q", got)
	}
}

func TestParseAssigneeFilter(t *testing.T) {
	t.Parallel()
	ids, unassigned := parseAssigneeFilter(nil)
	if len(ids) != 0 || unassigned {
		t.Fatalf("empty: %v %v", ids, unassigned)
	}
	ids, unassigned = parseAssigneeFilter([]string{
		"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
		"unassigned",
		"not-a-uuid",
		"AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA",
		" bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb ",
	})
	if !unassigned || len(ids) != 2 || ids[0] != "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" || ids[1] != "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb" {
		t.Fatalf("mixed: %v unassigned=%v", ids, unassigned)
	}
	ids, unassigned = parseAssigneeFilter([]string{"unassigned,cccccccc-cccc-cccc-cccc-cccccccccccc"})
	if !unassigned || len(ids) != 1 {
		t.Fatalf("csv: %v unassigned=%v", ids, unassigned)
	}
}

func TestParseIssueSort(t *testing.T) {
	t.Parallel()
	by, join, err := parseIssueSort("", "")
	if err != nil || join || !strings.Contains(by, "i.last_seen DESC") {
		t.Fatalf("default: %q join=%v err=%v", by, join, err)
	}
	by, join, err = parseIssueSort("COUNT", "ASC")
	if err != nil || join || !strings.Contains(by, "i.count ASC") {
		t.Fatalf("count: %q join=%v err=%v", by, join, err)
	}
	_, join, err = parseIssueSort("assignee", "desc")
	if err != nil || !join {
		t.Fatalf("assignee join: join=%v err=%v", join, err)
	}
	if _, _, err := parseIssueSort("nope", ""); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad sort: %v", err)
	}
	if _, _, err := parseIssueSort("", "sideways"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("bad order: %v", err)
	}
}

func TestLikeContains(t *testing.T) {
	t.Parallel()
	if got := likeContains(`a%b_c\d`); got != `%a\%b\_c\\d%` {
		t.Fatalf("got %q", got)
	}
}

func TestParseProjectFilter(t *testing.T) {
	t.Parallel()
	keys, unassigned := parseProjectFilter(nil)
	if len(keys) != 0 || unassigned {
		t.Fatalf("empty: %v %v", keys, unassigned)
	}
	keys, unassigned = parseProjectFilter([]string{"APP", "pay", "unassigned", "APP", " PAY "})
	if !unassigned || len(keys) != 2 || keys[0] != "APP" || keys[1] != "PAY" {
		t.Fatalf("mixed: %v unassigned=%v", keys, unassigned)
	}
	keys, unassigned = parseProjectFilter([]string{"APP,PAY,unassigned"})
	if !unassigned || len(keys) != 2 {
		t.Fatalf("csv: %v unassigned=%v", keys, unassigned)
	}
}

func TestReachAllowed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		reach, listener string
		ok              bool
	}{
		{ReachExternal, ListenerPublic, true},
		{ReachExternal, ListenerPrivate, false},
		{ReachInternal, ListenerPublic, false},
		{ReachInternal, ListenerPrivate, true},
		{ReachBoth, ListenerPublic, true},
		{ReachBoth, ListenerPrivate, true},
		{ReachExternal, "", false},
		{"other", ListenerPublic, false},
	}
	for _, tc := range cases {
		if got := reachAllowed(tc.reach, tc.listener); got != tc.ok {
			t.Errorf("%s on %s: got %v", tc.reach, tc.listener, got)
		}
	}
}

func TestApplyIngestDSNs(t *testing.T) {
	t.Parallel()
	publicURL := "https://bugs.example.com"
	ingestURL := "https://ingest.internal:8081"
	wantPublic := "https://pub:sec@bugs.example.com/3"
	wantInternal := "https://pub:sec@ingest.internal:8081/3"

	external := IngestKey{PublicKey: "pub", DSNID: 3, Reach: ReachExternal}
	applyIngestDSNs(&external, publicURL, ingestURL, "sec")
	if external.DSN != wantPublic || external.InternalDSN != "" {
		t.Fatalf("external: %+v", external)
	}

	internal := IngestKey{PublicKey: "pub", DSNID: 3, Reach: ReachInternal}
	applyIngestDSNs(&internal, publicURL, ingestURL, "sec")
	if internal.DSN != "" || internal.InternalDSN != wantInternal {
		t.Fatalf("internal: %+v", internal)
	}

	both := IngestKey{PublicKey: "pub", DSNID: 3, Reach: ReachBoth}
	applyIngestDSNs(&both, publicURL, ingestURL, "sec")
	if both.DSN != wantPublic || both.InternalDSN != wantInternal {
		t.Fatalf("both: %+v", both)
	}

	missing := IngestKey{PublicKey: "pub", DSNID: 3, Reach: ReachBoth}
	applyIngestDSNs(&missing, publicURL, "", "sec")
	if missing.DSN != wantPublic || missing.InternalDSN != "" {
		t.Fatalf("both without ingest url: %+v", missing)
	}
}

func TestFormatDSN(t *testing.T) {
	t.Parallel()
	got := formatDSN("http://127.0.0.1:8080", "pub", "sec", 3)
	want := "http://pub:sec@127.0.0.1:8080/3"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSlugifyAndProjectKey(t *testing.T) {
	t.Parallel()
	if slugify("Payments App") != "payments-app" {
		t.Fatalf("slugify: %q", slugify("Payments App"))
	}
	if projectKeyFromName("Payments") != "PAYMEN" {
		t.Fatalf("key: %q", projectKeyFromName("Payments"))
	}
}

func TestMatchRule(t *testing.T) {
	t.Parallel()
	ev := grouping.ParsedEvent{Environment: "staging", Tags: map[string]string{"service": "billing"}}
	if !matchRule([]byte(`{"all":[{"field":"environment","op":"eq","value":"staging"}]}`), "k1", ev) {
		t.Fatal("environment should match")
	}
	if matchRule([]byte(`{"all":[{"field":"environment","op":"eq","value":"production"}]}`), "k1", ev) {
		t.Fatal("environment should not match")
	}
	if !matchRule([]byte(`{"all":[{"field":"tag","key":"service","value":"billing"}]}`), "k1", ev) {
		t.Fatal("tag should match")
	}
	if !matchRule([]byte(`{"all":[{"field":"ingest_key_id","value":"k1"}]}`), "k1", ev) {
		t.Fatal("ingest key should match")
	}
	if matchRule([]byte(`{"all":[]}`), "k1", ev) {
		t.Fatal("empty all should not match")
	}
}

func TestTrimPayload(t *testing.T) {
	t.Parallel()
	got := trimPayload(map[string]any{
		"spans":      []any{1},
		"debug_meta": map[string]any{"a": 1},
		"message":    "ok",
		"request": map[string]any{
			"headers": map[string]any{"Cookie": "x", "Accept": "json"},
		},
	})
	if _, ok := got["spans"]; ok {
		t.Fatal("spans should be stripped")
	}
	if _, ok := got["debug_meta"]; ok {
		t.Fatal("debug_meta should be stripped")
	}
	headers := got["request"].(map[string]any)["headers"].(map[string]any)
	if _, ok := headers["Cookie"]; ok {
		t.Fatal("cookie header should be stripped")
	}
	if headers["Accept"] != "json" {
		t.Fatalf("kept header: %#v", headers)
	}
}

func TestTagsFromEvent(t *testing.T) {
	t.Parallel()
	payload := []byte(`{
		"environment": "production",
		"level": "error",
		"logger": "error-notifier",
		"server_name": "order-handler",
		"tags": {"err_type": "operational", "service": "order-handler"}
	}`)
	tags := tagsFromEvent(nil, nil, nil, nil, payload)
	if tags["err_type"] != "operational" || tags["service"] != "order-handler" {
		t.Fatalf("payload tags: %#v", tags)
	}
	if tags["environment"] != "production" || tags["level"] != "error" || tags["logger"] != "error-notifier" {
		t.Fatalf("deduced tags: %#v", tags)
	}

	env := "staging"
	fallback := tagsFromEvent(&env, nil, nil, nil, []byte(`{`))
	if fallback["environment"] != "staging" {
		t.Fatalf("unparseable payload should use column values: %#v", fallback)
	}
}

func TestParseMutedUntil(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	forever, err := ParseMutedUntil(nil, now)
	if err != nil || forever != nil {
		t.Fatalf("nil: %v %v", forever, err)
	}
	empty := ""
	forever, err = ParseMutedUntil(&empty, now)
	if err != nil || forever != nil {
		t.Fatalf("empty: %v %v", forever, err)
	}
	raw := "2026-11-25T16:00:00.000Z"
	got, err := ParseMutedUntil(&raw, now)
	if err != nil || got == nil || !got.Equal(now.Add(4*time.Hour)) {
		t.Fatalf("future: %v %v", got, err)
	}
	past := "2026-11-25T11:00:00Z"
	if _, err := ParseMutedUntil(&past, now); err == nil {
		t.Fatal("past should fail")
	}
	bad := "tomorrow"
	if _, err := ParseMutedUntil(&bad, now); err == nil {
		t.Fatal("garbage should fail")
	}
}

func TestAsUUID(t *testing.T) {
	t.Parallel()
	got := asUUID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if got != "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa" {
		t.Fatalf("got %q", got)
	}
	gen := asUUID("short")
	if len(gen) != 36 {
		t.Fatalf("generated %q", gen)
	}
}
