package store

import (
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// MinPasswordLen is the floor for setup, invite accept, and password change.
const MinPasswordLen = 10

// MaxPasswordLen is the bcrypt input limit, counted in characters for the form.
const MaxPasswordLen = 72

const (
	passwordTooShort = "Password must be at least 10 characters."
	passwordTooLong  = "Password must be at most 72 characters."
)

func CheckPassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < MinPasswordLen {
		return badRequest(passwordTooShort)
	}
	if n > MaxPasswordLen || len(password) > MaxPasswordLen {
		return badRequest(passwordTooLong)
	}
	return nil
}

func hashPassword(password string) ([]byte, error) {
	if err := CheckPassword(password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, badRequest(passwordTooLong)
	}
	return hash, nil
}
