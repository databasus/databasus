package apptest

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

type PhysicalWalHistoryFileSeed struct {
	ID         uuid.UUID `json:"id"         gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	DatabaseID uuid.UUID `json:"databaseId" gorm:"column:database_id;type:uuid;not null"`
	// SourceClusterID defaults to the database's current source cluster.
	SourceClusterID uuid.UUID `json:"sourceClusterId" gorm:"column:source_cluster_id;type:uuid;not null"`
	// StorageID and FileName describe the history file's stored copy.
	StorageID uuid.UUID `json:"storageId" gorm:"-"`

	TimelineID      int    `json:"timelineId"      gorm:"column:timeline_id;type:int;not null"`
	FileName        string `json:"fileName"        gorm:"-"`
	HistoryFilename string `json:"historyFilename" gorm:"column:history_filename;type:text;not null"`

	ParentTimelineID *int    `json:"parentTimelineId" gorm:"column:parent_timeline_id;type:int"`
	ForkLSN          *string `json:"forkLsn"          gorm:"column:fork_lsn;type:pg_lsn"`
	IsConflicting    bool    `json:"isConflicting"    gorm:"column:is_conflicting;type:boolean;not null;default:false"`

	CompressedSizeMb float64 `json:"compressedSizeMb" gorm:"column:compressed_size_mb;type:double precision;not null;default:0"`

	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at"`
}

func (a *App) InsertPhysicalWalHistoryFile(tb testing.TB, seed PhysicalWalHistoryFileSeed) PhysicalWalHistoryFileSeed {
	tb.Helper()
	if seed.ID == uuid.Nil {
		seed.ID = uuid.New()
	}
	if seed.SourceClusterID == uuid.Nil {
		seed.SourceClusterID = a.getCurrentPhysicalSourceClusterID(tb, seed.DatabaseID)
	}
	if seed.TimelineID == 0 {
		seed.TimelineID = 1
	}
	if seed.CreatedAt.IsZero() {
		seed.CreatedAt = time.Now().UTC()
	}
	a.insertPhysicalCatalogRow(tb, "backups_physical_wal_history_files", &seed)
	a.insertPhysicalCopy(tb, physicalCopySeed{
		Table: "backups_physical_wal_history_file_copies", ArtifactColumn: "wal_history_file_id", ArtifactID: seed.ID,
		DatabaseID: seed.DatabaseID, StorageID: seed.StorageID, FileName: seed.FileName,
		ManifestFileName: nil, IsStored: true,
	})

	return seed
}
