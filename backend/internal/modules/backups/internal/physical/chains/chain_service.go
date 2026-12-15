package chains

import (
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

type (
	Deps struct {
		Configs     *config.Service
		Repository  *catalog.Repository
		Backups     *catalog.BackupRepository
		WalSegments *catalog.WalSegmentRepository
		WalHistory  *catalog.WalHistoryRepository
		// SourceClusters keeps every chain, line and WAL lookup inside one source cluster.
		SourceClusters *catalog.SourceClusterRepository
		Copies         *catalog.Copies

		Storages   storages.Module
		Transactor *database.Transactor
	}
	Service struct {
		configs              *config.Service
		repository           *catalog.Repository
		backupRepository     *catalog.BackupRepository
		walSegmentRepository *catalog.WalSegmentRepository
		walHistoryRepository *catalog.WalHistoryRepository
		sourceClusters       *catalog.SourceClusterRepository
		copies               *catalog.Copies

		storages   storages.Module
		transactor *database.Transactor
	}
)

func New(deps Deps) *Service {
	return &Service{
		configs:              deps.Configs,
		repository:           deps.Repository,
		backupRepository:     deps.Backups,
		walSegmentRepository: deps.WalSegments,
		walHistoryRepository: deps.WalHistory,
		sourceClusters:       deps.SourceClusters,
		copies:               deps.Copies,

		storages:   deps.Storages,
		transactor: deps.Transactor,
	}
}
