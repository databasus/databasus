-- +goose Up
CREATE TABLE backups_config_storages (
    id          UUID    NOT NULL DEFAULT gen_random_uuid(),
    database_id UUID    NOT NULL,
    storage_id  UUID    NOT NULL,
    position    INTEGER NOT NULL
);

ALTER TABLE backups_config_storages
    ADD CONSTRAINT pk_backups_config_storages
    PRIMARY KEY (id);

ALTER TABLE backups_config_storages
    ADD CONSTRAINT uq_backups_config_storages_database_storage
    UNIQUE (database_id, storage_id);

ALTER TABLE backups_config_storages
    ADD CONSTRAINT uq_backups_config_storages_database_position
    UNIQUE (database_id, position);

ALTER TABLE backups_config_storages
    ADD CONSTRAINT ck_backups_config_storages_position
    CHECK (position >= 0);

ALTER TABLE backups_config_storages
    ADD CONSTRAINT fk_backups_config_storages_config
    FOREIGN KEY (database_id)
    REFERENCES backups_configs (database_id)
    ON DELETE CASCADE;

ALTER TABLE backups_config_storages
    ADD CONSTRAINT fk_backups_config_storages_storage
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

CREATE INDEX idx_backups_config_storages_storage_id
    ON backups_config_storages (storage_id);

CREATE TABLE backups_logical_copies (
    id                UUID                     NOT NULL DEFAULT gen_random_uuid(),
    backup_id         UUID                     NOT NULL,
    storage_id        UUID                     NOT NULL,
    config_storage_id UUID                     NOT NULL,
    file_name         TEXT                     NOT NULL,
    status            TEXT                     NOT NULL,
    attempt_count     INTEGER                  NOT NULL DEFAULT 0,
    next_attempt_at   TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    last_failed_at    TIMESTAMP WITH TIME ZONE,
    last_error        TEXT,
    stored_at         TIMESTAMP WITH TIME ZONE,
    created_at        TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

ALTER TABLE backups_logical_copies
    ADD CONSTRAINT pk_backups_logical_copies
    PRIMARY KEY (id);

ALTER TABLE backups_logical_copies
    ADD CONSTRAINT uq_backups_logical_copies_backup_storage
    UNIQUE (backup_id, storage_id);

ALTER TABLE backups_logical_copies
    ADD CONSTRAINT ck_backups_logical_copies_attempt_count
    CHECK (attempt_count >= 0);

ALTER TABLE backups_logical_copies
    ADD CONSTRAINT fk_backups_logical_copies_backup
    FOREIGN KEY (backup_id)
    REFERENCES backups_logical (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_logical_copies
    ADD CONSTRAINT fk_backups_logical_copies_storage
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

CREATE INDEX idx_backups_logical_copies_storage_id
    ON backups_logical_copies (storage_id);

CREATE INDEX idx_backups_logical_copies_pending_next_attempt_at
    ON backups_logical_copies (next_attempt_at)
    WHERE status = 'PENDING';

INSERT INTO backups_config_storages (database_id, storage_id, position)
SELECT database_id, storage_id, 0
FROM backups_configs
WHERE storage_id IS NOT NULL;

INSERT INTO backups_logical_copies (backup_id, storage_id, config_storage_id, file_name, status, stored_at, created_at)
SELECT
    backups_logical.id,
    backups_logical.storage_id,
    COALESCE(backups_config_storages.id, gen_random_uuid()),
    backups_logical.file_name,
    'STORED',
    backups_logical.created_at,
    backups_logical.created_at
FROM backups_logical
LEFT JOIN backups_config_storages
    ON backups_config_storages.database_id = backups_logical.database_id
    AND backups_config_storages.storage_id = backups_logical.storage_id
WHERE backups_logical.status = 'COMPLETED';

INSERT INTO backups_logical_copies (backup_id, storage_id, config_storage_id, file_name, status, created_at)
SELECT
    backups_logical.id,
    backups_logical.storage_id,
    COALESCE(backups_config_storages.id, gen_random_uuid()),
    backups_logical.file_name,
    'PENDING',
    backups_logical.created_at
FROM backups_logical
LEFT JOIN backups_config_storages
    ON backups_config_storages.database_id = backups_logical.database_id
    AND backups_config_storages.storage_id = backups_logical.storage_id
WHERE backups_logical.status = 'IN_PROGRESS';

DROP INDEX idx_backups_logical_storage_id;

ALTER TABLE backups_logical
    DROP CONSTRAINT fk_backups_logical_storage;

ALTER TABLE backups_logical
    DROP COLUMN storage_id;

ALTER TABLE backups_logical
    DROP COLUMN file_name;

DROP INDEX idx_backups_configs_storage_id;

ALTER TABLE backups_configs
    DROP CONSTRAINT fk_backups_configs_storage;

ALTER TABLE backups_configs
    DROP COLUMN storage_id;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'restore a pre-upgrade database backup with its matching binary to roll back';
END;
$$;
-- +goose StatementEnd
