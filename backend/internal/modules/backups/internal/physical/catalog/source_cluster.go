package catalog

import (
	"time"

	"github.com/google/uuid"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

// SourceCluster is one PostgreSQL cluster a physical database was backed up from. Every backup, WAL
// segment and history file belongs to one, and WAL continuity never crosses from one to the next.
// ClosedAt is nil for the current source cluster.
type SourceCluster struct {
	ID         uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	DatabaseID uuid.UUID `gorm:"column:database_id;type:uuid;not null"`

	// SystemIdentifier and WalSegmentSizeBytes are nil for a first source cluster of a database that
	// recorded neither before source clusters existed.
	SystemIdentifier    *string          `gorm:"column:system_identifier;type:text"`
	PostgresqlVersion   pgshared.Version `gorm:"column:postgresql_version;type:text;not null"`
	WalSegmentSizeBytes *int64           `gorm:"column:wal_segment_size_bytes;type:bigint"`

	AdoptedAt time.Time  `gorm:"column:adopted_at"`
	ClosedAt  *time.Time `gorm:"column:closed_at"`
}

func (SourceCluster) TableName() string {
	return "backups_physical_source_clusters"
}

// SourceClusterIdentity is the identity a database's first source cluster takes from its saved
// settings.
type SourceClusterIdentity struct {
	DatabaseID          uuid.UUID
	SystemIdentifier    *string
	PostgresqlVersion   pgshared.Version
	WalSegmentSizeBytes *int64
}
