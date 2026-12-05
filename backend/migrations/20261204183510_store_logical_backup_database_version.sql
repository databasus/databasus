-- +goose Up
ALTER TABLE backups_logical
    ADD COLUMN database_version TEXT NOT NULL DEFAULT '';

-- Logical backups of earlier releases kept no server version. The version recorded for the
-- database is the one those releases already assumed for every one of its backups.
UPDATE backups_logical b
SET database_version = COALESCE(s.version, '')
FROM databases_postgresql_logical s
WHERE s.database_id = b.database_id;

UPDATE backups_logical b
SET database_version = COALESCE(s.version, '')
FROM databases_mysql s
WHERE s.database_id = b.database_id;

UPDATE backups_logical b
SET database_version = COALESCE(s.version, '')
FROM databases_mariadb s
WHERE s.database_id = b.database_id;

UPDATE backups_logical b
SET database_version = COALESCE(s.version, '')
FROM databases_mongodb s
WHERE s.database_id = b.database_id;

-- +goose Down
ALTER TABLE backups_logical
    DROP COLUMN database_version;
