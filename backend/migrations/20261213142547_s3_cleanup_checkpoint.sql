-- +goose Up
CREATE TYPE storages_cleanup_entry AS (
    key       TEXT,
    versionid TEXT,
    uploadid  TEXT
);

-- +goose StatementBegin
CREATE FUNCTION storages_valid_cleanup_entries(
    entries storages_cleanup_entry[], needs_version BOOLEAN, needs_upload BOOLEAN
) RETURNS BOOLEAN LANGUAGE SQL IMMUTABLE AS $$
    SELECT NOT EXISTS (
        SELECT FROM unnest(entries) AS entry
        WHERE NULLIF(entry.key, '') IS NULL
           OR (entry.versionid <> '') IS DISTINCT FROM needs_version
           OR (entry.uploadid <> '') IS DISTINCT FROM needs_upload
    )
$$;
-- +goose StatementEnd

CREATE TYPE storages_cleanup_cursor AS (key TEXT, id TEXT);

CREATE TYPE storages_cleanup_page AS (
    start_cursor storages_cleanup_cursor,
    is_multipart BOOLEAN,
    digest TEXT
);

CREATE DOMAIN storages_checked_page AS storages_cleanup_page
    NOT NULL CHECK (
        (VALUE).is_multipart IS NOT NULL AND
        ((VALUE).start_cursor).key IS NOT NULL AND
        ((VALUE).start_cursor).id IS NOT NULL AND
        (((VALUE).start_cursor).id <> '' OR ((VALUE).start_cursor).key = '') AND
        (VALUE).digest IS NOT NULL AND (VALUE).digest ~ '^[0-9a-f]{64}$'
    );

CREATE TABLE storages_file_cleanup_checkpoints (
    deletion_id    UUID PRIMARY KEY,
    destination    SMALLINT[] NOT NULL,
    is_unversioned BOOLEAN NOT NULL,
    is_multipart   BOOLEAN NOT NULL,
    is_complete    BOOLEAN NOT NULL,
    is_deleting    BOOLEAN NOT NULL,
    data           storages_cleanup_entry[] NOT NULL,
    markers        storages_cleanup_entry[] NOT NULL,
    uploads        storages_cleanup_entry[] NOT NULL,
    scan_cursor       storages_cleanup_cursor NOT NULL DEFAULT ROW('', ''),
    requires_versions BOOLEAN NOT NULL DEFAULT false,
    is_rechecking     BOOLEAN NOT NULL DEFAULT false,
    verified_data     INTEGER NOT NULL DEFAULT 0,
    verified_markers  INTEGER NOT NULL DEFAULT 0,
    verified_uploads  INTEGER NOT NULL DEFAULT 0,
    has_deleted_keys  BOOLEAN NOT NULL DEFAULT false,
    is_final_recheck  BOOLEAN NOT NULL DEFAULT false,
    pending_pages     storages_checked_page[] NOT NULL DEFAULT '{}'
);

ALTER TABLE storages_file_cleanup_checkpoints
    ADD CONSTRAINT ck_storages_cleanup_progress
    CHECK (cardinality(destination) = 32
        AND storages_valid_cleanup_entries(data, NOT is_unversioned, false)
        AND storages_valid_cleanup_entries(markers, true, false)
        AND storages_valid_cleanup_entries(uploads, false, true)
        AND (NOT is_complete OR is_multipart)
        AND (NOT is_deleting OR is_complete)
        AND (NOT is_unversioned OR cardinality(markers) = 0)
        AND (is_rechecking OR is_multipart OR cardinality(uploads) = 0)
        AND (NOT requires_versions OR NOT is_unversioned)
        AND (NOT is_final_recheck OR is_rechecking)
        AND (scan_cursor).key IS NOT NULL AND (scan_cursor).id IS NOT NULL
        AND ((scan_cursor).id <> '' OR (scan_cursor).key = '')
        AND (NOT is_complete OR (scan_cursor).id = '')
        AND verified_data BETWEEN 0 AND cardinality(data)
        AND verified_markers BETWEEN 0 AND cardinality(markers)
        AND verified_uploads BETWEEN 0 AND cardinality(uploads)
        AND (is_final_recheck OR cardinality(pending_pages) = 0)
        AND (is_rechecking OR (verified_data = 0 AND verified_markers = 0 AND verified_uploads = 0))
        AND (NOT is_rechecking OR NOT is_complete OR
             (verified_data = cardinality(data) AND verified_markers = cardinality(markers)
              AND verified_uploads = cardinality(uploads))));

ALTER TABLE storages_file_cleanup_checkpoints
    ADD CONSTRAINT fk_storages_file_cleanup_deletion
    FOREIGN KEY (deletion_id)
    REFERENCES storages_pending_file_deletions (id)
    ON DELETE CASCADE;

-- +goose Down
DROP TABLE storages_file_cleanup_checkpoints;
DROP DOMAIN storages_checked_page;
DROP TYPE storages_cleanup_page;
DROP TYPE storages_cleanup_cursor;
DROP FUNCTION storages_valid_cleanup_entries(storages_cleanup_entry[], BOOLEAN, BOOLEAN);
DROP TYPE storages_cleanup_entry;
