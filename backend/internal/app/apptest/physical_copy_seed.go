package apptest

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// physicalCopySeed is one copy of a seeded physical artifact. A seed keeps the single storage and
// file name of its artifact, and the copy row carries them, as publication writes them.
type physicalCopySeed struct {
	Table            string
	ArtifactColumn   string
	ArtifactID       uuid.UUID
	DatabaseID       uuid.UUID
	StorageID        uuid.UUID
	FileName         string
	ManifestFileName *string
	IsStored         bool
}

// insertPhysicalCopy links the copy to the selection of its storage in the database's config, or to
// no selection when the storage is not on the list.
func (a *App) insertPhysicalCopy(tb testing.TB, seed physicalCopySeed) {
	tb.Helper()

	status := "PENDING"
	var storedAt *time.Time
	if seed.IsStored {
		status = "STORED"
		storedAt = new(time.Now().UTC())
	}

	columns := "id, " + seed.ArtifactColumn + ", storage_id, config_storage_id, file_name, status, stored_at"
	values := `gen_random_uuid(), @artifactID, @storageID,
		COALESCE((SELECT id FROM backups_config_storages WHERE database_id = @databaseID AND storage_id = @storageID),
			gen_random_uuid()),
		@fileName, @status, @storedAt`
	if seed.ManifestFileName != nil {
		columns += ", manifest_file_name"
		values += ", @manifestFileName"
	}

	a.ExecuteSQL(tb, "INSERT INTO "+seed.Table+" ("+columns+") VALUES ("+values+")", map[string]any{
		"artifactID": seed.ArtifactID, "databaseID": seed.DatabaseID, "storageID": seed.StorageID,
		"fileName": seed.FileName, "manifestFileName": seed.ManifestFileName, "status": status, "storedAt": storedAt,
	})
}

// insertPhysicalBackupCopy gives a completed backup its stored copy and a running one the copy it
// writes. A failed backup keeps a copy only when it already named its file.
func (a *App) insertPhysicalBackupCopy(tb testing.TB, backup physicalBackupCopySeed) {
	tb.Helper()

	if backup.Status != "COMPLETED" && backup.Status != "IN_PROGRESS" && backup.FileName == nil {
		return
	}

	fileName := ""
	if backup.FileName != nil {
		fileName = *backup.FileName
	}

	manifestFileName := ""
	switch {
	case backup.ManifestFileName != nil:
		manifestFileName = *backup.ManifestFileName
	case fileName != "":
		manifestFileName = fileName + ".manifest"
	}

	a.insertPhysicalCopy(tb, physicalCopySeed{
		Table: "backups_physical_copies", ArtifactColumn: "backup_id", ArtifactID: backup.ID,
		DatabaseID: backup.DatabaseID, StorageID: backup.StorageID, FileName: fileName,
		ManifestFileName: &manifestFileName, IsStored: backup.Status == "COMPLETED",
	})
}

type physicalBackupCopySeed struct {
	ID               uuid.UUID
	DatabaseID       uuid.UUID
	StorageID        uuid.UUID
	Status           string
	FileName         *string
	ManifestFileName *string
}

// PhysicalArtifactCopySeed is one more stored copy of a seeded artifact in another storage, the state
// the copy worker leaves once it has copied the artifact there. The copy of a backup names its
// manifest after FileName with a ".manifest" suffix.
type PhysicalArtifactCopySeed struct {
	ArtifactID uuid.UUID
	DatabaseID uuid.UUID
	StorageID  uuid.UUID
	FileName   string
}

func (a *App) InsertPhysicalBackupCopy(tb testing.TB, seed PhysicalArtifactCopySeed) {
	tb.Helper()

	a.insertPhysicalCopy(tb, physicalCopySeed{
		Table: "backups_physical_copies", ArtifactColumn: "backup_id", ArtifactID: seed.ArtifactID,
		DatabaseID: seed.DatabaseID, StorageID: seed.StorageID, FileName: seed.FileName,
		ManifestFileName: new(seed.FileName + ".manifest"), IsStored: true,
	})
}

func (a *App) InsertPhysicalWalSegmentCopy(tb testing.TB, seed PhysicalArtifactCopySeed) {
	tb.Helper()

	a.insertPhysicalCopy(tb, physicalCopySeed{
		Table: "backups_physical_wal_segment_copies", ArtifactColumn: "wal_segment_id", ArtifactID: seed.ArtifactID,
		DatabaseID: seed.DatabaseID, StorageID: seed.StorageID, FileName: seed.FileName,
		ManifestFileName: nil, IsStored: true,
	})
}

// InsertPendingPhysicalWalSegmentCopy plans a copy of a seeded segment in another storage, the state a
// save that adds the storage leaves before the copy worker runs. A planned copy names no file yet.
func (a *App) InsertPendingPhysicalWalSegmentCopy(tb testing.TB, seed PhysicalArtifactCopySeed) {
	tb.Helper()

	a.insertPhysicalCopy(tb, physicalCopySeed{
		Table: "backups_physical_wal_segment_copies", ArtifactColumn: "wal_segment_id", ArtifactID: seed.ArtifactID,
		DatabaseID: seed.DatabaseID, StorageID: seed.StorageID, FileName: seed.FileName,
		ManifestFileName: nil, IsStored: false,
	})
}

func (a *App) InsertPhysicalWalHistoryFileCopy(tb testing.TB, seed PhysicalArtifactCopySeed) {
	tb.Helper()

	a.insertPhysicalCopy(tb, physicalCopySeed{
		Table: "backups_physical_wal_history_file_copies", ArtifactColumn: "wal_history_file_id",
		ArtifactID: seed.ArtifactID, DatabaseID: seed.DatabaseID, StorageID: seed.StorageID,
		FileName: seed.FileName, ManifestFileName: nil, IsStored: true,
	})
}
