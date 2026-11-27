package store

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// ResolveDatabaseURL reads DATABASE_URL and requires a user and password,
// either in the URL or in PGUSER / PGPASSWORD.
func ResolveDatabaseURL() (string, error) {
	raw := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if raw == "" {
		return "", fmt.Errorf("DATABASE_URL is required")
	}
	user, pass, err := databaseCredentials(raw)
	if err != nil {
		return "", err
	}
	if user == "" {
		return "", fmt.Errorf("database user is required (set it in DATABASE_URL or PGUSER)")
	}
	if pass == "" {
		return "", fmt.Errorf("database password is required (set it in DATABASE_URL or PGPASSWORD)")
	}
	return raw, nil
}

func databaseCredentials(raw string) (user, pass string, err error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", fmt.Errorf("DATABASE_URL: %w", err)
	}
	if u.User != nil {
		user = u.User.Username()
		if p, ok := u.User.Password(); ok {
			pass = p
		}
	}
	if user == "" {
		user = os.Getenv("PGUSER")
	}
	if pass == "" {
		pass = os.Getenv("PGPASSWORD")
	}
	return user, pass, nil
}
