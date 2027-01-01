package store

import (
	"strings"
	"testing"
)

func TestCheckPassword(t *testing.T) {
	t.Parallel()
	if err := CheckPassword("short"); err == nil {
		t.Fatal("expected error")
	}
	if err := CheckPassword("password1"); err == nil {
		t.Fatal("9 runes should fail")
	}
	if err := CheckPassword("password12"); err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword("パスワード一二三四五六七八九十"); err != nil {
		t.Fatal(err)
	}
	if err := CheckPassword(strings.Repeat("a", 73)); err == nil || !strings.Contains(err.Error(), "Password must be at most 72 characters.") {
		t.Fatalf("73 chars: %v", err)
	}
	unicode := strings.Repeat("あ", 25) // 25 runes, 75 bytes
	if err := CheckPassword(unicode); err == nil || !strings.Contains(err.Error(), "Password must be at most 72 characters.") {
		t.Fatalf("unicode: %v", err)
	}
}
