-- +goose Up
CREATE TABLE users_sessions (
    id           UUID        NOT NULL DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL,
    token_sha256 TEXT        NOT NULL,
    device       TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL,
    last_used_at TIMESTAMPTZ NOT NULL
);

ALTER TABLE users_sessions
    ADD CONSTRAINT pk_users_sessions
    PRIMARY KEY (id);

ALTER TABLE users_sessions
    ADD CONSTRAINT uq_users_sessions_token_sha256
    UNIQUE (token_sha256);

ALTER TABLE users_sessions
    ADD CONSTRAINT fk_users_sessions_user_id
    FOREIGN KEY (user_id)
    REFERENCES users (id)
    ON DELETE CASCADE;

CREATE INDEX idx_users_sessions_user_id
    ON users_sessions (user_id, last_used_at DESC, id DESC);

-- +goose Down
DROP TABLE users_sessions;
