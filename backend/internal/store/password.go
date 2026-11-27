package store

import (
	"fmt"
	"unicode/utf8"
)

// MinPasswordLen is the floor for setup, invite accept, and password change.
const MinPasswordLen = 10

func CheckPassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLen {
		return badRequest(fmt.Sprintf("password must be at least %d characters", MinPasswordLen))
	}
	return nil
}
