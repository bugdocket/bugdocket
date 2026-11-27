package store

import "testing"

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
}
