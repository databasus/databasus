package physical

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/cache"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/auditing"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/download"
	"databasus-backend/internal/modules/backups/internal/physical/backuping"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/chains"
	"databasus-backend/internal/modules/backups/internal/physical/clusteradoption"
	"databasus-backend/internal/modules/backups/internal/physical/restorestream"
	"databasus-backend/internal/modules/backups/internal/physical/retention"
	"databasus-backend/internal/modules/backups/internal/physical/streamhealth"
	"databasus-backend/internal/modules/backups/internal/physical/walstreaming"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
	"databasus-backend/internal/modules/backups/internal/usage"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/notifiers"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/workspaces"
)

type Deps struct {
	PrivateTempDir   string
	Usage            *usage.Service
	ExecutionClock   clock.Source
	Repository       *catalog.Repository
	Backups          *catalog.BackupRepository
	WalSegments      *catalog.WalSegmentRepository
	WalHistory       *catalog.WalHistoryRepository
	SourceClusters   *catalog.SourceClusterRepository
	Copies           *catalog.Copies
	WalStreamers     *catalog.WalStreamerRepository
	WalStreamSamples *catalog.WalStreamSampleRepository
	Configs          *config.Service
	Cancellations    *background.CancellationRegistry
	Runs             *background.Group
	UserStreams      *download.UserStreams
	Cache            cache.Store
	Databases        databases.Module
	Storages         storages.Module
	Workspaces       workspaces.Module
	Notifiers        notifiers.Module
	Auditing         auditing.Recorder
	Transactor       *database.Transactor
	Clock            clock.Source
	MasterKey        *crypto.MasterKey
	Logger           *slog.Logger
	ClientToolsDir   string
	WalQueueDir      string
	WalStreamTimings walstreaming.Timings
	WriteIncidents   *storagewriteincidents.Service
}

func New(deps Deps) *Service {
	sourceClusters := catalog.NewSourceClusters(catalog.SourceClustersDeps{
		Repository: deps.SourceClusters, Databases: deps.Databases, Transactor: deps.Transactor, Clock: deps.Clock,
	})
	lifecycle := catalog.NewBackupLifecycle(catalog.BackupLifecycleDeps{
		Configs: deps.Configs, Backups: deps.Backups, SourceClusters: sourceClusters, Copies: deps.Copies,
		Databases: deps.Databases, Storages: deps.Storages, Transactor: deps.Transactor, Clock: deps.Clock,
	})
	clusterAdopter := clusteradoption.New(clusteradoption.Deps{
		SourceClusters:    sourceClusters,
		SourceClusterRepo: deps.SourceClusters,
		Streamers:         deps.WalStreamers,
		Configs:           deps.Configs,
		Databases:         deps.Databases,
		Notifiers:         deps.Notifiers,
		Transactor:        deps.Transactor,
		Clock:             deps.Clock,
		Logger:            deps.Logger,
	})
	chainsService := chains.New(
		chains.Deps{
			Configs:        deps.Configs,
			Repository:     deps.Repository,
			Backups:        deps.Backups,
			WalSegments:    deps.WalSegments,
			WalHistory:     deps.WalHistory,
			SourceClusters: deps.SourceClusters,
			Copies:         deps.Copies,
			Storages:       deps.Storages,
			Transactor:     deps.Transactor,
		},
	)
	backupsService := backuping.New(
		backuping.Deps{
			PrivateTempDir: deps.PrivateTempDir,
			Lifecycle:      lifecycle,
			SourceClusters: sourceClusters,
			ExecutionClock: deps.ExecutionClock,
			Backups:        deps.Backups,
			HistoryFiles:   deps.WalHistory,
			Copies:         deps.Copies,
			Repository:     deps.Repository,
			Configs:        deps.Configs,
			Chains:         chainsService,
			ClusterAdopter: clusterAdopter,
			Cancellations:  deps.Cancellations,
			Runs:           deps.Runs,
			Storages:       deps.Storages,
			Databases:      deps.Databases,
			Workspaces:     deps.Workspaces,
			Notifiers:      deps.Notifiers,
			Logger:         deps.Logger,
			Clock:          deps.Clock,
			Transactor:     deps.Transactor,
			MasterKey:      deps.MasterKey,
			ClientToolsDir: deps.ClientToolsDir,
			WriteIncidents: deps.WriteIncidents,
		},
	)
	streamManager := walstreaming.New(
		walstreaming.Deps{
			WalSegments:    deps.WalSegments,
			HistoryFiles:   deps.WalHistory,
			SourceClusters: sourceClusters,
			ClusterAdopter: clusterAdopter,
			Copies:         deps.Copies,
			Streamers:      deps.WalStreamers,
			Samples:        deps.WalStreamSamples,
			Configs:        deps.Configs,
			Cancellations:  deps.Cancellations,
			Runs:           deps.Runs,
			Storages:       deps.Storages,
			Databases:      deps.Databases,
			Notifiers:      deps.Notifiers,
			Logger:         deps.Logger,
			Clock:          deps.Clock,
			Transactor:     deps.Transactor,
			MasterKey:      deps.MasterKey,
			ClientToolsDir: deps.ClientToolsDir,
			WalQueueDir:    deps.WalQueueDir,
			Timings:        deps.WalStreamTimings,
			WriteIncidents: deps.WriteIncidents,
		},
	)
	restoreService := restorestream.New(
		restorestream.Deps{
			Cache:    deps.Cache,
			Streams:  deps.UserStreams,
			Storages: deps.Storages,
			Logger:   deps.Logger,
			Clock:    deps.Clock,
		},
	)
	cleaner := retention.New(
		retention.Deps{
			Chains:           chainsService,
			Configs:          deps.Configs,
			Backups:          deps.Backups,
			WalSegments:      deps.WalSegments,
			WalStreamSamples: deps.WalStreamSamples,
			Logger:           deps.Logger,
			Clock:            deps.Clock,
		},
	)
	return &Service{
		usage:                deps.Usage,
		databases:            deps.Databases,
		storages:             deps.Storages,
		workspaces:           deps.Workspaces,
		configs:              deps.Configs,
		chains:               chainsService,
		backupRepository:     deps.Backups,
		walSegmentRepository: deps.WalSegments,
		canceller:            backupsService.Canceller,
		restoreStreamWriter:  restoreService.Writer,
		restoreTokenService:  restoreService,
		masterKey:            deps.MasterKey,
		auditing:             deps.Auditing,
		transactor:           deps.Transactor,
		clock:                deps.Clock,
		runs:                 deps.Runs,
		streams:              streamManager,
		health: streamhealth.New(
			streamhealth.Deps{
				WalSegments:      deps.WalSegments,
				WalStreamSamples: deps.WalStreamSamples,
				WalStreamers:     deps.WalStreamers,
			},
		),
		lifecycle:     lifecycle,
		cancellations: deps.Cancellations,
		logger:        deps.Logger,
		backuping:     backupsService,
		cleaner:       cleaner,
	}
}

func (s *Service) Start(ctx context.Context) error {
	s.appCtx = ctx
	s.backuping.Backuper.Start(ctx)
	s.streams.Start(ctx)
	if err := s.backuping.Scheduler.FailBackupsLeftInProgress(ctx, s.logger); err != nil {
		return err
	}
	if err := s.streams.FailStaleStreamers(ctx); err != nil {
		return err
	}
	return backuping.DropOrphanBackupSlots(ctx, backuping.SlotCleanupSpec{Databases: s.databases, Logger: s.logger})
}

func (s *Service) GetJobs() []background.Job {
	return []background.Job{
		s.backuping.Scheduler.GetJob(),
		s.backuping.Scheduler.GetRequestJob(),
		s.cleaner.GetJob(),
		s.streams.GetJob(),
	}
}

// GetBackupsByIDs leaves out the IDs that match no backup.
func (s *Service) GetBackupsByIDs(ctx context.Context, backupIDs []uuid.UUID) ([]catalog.Backup, error) {
	return s.backupRepository.FindByIDs(ctx, backupIDs)
}

func (s *Service) GetRestoreSetEstimates(
	ctx context.Context,
	subjects []chains.RestoreSetSubject,
) ([]*chains.RestoreSetEstimate, error) {
	return s.chains.GetRestoreSetEstimates(ctx, subjects)
}

// GetWalSegmentTargetTime answers false for a segment that is unknown or not committed yet.
func (s *Service) GetWalSegmentTargetTime(
	ctx context.Context,
	segmentID uuid.UUID,
) (chains.WalSegmentTarget, bool, error) {
	target, err := s.chains.GetWalSegmentTargetTime(ctx, segmentID)
	if errors.Is(err, chains.ErrWalSegmentNotFound) {
		return chains.WalSegmentTarget{}, false, nil
	}

	return target, err == nil, err
}

// SubscribeToBackupCompleted adds a handler that runs in the transaction publishing each FULL and
// INCREMENTAL backup.
func (s *Service) SubscribeToBackupCompleted(handler catalog.BackupCompletedHandler) {
	s.lifecycle.SubscribeToBackupCompleted(handler)
}

func (s *Service) GetLatestCompletedFullBackups(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]catalog.Backup, error) {
	return s.backupRepository.GetLatestCompletedFullBackups(ctx, databaseIDs)
}
