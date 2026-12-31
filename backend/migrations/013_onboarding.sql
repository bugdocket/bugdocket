-- +goose Up
ALTER TABLE organisations
  ADD COLUMN onboarding_complete boolean NOT NULL DEFAULT false,
  ADD COLUMN onboarding_step text NOT NULL DEFAULT '';

-- Installs that already finished first-run setup must not reopen the wizard.
UPDATE organisations o
SET onboarding_complete = true, onboarding_step = 'done'
WHERE EXISTS (SELECT 1 FROM teams t WHERE t.organisation_id = o.id);

-- +goose Down
ALTER TABLE organisations
  DROP COLUMN IF EXISTS onboarding_step,
  DROP COLUMN IF EXISTS onboarding_complete;
