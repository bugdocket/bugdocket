package main

import "testing"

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
