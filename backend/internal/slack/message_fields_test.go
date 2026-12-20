package slack

import (
	"reflect"
	"testing"
)

func TestNormalizeMessageFields(t *testing.T) {
	t.Parallel()
	got, err := NormalizeMessageFields([]string{" Count ", "title", "title", "link"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{FieldTitle, FieldCount, FieldLink}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	got, err = NormalizeMessageFields([]string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty %v", got)
	}
	if _, err := NormalizeMessageFields([]string{"title", "stack"}); err == nil {
		t.Fatal("expected unknown field")
	}
}

func TestResolveMessageFields(t *testing.T) {
	t.Parallel()
	org := []string{FieldTitle, FieldTeam}
	project := []string{FieldCount}
	if got := ResolveMessageFields(org, nil); !reflect.DeepEqual(got, org) {
		t.Fatalf("inherit %v", got)
	}
	if got := ResolveMessageFields(org, project); !reflect.DeepEqual(got, project) {
		t.Fatalf("override %v", got)
	}
	if got := ResolveMessageFields(org, []string{}); len(got) != 0 {
		t.Fatalf("empty override %v", got)
	}
	if got := ResolveMessageFields(nil, nil); !reflect.DeepEqual(got, DefaultMessageFields()) {
		t.Fatalf("default %v", got)
	}
}

func TestHasMessageField(t *testing.T) {
	t.Parallel()
	if !HasMessageField(nil, FieldTeam) {
		t.Fatal("nil uses default")
	}
	if HasMessageField([]string{}, FieldTeam) {
		t.Fatal("empty includes none")
	}
	if !HasMessageField([]string{FieldTeam}, FieldTeam) {
		t.Fatal("listed")
	}
	if HasMessageField([]string{FieldTeam}, FieldCount) {
		t.Fatal("unlisted")
	}
}
