package httpapi

import (
	"strings"
	"testing"
)

func TestLinearCommentBodyNamesBugdocket(t *testing.T) {
	t.Parallel()
	got := linearCommentBody("Ada", "ada@example.com", "APP-1", "http://localhost:5173/issues/APP-1", "Looked at the stack")
	if !strings.Contains(got, "From Ada (ada@example.com) via Bugdocket") {
		t.Fatalf("attribution missing\n%s", got)
	}
	if !strings.Contains(got, "Looked at the stack") {
		t.Fatalf("body missing\n%s", got)
	}
	if !strings.Contains(got, "[APP-1](http://localhost:5173/issues/APP-1)") {
		t.Fatalf("link missing\n%s", got)
	}
}
