-- +goose Up
-- A Files database is reached only over SSH, so ssh_is_enabled is always true. The ssh_ columns match
-- those of the other database tables, so the same code encrypts and reads them.
-- +goose StatementBegin
CREATE TABLE databases_files (
    database_id                UUID    NOT NULL,
    type                       TEXT    NOT NULL DEFAULT 'FILES',
    paths                      TEXT[]  NOT NULL,
    exclusion_patterns         TEXT[]  NOT NULL DEFAULT '{}',
    ssh_is_enabled             BOOLEAN NOT NULL DEFAULT TRUE,
    ssh_host                   TEXT    NOT NULL,
    ssh_port                   INTEGER NOT NULL DEFAULT 22,
    ssh_username               TEXT    NOT NULL,
    ssh_auth_type              TEXT    NOT NULL DEFAULT 'PASSWORD',
    ssh_password               TEXT    NOT NULL DEFAULT '',
    ssh_private_key            TEXT    NOT NULL DEFAULT '',
    ssh_private_key_passphrase TEXT    NOT NULL DEFAULT ''
);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE databases_files
    ADD CONSTRAINT databases_files_pkey
    PRIMARY KEY (database_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE databases_files
    ADD CONSTRAINT fk_databases_files_database
    FOREIGN KEY (database_id, type)
    REFERENCES databases (id, type)
    ON DELETE CASCADE;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE databases_files
    ADD CONSTRAINT chk_databases_files_ssh_port
    CHECK (ssh_port BETWEEN 1 AND 65535);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE databases_files
    ADD CONSTRAINT chk_databases_files_paths_count
    CHECK (cardinality(paths) BETWEEN 1 AND 50);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE databases_files
    ADD CONSTRAINT chk_databases_files_exclusion_patterns_count
    CHECK (cardinality(exclusion_patterns) <= 100);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE databases_files;
-- +goose StatementEnd
