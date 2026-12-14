-- +goose Up
ALTER TABLE storages_s3 ADD COLUMN object_lock_days INTEGER;

ALTER TABLE storages_s3
    ADD CONSTRAINT positive_object_lock_days
    CHECK (object_lock_days > 0);

ALTER TABLE storages_pending_file_deletions ADD COLUMN requires_destination BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE storages_file_destinations (
    storage_id         UUID NOT NULL,
    file_name          TEXT NOT NULL,
    endpoint           TEXT CHECK (endpoint <> ''),
    region             TEXT NOT NULL,
    bucket             TEXT CHECK (bucket <> ''),
    prefix             TEXT NOT NULL,
    is_virtual_hosted_style BOOLEAN NOT NULL,
    requires_lock      BOOLEAN NOT NULL DEFAULT FALSE,
    protected_until    TIMESTAMPTZ,
    has_legal_hold     BOOLEAN NOT NULL DEFAULT FALSE,
    has_failed_check   BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (storage_id, file_name)
);

ALTER TABLE storages_file_destinations
    ADD CONSTRAINT fk_s3_files_storage
    FOREIGN KEY (storage_id) REFERENCES storages (id)
    ON DELETE CASCADE;

INSERT INTO storages_file_destinations (storage_id, file_name, endpoint, region, bucket, prefix, is_virtual_hosted_style)
SELECT storage_id, file_name,
    NULLIF(regexp_replace(
        split_part(split_part(
            COALESCE(NULLIF(s3_endpoint, ''), 'https://s3.' || s3_region || '.amazonaws.com'),
            '?', 1
        ), '#', 1),
        '^((https?://)?)[^/]*@', '\1'
    ), ''),
    s3_region, NULLIF(s3_bucket, ''), COALESCE(s3_prefix, ''), s3_use_virtual_hosted_style
FROM (
    SELECT storage_id, file_name FROM storages_pending_file_deletions
    UNION SELECT storage_id, file_name FROM backups_logical_copies
    UNION SELECT storage_id, file_name FROM backups_physical_copies
    UNION SELECT storage_id, manifest_file_name FROM backups_physical_copies
    UNION SELECT storage_id, file_name FROM backups_physical_wal_segment_copies
    UNION SELECT storage_id, file_name FROM backups_physical_wal_history_file_copies
    UNION SELECT storage_id, file_name FROM instancebackups_copies
) AS files JOIN storages_s3 USING (storage_id)
WHERE file_name <> '';

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM storages_file_destinations)
       OR EXISTS (SELECT FROM storages_s3 WHERE object_lock_days IS NOT NULL) THEN
        RAISE EXCEPTION 'Cannot discard S3 file destinations or protection';
    END IF;
END $$;
-- +goose StatementEnd

DROP TABLE storages_file_destinations;
ALTER TABLE storages_pending_file_deletions DROP COLUMN requires_destination;
ALTER TABLE storages_s3 DROP COLUMN object_lock_days;
