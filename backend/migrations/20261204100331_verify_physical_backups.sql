-- +goose Up
ALTER TABLE verification_runs
    ADD COLUMN method TEXT NOT NULL DEFAULT 'LOGICAL';

ALTER TABLE verification_runs
    ADD CONSTRAINT uq_verification_runs_id_method
    UNIQUE (id, method);

ALTER TABLE verification_runs
    ALTER COLUMN backup_id DROP NOT NULL;

-- A logical verification restores one logical backup. A physical one names no row of
-- backups_logical: its chosen backup, if any, lives in verification_runs_physical.
ALTER TABLE verification_runs
    ADD CONSTRAINT chk_verification_runs_backup_by_method
    CHECK ((method = 'LOGICAL') = (backup_id IS NOT NULL));

-- backup_id names a physical backup without a foreign key: the verification is history that must
-- outlive the backup, as the "Data" section of docs/architecture.md allows.
CREATE TABLE verification_runs_physical (
    run_id           UUID        NOT NULL,
    method           TEXT        NOT NULL DEFAULT 'PHYSICAL',
    backup_id        UUID        NULL,
    target_time      TIMESTAMPTZ NULL,
    expected_end_lsn TEXT        NULL,
    reached_lsn      TEXT        NULL,
    restored_to_at   TIMESTAMPTZ NULL,
    database_count   INTEGER     NULL,
    checksums_status TEXT        NULL
);

ALTER TABLE verification_runs_physical
    ADD CONSTRAINT verification_runs_physical_pkey
    PRIMARY KEY (run_id);

ALTER TABLE verification_runs_physical
    ADD CONSTRAINT fk_verification_runs_physical_run
    FOREIGN KEY (run_id, method)
    REFERENCES verification_runs (id, method)
    ON DELETE CASCADE;

-- A manual verification restores either a chosen backup or the target time of a WAL range.
ALTER TABLE verification_runs_physical
    ADD CONSTRAINT chk_verification_runs_physical_one_target
    CHECK (backup_id IS NULL OR target_time IS NULL);

ALTER TABLE verification_runs_physical
    ADD CONSTRAINT chk_verification_runs_physical_database_count
    CHECK (database_count >= 0);

ALTER TABLE verification_configs
    ADD COLUMN after_backup_kinds TEXT[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE verification_configs
    DROP COLUMN after_backup_kinds;

DROP TABLE verification_runs_physical;

DELETE FROM verification_runs
WHERE method <> 'LOGICAL';

ALTER TABLE verification_runs
    DROP CONSTRAINT chk_verification_runs_backup_by_method;

ALTER TABLE verification_runs
    ALTER COLUMN backup_id SET NOT NULL;

ALTER TABLE verification_runs
    DROP CONSTRAINT uq_verification_runs_id_method;

ALTER TABLE verification_runs
    DROP COLUMN method;
