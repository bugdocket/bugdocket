package store

import (
	"context"
	"errors"
	"strings"
)

const authAttemptLimit = 10

var ErrTooMany = errors.New("too many attempts, try again later")

func (s *Store) CheckAuthAttempts(ctx context.Context, kind, key string) error {
	kind = strings.TrimSpace(kind)
	key = strings.TrimSpace(strings.ToLower(key))
	if kind == "" || key == "" {
		return nil
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM auth_attempts WHERE attempted_at < now() - interval '1 hour'`)
	var n int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM auth_attempts
		WHERE kind = $1 AND key = $2 AND attempted_at > now() - interval '15 minutes'`,
		kind, key).Scan(&n)
	if err != nil {
		return err
	}
	if n >= authAttemptLimit {
		return ErrTooMany
	}
	return nil
}

func (s *Store) RecordAuthFailure(ctx context.Context, kind, key string) {
	kind = strings.TrimSpace(kind)
	key = strings.TrimSpace(strings.ToLower(key))
	if kind == "" || key == "" {
		return
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO auth_attempts (kind, key) VALUES ($1, $2)`, kind, key)
}

func (s *Store) ClearAuthAttempts(ctx context.Context, kind, key string) {
	kind = strings.TrimSpace(kind)
	key = strings.TrimSpace(strings.ToLower(key))
	if kind == "" || key == "" {
		return
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM auth_attempts WHERE kind = $1 AND key = $2`, kind, key)
}
