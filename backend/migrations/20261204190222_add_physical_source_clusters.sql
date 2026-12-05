-- +goose Up
CREATE TABLE backups_physical_source_clusters (
    id                     UUID        NOT NULL DEFAULT gen_random_uuid(),
    database_id            UUID        NOT NULL,
    system_identifier      TEXT        NULL,
    postgresql_version     TEXT        NOT NULL,
    wal_segment_size_bytes BIGINT      NULL,
    adopted_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at              TIMESTAMPTZ NULL
);

ALTER TABLE backups_physical_source_clusters
    ADD CONSTRAINT pk_backups_physical_source_clusters
    PRIMARY KEY (id);

ALTER TABLE backups_physical_source_clusters
    ADD CONSTRAINT fk_backups_physical_source_clusters_database
    FOREIGN KEY (database_id)
    REFERENCES databases (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_source_clusters
    ADD CONSTRAINT ck_backups_physical_source_clusters_wal_segment_size
    CHECK (wal_segment_size_bytes > 0);

-- A database streams from one cluster at a time, so two adoptions that race create one current cluster.
CREATE UNIQUE INDEX uq_backups_physical_source_clusters_open_database
    ON backups_physical_source_clusters (database_id)
    WHERE closed_at IS NULL;

CREATE INDEX idx_backups_physical_source_clusters_database_adopted_at
    ON backups_physical_source_clusters (database_id, adopted_at);

-- Every physical database gets its first source cluster from its recorded identity, also when no system
-- identifier is recorded: backups of such a database exist, because the backup preflight skips the
-- identity check without one.
INSERT INTO backups_physical_source_clusters
    (database_id, system_identifier, postgresql_version, wal_segment_size_bytes, adopted_at)
SELECT
    databases_postgresql_physical.database_id,
    databases_postgresql_physical.system_identifier,
    databases_postgresql_physical.version,
    databases_postgresql_physical.wal_segment_size_bytes,
    COALESCE(
        (SELECT MIN(backups_physical.created_at)
         FROM backups_physical
         WHERE backups_physical.database_id = databases_postgresql_physical.database_id),
        NOW()
    )
FROM databases_postgresql_physical;

ALTER TABLE backups_physical
    ADD COLUMN source_cluster_id UUID NULL;

ALTER TABLE backups_physical_wal_segments
    ADD COLUMN source_cluster_id UUID NULL;

ALTER TABLE backups_physical_wal_history_files
    ADD COLUMN source_cluster_id UUID NULL;

UPDATE backups_physical
SET source_cluster_id = backups_physical_source_clusters.id
FROM backups_physical_source_clusters
WHERE backups_physical_source_clusters.database_id = backups_physical.database_id;

UPDATE backups_physical_wal_segments
SET source_cluster_id = backups_physical_source_clusters.id
FROM backups_physical_source_clusters
WHERE backups_physical_source_clusters.database_id = backups_physical_wal_segments.database_id;

UPDATE backups_physical_wal_history_files
SET source_cluster_id = backups_physical_source_clusters.id
FROM backups_physical_source_clusters
WHERE backups_physical_source_clusters.database_id = backups_physical_wal_history_files.database_id;

ALTER TABLE backups_physical
    ALTER COLUMN source_cluster_id SET NOT NULL;

ALTER TABLE backups_physical_wal_segments
    ALTER COLUMN source_cluster_id SET NOT NULL;

ALTER TABLE backups_physical_wal_history_files
    ALTER COLUMN source_cluster_id SET NOT NULL;

ALTER TABLE backups_physical
    ADD CONSTRAINT fk_backups_physical_source_cluster
    FOREIGN KEY (source_cluster_id)
    REFERENCES backups_physical_source_clusters (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_wal_segments
    ADD CONSTRAINT fk_backups_physical_wal_segments_source_cluster
    FOREIGN KEY (source_cluster_id)
    REFERENCES backups_physical_source_clusters (id)
    ON DELETE RESTRICT;

ALTER TABLE backups_physical_wal_history_files
    ADD CONSTRAINT fk_backups_physical_wal_history_files_source_cluster
    FOREIGN KEY (source_cluster_id)
    REFERENCES backups_physical_source_clusters (id)
    ON DELETE RESTRICT;

CREATE INDEX idx_backups_physical_source_cluster_id
    ON backups_physical (source_cluster_id);

ALTER TABLE backups_physical_wal_segments
    DROP CONSTRAINT uq_backups_physical_wal_segments_database_timeline_start_lsn;

-- A cluster loaded from a dump starts its WAL positions again, so only the source cluster keeps WAL
-- of two clusters apart.
ALTER TABLE backups_physical_wal_segments
    ADD CONSTRAINT uq_backups_physical_wal_segments_source_cluster_timeline_start_lsn
    UNIQUE (source_cluster_id, timeline_id, start_lsn);

ALTER TABLE backups_physical_wal_history_files
    DROP CONSTRAINT uq_backups_physical_wal_history_files_database_timeline;

ALTER TABLE backups_physical_wal_history_files
    ADD CONSTRAINT uq_backups_physical_wal_history_files_source_cluster_timeline
    UNIQUE (source_cluster_id, timeline_id);

-- The source cluster a verification was claimed for, without a foreign key: the verification is
-- history that outlives the cluster's rows, as backup_id next to it does.
ALTER TABLE verification_runs_physical
    ADD COLUMN source_cluster_id UUID NULL;

-- +goose Down
ALTER TABLE verification_runs_physical
    DROP COLUMN source_cluster_id;

-- Fails when two source clusters of one database archived the same timeline position: the old keys
-- cannot hold both, and rolling back would merge the WAL of two clusters.
ALTER TABLE backups_physical_wal_history_files
    DROP CONSTRAINT uq_backups_physical_wal_history_files_source_cluster_timeline;

ALTER TABLE backups_physical_wal_history_files
    ADD CONSTRAINT uq_backups_physical_wal_history_files_database_timeline
    UNIQUE (database_id, timeline_id);

ALTER TABLE backups_physical_wal_segments
    DROP CONSTRAINT uq_backups_physical_wal_segments_source_cluster_timeline_start_lsn;

ALTER TABLE backups_physical_wal_segments
    ADD CONSTRAINT uq_backups_physical_wal_segments_database_timeline_start_lsn
    UNIQUE (database_id, timeline_id, start_lsn);

DROP INDEX idx_backups_physical_source_cluster_id;

ALTER TABLE backups_physical_wal_history_files
    DROP COLUMN source_cluster_id;

ALTER TABLE backups_physical_wal_segments
    DROP COLUMN source_cluster_id;

ALTER TABLE backups_physical
    DROP COLUMN source_cluster_id;

DROP TABLE backups_physical_source_clusters;
