package store

import (
	"strings"
	"testing"
)

func TestResolveSecretKey(t *testing.T) {
	t.Setenv("SECRET_KEY", "")
	if _, err := ResolveSecretKey(); err == nil {
		t.Fatal("empty SECRET_KEY: want error")
	}
	t.Setenv("SECRET_KEY", "too-short")
	if _, err := ResolveSecretKey(); err == nil {
		t.Fatal("short SECRET_KEY: want error")
	}
	t.Setenv("SECRET_KEY", strings.Repeat("a", 32))
	got, err := ResolveSecretKey()
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.Repeat("a", 32) {
		t.Fatalf("got %q", got)
	}
}

func TestSecretBoxRoundTrip(t *testing.T) {
	box, err := NewSecretBox(strings.Repeat("k", 32))
	if err != nil {
		t.Fatal(err)
	}
	ct, err := box.Seal("xoxb-secret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ct, "v1:") {
		t.Fatalf("ciphertext %q", ct)
	}
	if strings.Contains(ct, "xoxb-secret") {
		t.Fatal("plaintext leaked into blob")
	}
	pt, err := box.Open(ct)
	if err != nil {
		t.Fatal(err)
	}
	if pt != "xoxb-secret" {
		t.Fatalf("got %q", pt)
	}
	if _, err := box.Open("xoxb-secret"); err == nil {
		t.Fatal("plaintext blob: want error")
	}
}

func TestSecretBoxWrongKey(t *testing.T) {
	a, err := NewSecretBox(strings.Repeat("a", 32))
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewSecretBox(strings.Repeat("b", 32))
	if err != nil {
		t.Fatal(err)
	}
	ct, err := a.Seal("token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Open(ct); err == nil {
		t.Fatal("wrong key: want error")
	}
}
