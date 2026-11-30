-- +goose Up
CREATE TABLE backups_physical_copies (
    id                 UUID                     NOT NULL DEFAULT gen_random_uuid(),
    backup_id          UUID                     NOT NULL,
    storage_id         UUID                     NOT NULL,
    config_storage_id  UUID                     NOT NULL,
    file_name          TEXT                     NOT NULL,
    manifest_file_name TEXT                     NOT NULL,
    status             TEXT                     NOT NULL,
    attempt_count      INTEGER                  NOT NULL DEFAULT 0,
    next_attempt_at    TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    last_failed_at     TIMESTAMP WITH TIME ZONE,
    last_error         TEXT,
    stored_at          TIMESTAMP WITH TIME ZONE,
    created_at         TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

ALTER TABLE backups_physical_copies
    ADD CONSTRAINT pk_backups_physical_copies
    PRIMARY KEY (id);

ALTER TABLE backups_physical_copies
    ADD CONSTRAINT uq_backups_physical_copies_backup_storage
    UNIQUE (backup_id, storage_id);

ALTER TABLE backups_physical_copies
    ADD CONSTRAINT ck_backups_physical_copies_attempt_count
    CHECK (attempt_count >= 0);

ALTER TABLE backups_physical_copies
    ADD CONSTRAINT fk_backups_physical_copies_backup
    FOREIGN KEY (backup_id)
    REFERENCES backups_physical (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_copies
    ADD CONSTRAINT fk_backups_physical_copies_storage
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

CREATE TABLE backups_physical_wal_segment_copies (
    id                UUID                     NOT NULL DEFAULT gen_random_uuid(),
    wal_segment_id    UUID                     NOT NULL,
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

ALTER TABLE backups_physical_wal_segment_copies
    ADD CONSTRAINT pk_backups_physical_wal_segment_copies
    PRIMARY KEY (id);

ALTER TABLE backups_physical_wal_segment_copies
    ADD CONSTRAINT uq_backups_physical_wal_segment_copies_segment_storage
    UNIQUE (wal_segment_id, storage_id);

ALTER TABLE backups_physical_wal_segment_copies
    ADD CONSTRAINT ck_backups_physical_wal_segment_copies_attempt_count
    CHECK (attempt_count >= 0);

ALTER TABLE backups_physical_wal_segment_copies
    ADD CONSTRAINT fk_backups_physical_wal_segment_copies_segment
    FOREIGN KEY (wal_segment_id)
    REFERENCES backups_physical_wal_segments (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_wal_segment_copies
    ADD CONSTRAINT fk_backups_physical_wal_segment_copies_storage
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

CREATE TABLE backups_physical_wal_history_file_copies (
    id                  UUID                     NOT NULL DEFAULT gen_random_uuid(),
    wal_history_file_id UUID                     NOT NULL,
    storage_id          UUID                     NOT NULL,
    config_storage_id   UUID                     NOT NULL,
    file_name           TEXT                     NOT NULL,
    status              TEXT                     NOT NULL,
    attempt_count       INTEGER                  NOT NULL DEFAULT 0,
    next_attempt_at     TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    last_failed_at      TIMESTAMP WITH TIME ZONE,
    last_error          TEXT,
    stored_at           TIMESTAMP WITH TIME ZONE,
    created_at          TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);

ALTER TABLE backups_physical_wal_history_file_copies
    ADD CONSTRAINT pk_backups_physical_wal_history_file_copies
    PRIMARY KEY (id);

ALTER TABLE backups_physical_wal_history_file_copies
    ADD CONSTRAINT uq_backups_physical_wal_history_file_copies_history_storage
    UNIQUE (wal_history_file_id, storage_id);

ALTER TABLE backups_physical_wal_history_file_copies
    ADD CONSTRAINT ck_backups_physical_wal_history_file_copies_attempt_count
    CHECK (attempt_count >= 0);

ALTER TABLE backups_physical_wal_history_file_copies
    ADD CONSTRAINT fk_backups_physical_wal_history_file_copies_history
    FOREIGN KEY (wal_history_file_id)
    REFERENCES backups_physical_wal_history_files (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_wal_history_file_copies
    ADD CONSTRAINT fk_backups_physical_wal_history_file_copies_storage
    FOREIGN KEY (storage_id)
    REFERENCES storages (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_wal_segments
    ADD COLUMN committed_at TIMESTAMP WITH TIME ZONE;

UPDATE backups_physical_wal_segments
SET committed_at = received_at
WHERE file_name IS NOT NULL;

-- The manifest name follows the archive's name on rows written before the manifest had its own column.
INSERT INTO backups_physical_copies
    (backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status, stored_at, created_at)
SELECT
    backups_physical.id,
    backups_physical.storage_id,
    COALESCE(backups_config_storages.id, gen_random_uuid()),
    backups_physical.file_name,
    COALESCE(NULLIF(backups_physical.manifest_file_name, ''), backups_physical.file_name || '.manifest'),
    'STORED',
    COALESCE(backups_physical.completed_at, backups_physical.created_at),
    backups_physical.created_at
FROM backups_physical
LEFT JOIN backups_config_storages
    ON backups_config_storages.database_id = backups_physical.database_id
    AND backups_config_storages.storage_id = backups_physical.storage_id
WHERE backups_physical.status = 'COMPLETED';

INSERT INTO backups_physical_copies
    (backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status, created_at)
SELECT
    backups_physical.id,
    backups_physical.storage_id,
    COALESCE(backups_config_storages.id, gen_random_uuid()),
    COALESCE(backups_physical.file_name, ''),
    COALESCE(
        NULLIF(backups_physical.manifest_file_name, ''),
        NULLIF(backups_physical.file_name, '') || '.manifest',
        ''
    ),
    'PENDING',
    backups_physical.created_at
FROM backups_physical
LEFT JOIN backups_config_storages
    ON backups_config_storages.database_id = backups_physical.database_id
    AND backups_config_storages.storage_id = backups_physical.storage_id
WHERE backups_physical.status = 'IN_PROGRESS';

INSERT INTO backups_physical_wal_segment_copies
    (wal_segment_id, storage_id, config_storage_id, file_name, status, stored_at, created_at)
SELECT
    backups_physical_wal_segments.id,
    backups_physical_wal_segments.storage_id,
    COALESCE(backups_config_storages.id, gen_random_uuid()),
    backups_physical_wal_segments.file_name,
    'STORED',
    backups_physical_wal_segments.received_at,
    backups_physical_wal_segments.received_at
FROM backups_physical_wal_segments
LEFT JOIN backups_config_storages
    ON backups_config_storages.database_id = backups_physical_wal_segments.database_id
    AND backups_config_storages.storage_id = backups_physical_wal_segments.storage_id
WHERE backups_physical_wal_segments.file_name IS NOT NULL;

INSERT INTO backups_physical_wal_history_file_copies
    (wal_history_file_id, storage_id, config_storage_id, file_name, status, stored_at, created_at)
SELECT
    backups_physical_wal_history_files.id,
    backups_physical_wal_history_files.storage_id,
    COALESCE(backups_config_storages.id, gen_random_uuid()),
    backups_physical_wal_history_files.file_name,
    'STORED',
    backups_physical_wal_history_files.created_at,
    backups_physical_wal_history_files.created_at
FROM backups_physical_wal_history_files
LEFT JOIN backups_config_storages
    ON backups_config_storages.database_id = backups_physical_wal_history_files.database_id
    AND backups_config_storages.storage_id = backups_physical_wal_history_files.storage_id;

-- A storage switch kept the WAL a FULL of the new storage needs wherever it was stored, so committed
-- artifacts can live outside the config's storage. Each one gets a copy to make there.
INSERT INTO backups_physical_copies
    (backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status)
SELECT backups_physical.id, backups_config_storages.storage_id, backups_config_storages.id, '', '', 'PENDING'
FROM backups_physical
JOIN backups_config_storages ON backups_config_storages.database_id = backups_physical.database_id
WHERE backups_physical.status = 'COMPLETED'
    AND NOT EXISTS (
        SELECT 1 FROM backups_physical_copies
        WHERE backups_physical_copies.backup_id = backups_physical.id
            AND backups_physical_copies.storage_id = backups_config_storages.storage_id
    );

INSERT INTO backups_physical_wal_segment_copies
    (wal_segment_id, storage_id, config_storage_id, file_name, status)
SELECT backups_physical_wal_segments.id, backups_config_storages.storage_id, backups_config_storages.id, '', 'PENDING'
FROM backups_physical_wal_segments
JOIN backups_config_storages ON backups_config_storages.database_id = backups_physical_wal_segments.database_id
WHERE backups_physical_wal_segments.committed_at IS NOT NULL
    AND NOT EXISTS (
        SELECT 1 FROM backups_physical_wal_segment_copies
        WHERE backups_physical_wal_segment_copies.wal_segment_id = backups_physical_wal_segments.id
            AND backups_physical_wal_segment_copies.storage_id = backups_config_storages.storage_id
    );

INSERT INTO backups_physical_wal_history_file_copies
    (wal_history_file_id, storage_id, config_storage_id, file_name, status)
SELECT
    backups_physical_wal_history_files.id,
    backups_config_storages.storage_id,
    backups_config_storages.id,
    '',
    'PENDING'
FROM backups_physical_wal_history_files
JOIN backups_config_storages ON backups_config_storages.database_id = backups_physical_wal_history_files.database_id
WHERE NOT EXISTS (
    SELECT 1 FROM backups_physical_wal_history_file_copies
    WHERE backups_physical_wal_history_file_copies.wal_history_file_id = backups_physical_wal_history_files.id
        AND backups_physical_wal_history_file_copies.storage_id = backups_config_storages.storage_id
);

CREATE INDEX idx_backups_physical_copies_storage_id
    ON backups_physical_copies (storage_id);

CREATE INDEX idx_backups_physical_copies_pending_next_attempt_at
    ON backups_physical_copies (storage_id, next_attempt_at)
    WHERE status = 'PENDING';

CREATE INDEX idx_backups_physical_wal_segment_copies_storage_id
    ON backups_physical_wal_segment_copies (storage_id);

CREATE INDEX idx_backups_physical_wal_segment_copies_pending_next_attempt_at
    ON backups_physical_wal_segment_copies (storage_id, next_attempt_at)
    WHERE status = 'PENDING';

CREATE INDEX idx_backups_physical_wal_history_file_copies_storage_id
    ON backups_physical_wal_history_file_copies (storage_id);

CREATE INDEX idx_backups_physical_wal_history_file_copies_pending_next_attempt_at
    ON backups_physical_wal_history_file_copies (storage_id, next_attempt_at)
    WHERE status = 'PENDING';

ALTER TABLE backups_physical
    DROP CONSTRAINT ck_backups_physical_completed;

ALTER TABLE backups_physical
    ADD CONSTRAINT ck_backups_physical_completed
    CHECK (status <> 'COMPLETED' OR (start_lsn IS NOT NULL AND stop_lsn IS NOT NULL AND completed_at IS NOT NULL));

DROP INDEX idx_backups_physical_storage_id;

ALTER TABLE backups_physical
    DROP CONSTRAINT fk_backups_physical_storage;

ALTER TABLE backups_physical
    DROP COLUMN storage_id;

ALTER TABLE backups_physical
    DROP COLUMN file_name;

ALTER TABLE backups_physical
    DROP COLUMN manifest_file_name;

DROP INDEX idx_backups_physical_wal_segments_storage_id;

ALTER TABLE backups_physical_wal_segments
    DROP CONSTRAINT fk_backups_physical_wal_segments_storage;

ALTER TABLE backups_physical_wal_segments
    DROP COLUMN storage_id;

ALTER TABLE backups_physical_wal_segments
    DROP COLUMN file_name;

DROP INDEX idx_backups_physical_wal_history_files_storage_id;

ALTER TABLE backups_physical_wal_history_files
    DROP CONSTRAINT fk_backups_physical_wal_history_files_storage;

ALTER TABLE backups_physical_wal_history_files
    DROP COLUMN storage_id;

ALTER TABLE backups_physical_wal_history_files
    DROP COLUMN file_name;

ALTER TABLE backups_configs
    RENAME COLUMN storage_generation TO history_generation;

ALTER TABLE backups_configs
    RENAME CONSTRAINT ck_backups_configs_storage_generation TO ck_backups_configs_history_generation;

ALTER TABLE backups_physical
    RENAME COLUMN storage_generation TO history_generation;

CREATE TABLE backups_storage_write_incidents (
    config_storage_id UUID                     NOT NULL,
    first_failed_at   TIMESTAMP WITH TIME ZONE NOT NULL,
    last_failed_at    TIMESTAMP WITH TIME ZONE NOT NULL,
    last_notified_at  TIMESTAMP WITH TIME ZONE,
    failed_writes     TEXT[]                   NOT NULL DEFAULT '{}'
);

ALTER TABLE backups_storage_write_incidents
    ADD CONSTRAINT pk_backups_storage_write_incidents
    PRIMARY KEY (config_storage_id);

ALTER TABLE backups_storage_write_incidents
    ADD CONSTRAINT fk_backups_storage_write_incidents_config_storage
    FOREIGN KEY (config_storage_id)
    REFERENCES backups_config_storages (id)
    ON DELETE CASCADE;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    RAISE EXCEPTION 'restore a pre-upgrade database backup with its matching binary to roll back';
END;
$$;
-- +goose StatementEnd
