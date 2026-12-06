-- +goose Up
-- Most instances serve one person, so new people join by invitation link unless the administrator
-- opens registration again.
ALTER TABLE users_settings
    ALTER COLUMN is_allow_external_registrations SET DEFAULT FALSE;

UPDATE users_settings
SET is_allow_external_registrations = FALSE;

-- Email invitations give way to invitation links. An invited user never finished sign-up, so they
-- leave with the rows that restrict their deletion; the rest cascade. Audit events keep their
-- author snapshot and have no foreign key to users.
DELETE FROM workspaces_members
WHERE user_id IN (SELECT id FROM users WHERE status = 'INVITED');

DELETE FROM backups_download_tokens
WHERE user_id IN (SELECT id FROM users WHERE status = 'INVITED');

DELETE FROM users
WHERE status = 'INVITED';

CREATE TABLE workspaces_invitations (
    id             UUID        NOT NULL,
    workspace_id   UUID        NOT NULL,
    role           TEXT        NOT NULL,
    temporary_name TEXT        NOT NULL,
    token_hash     BYTEA       NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL,
    expires_at     TIMESTAMPTZ NOT NULL
);

ALTER TABLE workspaces_invitations
    ADD CONSTRAINT pk_workspaces_invitations
    PRIMARY KEY (id);

ALTER TABLE workspaces_invitations
    ADD CONSTRAINT fk_workspaces_invitations_workspace
    FOREIGN KEY (workspace_id)
    REFERENCES workspaces (id)
    ON DELETE CASCADE;

ALTER TABLE workspaces_invitations
    ADD CONSTRAINT uq_workspaces_invitations_token_hash
    UNIQUE (token_hash);

CREATE INDEX idx_workspaces_invitations_workspace_order
    ON workspaces_invitations (workspace_id, created_at, id);

CREATE INDEX idx_workspaces_invitations_expires_at
    ON workspaces_invitations (expires_at);

-- +goose Down
DROP TABLE workspaces_invitations;

ALTER TABLE users_settings
    ALTER COLUMN is_allow_external_registrations SET DEFAULT TRUE;
