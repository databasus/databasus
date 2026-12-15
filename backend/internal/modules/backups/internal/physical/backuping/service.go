package backuping

import (
	"log/slog"

	"github.com/google/uuid"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/chains"
	"databasus-backend/internal/modules/backups/internal/physical/clusteradoption"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/notifiers"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/workspaces"
)

type Deps struct {
	PrivateTempDir string
	Lifecycle      *catalog.BackupLifecycle
	SourceClusters *catalog.SourceClusters
	ExecutionClock clock.Source
	Backups        *catalog.BackupRepository
	HistoryFiles   *catalog.WalHistoryRepository
	Copies         *catalog.Copies
	Repository     *catalog.Repository
	Configs        *config.Service
	Chains         *chains.Service
	// ClusterAdopter takes over a cluster of another major that a backup's identity check found.
	ClusterAdopter *clusteradoption.Adopter
	Cancellations  *background.CancellationRegistry
	Runs           *background.Group
	Storages       storages.Module
	Databases      databases.Module
	Workspaces     workspaces.Module
	Notifiers      notifiers.Module
	Logger         *slog.Logger
	Clock          clock.Source
	Transactor     *database.Transactor
	MasterKey      *crypto.MasterKey
	ClientToolsDir string
	// WriteIncidents counts the timeline history uploads a backup makes into its storage.
	WriteIncidents *storagewriteincidents.Service
}

type Service struct {
	Backuper  *Backuper
	Scheduler *Scheduler
	Canceller *Canceller
}

func New(deps Deps) *Service {
	backuper := &Backuper{
		privateTempDir:  deps.PrivateTempDir,
		liveDatabaseIDs: make(map[uuid.UUID]struct{}),
		lifecycle:       deps.Lifecycle, sourceClusters: deps.SourceClusters,
		databases: deps.Databases, workspaceService: deps.Workspaces,
		backupRepo: deps.Backups, historyRepo: deps.HistoryFiles, copies: deps.Copies,
		configs: deps.Configs, storages: deps.Storages, notificationSender: deps.Notifiers,
		taskCancellationRegistry: deps.Cancellations, masterKey: deps.MasterKey, logger: deps.Logger,
		clock: deps.Clock, executionClock: deps.ExecutionClock, transactor: deps.Transactor,
		clientTools: pgshared.ClientTools{Root: deps.ClientToolsDir}, runs: deps.Runs,
		writeIncidents: deps.WriteIncidents, clusterAdopter: deps.ClusterAdopter,
	}
	scheduler := &Scheduler{
		lifecycle:  deps.Lifecycle,
		backupRepo: deps.Backups,
		repository: deps.Repository, configs: deps.Configs, chainViewService: deps.Chains,
		backuper: backuper,
		logger:   deps.Logger, clock: deps.Clock, transactor: deps.Transactor,
	}
	return &Service{
		Backuper:  backuper,
		Scheduler: scheduler,
		Canceller: &Canceller{
			lifecycle: deps.Lifecycle, transactor: deps.Transactor,
			backupRepo:               deps.Backups,
			taskCancellationRegistry: deps.Cancellations,
		},
	}
}
