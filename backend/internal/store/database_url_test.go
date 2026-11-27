package store

import "testing"

func TestResolveDatabaseURL(t *testing.T) {
	t.Setenv("PGUSER", "")
	t.Setenv("PGPASSWORD", "")

	t.Setenv("DATABASE_URL", "")
	if _, err := ResolveDatabaseURL(); err == nil {
		t.Fatal("empty DATABASE_URL: want error")
	}

	t.Setenv("DATABASE_URL", "postgres://127.0.0.1:5432/bugdocket")
	if _, err := ResolveDatabaseURL(); err == nil {
		t.Fatal("no credentials: want error")
	}

	t.Setenv("DATABASE_URL", "postgres://bugdocket@127.0.0.1:5432/bugdocket")
	if _, err := ResolveDatabaseURL(); err == nil {
		t.Fatal("user only: want error")
	}

	t.Setenv("DATABASE_URL", "postgres://bugdocket:secret@127.0.0.1:5432/bugdocket")
	got, err := ResolveDatabaseURL()
	if err != nil {
		t.Fatal(err)
	}
	if got != "postgres://bugdocket:secret@127.0.0.1:5432/bugdocket" {
		t.Fatalf("got %q", got)
	}

	t.Setenv("DATABASE_URL", "postgres://127.0.0.1:5432/bugdocket")
	t.Setenv("PGUSER", "bugdocket")
	t.Setenv("PGPASSWORD", "secret")
	if _, err := ResolveDatabaseURL(); err != nil {
		t.Fatalf("credentials in env: %v", err)
	}
}
