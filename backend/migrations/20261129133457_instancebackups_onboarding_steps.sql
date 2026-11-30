-- +goose Up
CREATE TABLE instancebackups_onboarding_steps (
    step         TEXT        NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE instancebackups_onboarding_steps
    ADD CONSTRAINT pk_instancebackups_onboarding_steps
    PRIMARY KEY (step);

-- +goose Down
DROP TABLE instancebackups_onboarding_steps;
