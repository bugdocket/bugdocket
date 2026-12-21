package store

import (
	"strings"
	"testing"
)

func TestIssueListScope(t *testing.T) {
	t.Parallel()
	owner := User{ID: "u1", OrganisationID: "org", Role: "owner"}
	member := User{ID: "u2", OrganisationID: "org", Role: "member"}

	t.Run("defaults to open production", func(t *testing.T) {
		where, args, err := issueListScope(owner, IssueListQuery{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(where, "i.status = ANY($2)") {
			t.Fatalf("status: %s", where)
		}
		if !strings.Contains(where, "ARRAY['production','prod']") {
			t.Fatalf("env: %s", where)
		}
		if len(args) != 2 {
			t.Fatalf("args %#v", args)
		}
	})

	t.Run("member sees unassigned and own teams", func(t *testing.T) {
		where, args, err := issueListScope(member, IssueListQuery{Statuses: []string{"all"}, Envs: []string{"all"}})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(where, "i.project_id IS NULL OR t.id IN") {
			t.Fatalf("member scope: %s", where)
		}
		if len(args) != 2 || args[1] != "u2" {
			t.Fatalf("args %#v", args)
		}
	})

	t.Run("project keys and unassigned", func(t *testing.T) {
		where, args, err := issueListScope(owner, IssueListQuery{
			ProjectKeys: []string{"unassigned,PAY"},
			Statuses:    []string{"all"},
			Envs:        []string{"all"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(where, "i.project_id IS NULL OR p.key = ANY") {
			t.Fatalf("projects: %s", where)
		}
		if len(args) != 2 {
			t.Fatalf("args %#v", args)
		}
	})

	t.Run("search escapes like wildcards", func(t *testing.T) {
		where, args, err := issueListScope(owner, IssueListQuery{
			Q:        "100%",
			Statuses: []string{"all"},
			Envs:     []string{"all"},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(where, "ILIKE") {
			t.Fatalf("search: %s", where)
		}
		if args[len(args)-1] != `%100\%%` {
			t.Fatalf("like %v", args[len(args)-1])
		}
	})

	t.Run("rejects long query", func(t *testing.T) {
		_, _, err := issueListScope(owner, IssueListQuery{Q: strings.Repeat("a", 201)})
		if err == nil {
			t.Fatal("expected length error")
		}
	})
}

func TestConfirmSensitiveAccountChange(t *testing.T) {
	t.Parallel()
	if err := confirmSensitiveAccountChange("a@x", "a@x", "", "", "hash"); err != nil {
		t.Fatal(err)
	}
	if err := confirmSensitiveAccountChange("a@x", "b@x", "", "", "hash"); err == nil {
		t.Fatal("email change needs current password")
	}
}

func TestTagsFromEventKeepsPayloadEnvironment(t *testing.T) {
	t.Parallel()
	env := "staging"
	got := tagsFromEvent(&env, nil, nil, nil, []byte(`{"message":"x","environment":"production"}`))
	if got["environment"] != "production" {
		t.Fatalf("payload env %#v", got)
	}
}

func TestFallbackGroupingExplanation(t *testing.T) {
	t.Parallel()
	g := GroupingInfo{Message: "user 1 failed"}
	fallbackGroupingExplanation(&g)
	if g.Source != "default" || g.NormalisedMessage != "user <num> failed" {
		t.Fatalf("%+v", g)
	}
	g.SDKFingerprint = []string{"checkout"}
	fallbackGroupingExplanation(&g)
	if g.Source != "sdk" {
		t.Fatalf("sdk fallback %+v", g)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	t.Parallel()
	if got := firstNonEmpty("", "  ", "ops"); got != "ops" {
		t.Fatalf("%q", got)
	}
	if got := firstNonEmpty("", " "); got != "" {
		t.Fatalf("%q", got)
	}
}
