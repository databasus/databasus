-- +goose Up
CREATE TABLE users_api_tokens (
    id           UUID        NOT NULL DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL,
    name         TEXT        NOT NULL,
    token_sha256 TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL
);

ALTER TABLE users_api_tokens
    ADD CONSTRAINT pk_users_api_tokens
    PRIMARY KEY (id);

ALTER TABLE users_api_tokens
    ADD CONSTRAINT uq_users_api_tokens_token_sha256
    UNIQUE (token_sha256);

ALTER TABLE users_api_tokens
    ADD CONSTRAINT fk_users_api_tokens_user_id
    FOREIGN KEY (user_id)
    REFERENCES users (id)
    ON DELETE CASCADE;

CREATE INDEX idx_users_api_tokens_user_id
    ON users_api_tokens (user_id, created_at DESC, id DESC);

-- +goose Down
DROP TABLE users_api_tokens;
