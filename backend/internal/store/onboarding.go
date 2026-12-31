package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// Onboarding steps persisted after first-run setup, until the owner finishes the wizard.
var onboardingSteps = map[string]bool{
	"dsn":           true,
	"teams":         true,
	"projects":      true,
	"routing":       true,
	"people":        true,
	"notifications": true,
	"integrations":  true,
	"later":         true,
	"ready":         true,
}

// Onboarding reports whether the owner still has the first-run wizard to finish.
func (s *Store) Onboarding(ctx context.Context) (needs bool, step string, err error) {
	setup, err := s.NeedsSetup(ctx)
	if err != nil {
		return false, "", err
	}
	if setup {
		return false, "", nil
	}
	err = s.pool.QueryRow(ctx, `
		SELECT NOT onboarding_complete, onboarding_step
		FROM organisations
		ORDER BY id
		LIMIT 1`).Scan(&needs, &step)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "", nil
	}
	return needs, step, wrap("onboarding", err)
}

// SetOnboardingStep records the current first-run wizard panel.
func (s *Store) SetOnboardingStep(ctx context.Context, orgID, step string) error {
	if !onboardingSteps[step] {
		return badRequest("unknown onboarding step")
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE organisations
		SET onboarding_step = $2, updated_at = now()
		WHERE id = $1 AND onboarding_complete = false`, orgID, step)
	if err != nil {
		return wrap("set onboarding step", err)
	}
	if tag.RowsAffected() == 0 {
		return conflict("onboarding already finished")
	}
	return nil
}

// CompleteOnboarding ends the first-run wizard. It does not reopen.
func (s *Store) CompleteOnboarding(ctx context.Context, orgID string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE organisations
		SET onboarding_complete = true, onboarding_step = 'done', updated_at = now()
		WHERE id = $1`, orgID)
	return wrap("complete onboarding", err)
}
