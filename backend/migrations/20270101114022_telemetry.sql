-- +goose Up
CREATE TABLE telemetry (
    id                        UUID    NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    was_installed_by_ai       BOOLEAN NOT NULL DEFAULT false,
    was_api_token_issued      BOOLEAN NOT NULL DEFAULT false,
    was_api_token_used_by_ai  BOOLEAN NOT NULL DEFAULT false,
    was_api_token_used_by_mcp BOOLEAN NOT NULL DEFAULT false
);

ALTER TABLE telemetry
    ADD CONSTRAINT pk_telemetry
    PRIMARY KEY (id);

ALTER TABLE telemetry
    ADD CONSTRAINT telemetry_singleton
    CHECK (id = '00000000-0000-0000-0000-000000000000');

-- +goose Down
DROP TABLE telemetry;
