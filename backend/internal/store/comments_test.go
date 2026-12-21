package store

import (
	"errors"
	"strings"
	"testing"
)

func TestCommentBody(t *testing.T) {
	t.Parallel()
	if _, err := commentBody("   "); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("empty: %v", err)
	}
	got, err := commentBody("  **retry** the worker  ")
	if err != nil || got != "**retry** the worker" {
		t.Fatalf("trim: %q %v", got, err)
	}
	if _, err := commentBody(strings.Repeat("a", maxCommentBytes+1)); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("too long: %v", err)
	}
	if _, err := commentBody("ok\xff"); !errors.Is(err, ErrBadRequest) {
		t.Fatalf("utf-8: %v", err)
	}
}
