package main

import "testing"

func TestMermaidKeys(t *testing.T) {
	t.Parallel()
	if got := mermaidKeys(column{pk: true, fk: true}); got != " PK, FK" {
		t.Fatalf("pk+fk: %q", got)
	}
	if got := mermaidKeys(column{pk: true}); got != " PK" {
		t.Fatalf("pk: %q", got)
	}
	if got := mermaidKeys(column{}); got != "" {
		t.Fatalf("none: %q", got)
	}
}

func TestMermaidType(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want string
	}{
		{"uuid", "uuid"},
		{"timestamp with time zone", "timestamptz"},
		{"text[]", "text_array"},
		{`"citext"`, "citext"},
		{"character varying(255)", "character_varying"},
	}
	for _, c := range cases {
		if got := mermaidType(c.in); got != c.want {
			t.Errorf("mermaidType(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
