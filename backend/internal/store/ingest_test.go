package store

import (
	"regexp"
	"testing"
)

func TestSentryEventID(t *testing.T) {
	t.Parallel()
	const hex = "fc6d8c0c43fc4630ad850ee518f1b9d0"
	if got := sentryEventID(hex); got != hex {
		t.Fatalf("keep: %q", got)
	}
	if got := sentryEventID("FC6D8C0C-43FC-4630-AD85-0EE518F1B9D0"); got != hex {
		t.Fatalf("hyphenated: %q", got)
	}
	got := sentryEventID("")
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(got) {
		t.Fatalf("generated: %q", got)
	}
	if sentryEventID("short") == "short" {
		t.Fatal("short should be replaced")
	}
}
