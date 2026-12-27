-- +goose Up
INSERT INTO instancebackups_onboarding_steps (step, completed_at)
SELECT 'SETUP_CHOICE', CURRENT_TIMESTAMP
WHERE EXISTS (SELECT 1 FROM databases)
ON CONFLICT (step) DO NOTHING;

-- +goose Down
-- Automatic and manual completions are indistinguishable. Keep both.
