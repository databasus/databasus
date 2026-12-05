package clusteradoption

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/google/uuid"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/notifiers"
)

type Deps struct {
	SourceClusters    *catalog.SourceClusters
	SourceClusterRepo *catalog.SourceClusterRepository
	Streamers         *catalog.WalStreamerRepository
	Configs           *config.Service
	Databases         databases.Module
	Notifiers         notifiers.Module
	Transactor        *database.Transactor
	Clock             clock.Source
	Logger            *slog.Logger
}

// Adopter makes a cluster of another supported major the database's source cluster when an identity
// check finds it behind the database's address, as after pg_upgrade or a dump and reload.
type Adopter struct {
	sourceClusters    *catalog.SourceClusters
	sourceClusterRepo *catalog.SourceClusterRepository
	streamers         *catalog.WalStreamerRepository
	configs           *config.Service
	databases         databases.Module
	notifiers         notifiers.Module
	transactor        *database.Transactor
	clock             clock.Source
	logger            *slog.Logger
}

func New(deps Deps) *Adopter {
	return &Adopter{
		sourceClusters:    deps.SourceClusters,
		sourceClusterRepo: deps.SourceClusterRepo,
		streamers:         deps.Streamers,
		configs:           deps.Configs,
		databases:         deps.Databases,
		notifiers:         deps.Notifiers,
		transactor:        deps.Transactor,
		clock:             deps.Clock,
		logger:            deps.Logger,
	}
}

// Adoption names the database whose identity check failed and the connection that reached the
// unexpected cluster, through the caller's tunnel when it has one.
type Adoption struct {
	DatabaseID uuid.UUID
	Source     databases.PostgresqlPhysicalConnectionSettings
	// ReachedSystemIdentifier is the identifier the failed check saw, empty when the check did not read
	// one. The inspection opens a connection of its own, so it may reach another cluster than the check
	// did, as when SQL and replication connections are routed apart.
	ReachedSystemIdentifier string
}

// AdoptIfMajorChanged inspects the cluster behind the address and adopts it when its system identifier
// and its major both differ from the current source cluster's and physical backups support its major.
func (a *Adopter) AdoptIfMajorChanged(ctx context.Context, adoption Adoption) (Result, error) {
	liveCluster, err := pgphysical.NewSource(adoption.Source.Engine).InspectClusterOfAnyMajor(ctx, a.logger)
	if err != nil {
		return Result{}, fmt.Errorf("inspect the cluster behind the address: %w", err)
	}

	if adoption.ReachedSystemIdentifier != "" && adoption.ReachedSystemIdentifier != liveCluster.SystemIdentifier {
		return Result{Outcome: OutcomeNotAdopted, LiveVersion: liveCluster.Version, IsAlreadyAdopted: false}, nil
	}

	currentSourceCluster, err := a.sourceClusters.GetCurrent(ctx, adoption.DatabaseID)
	if err != nil {
		return Result{}, err
	}

	result := decideAdoption(adoptionComparison{Current: currentSourceCluster, Live: liveCluster})
	if result.Outcome != OutcomeAdopted || result.IsAlreadyAdopted {
		return result, nil
	}

	err = a.transactor.Transaction(ctx, func(ctx context.Context) error {
		return a.adopt(ctx, adoption.DatabaseID, liveCluster)
	})
	if errors.Is(err, errAdoptionRaced) {
		return a.decideAfterRace(ctx, adoption.DatabaseID, liveCluster)
	}

	if err != nil {
		return Result{}, err
	}

	a.announce(ctx, announcement{
		DatabaseID: adoption.DatabaseID, PreviousSourceCluster: currentSourceCluster, LiveCluster: liveCluster,
	})

	return result, nil
}

// decideAfterRace answers adopted when the identity check that won the race adopted the same live
// cluster, so the caller does not record a mismatch the winner has just cleared.
func (a *Adopter) decideAfterRace(
	ctx context.Context,
	databaseID uuid.UUID,
	liveCluster pgphysical.ClusterIdentity,
) (Result, error) {
	currentSourceCluster, err := a.sourceClusters.GetCurrent(ctx, databaseID)
	if err != nil {
		return Result{}, err
	}

	result := decideAdoption(adoptionComparison{Current: currentSourceCluster, Live: liveCluster})
	if result.IsAlreadyAdopted {
		return result, nil
	}

	return Result{Outcome: OutcomeNotAdopted, LiveVersion: liveCluster.Version, IsAlreadyAdopted: false}, nil
}

func (a *Adopter) adopt(ctx context.Context, databaseID uuid.UUID, liveCluster pgphysical.ClusterIdentity) error {
	lockedSourceCluster, isFound, err := a.sourceClusterRepo.FindCurrentForUpdate(ctx, databaseID)
	if err != nil {
		return err
	}

	if !isFound {
		return errAdoptionRaced
	}

	lockedResult := decideAdoption(adoptionComparison{Current: lockedSourceCluster, Live: liveCluster})
	if lockedResult.Outcome != OutcomeAdopted || lockedResult.IsAlreadyAdopted {
		return errAdoptionRaced
	}

	savedSettings, err := a.databases.GetPostgresqlPhysicalConnectionSettings(ctx, databaseID)
	if err != nil {
		return err
	}

	now := a.clock.Now()
	if err := a.sourceClusterRepo.Close(ctx, lockedSourceCluster.ID, now); err != nil {
		return err
	}

	err = a.sourceClusterRepo.Insert(ctx, &catalog.SourceCluster{
		ID:                  uuid.New(),
		DatabaseID:          databaseID,
		SystemIdentifier:    &liveCluster.SystemIdentifier,
		PostgresqlVersion:   liveCluster.Version,
		WalSegmentSizeBytes: &liveCluster.WalSegmentSizeBytes,
		AdoptedAt:           now,
		ClosedAt:            nil,
	})
	if err != nil {
		return err
	}

	isSaved, err := a.databases.AdoptPhysicalClusterIdentity(ctx, databases.PhysicalClusterIdentityChange{
		DatabaseID:               databaseID,
		ExpectedSystemIdentifier: savedSettings.SystemIdentifier,
		SystemIdentifier:         liveCluster.SystemIdentifier,
		Version:                  liveCluster.Version,
		WalSegmentSizeBytes:      liveCluster.WalSegmentSizeBytes,
	})
	if err != nil {
		return err
	}

	if !isSaved {
		return errAdoptionRaced
	}

	if err := a.configs.RequestFullBackup(ctx, databaseID); err != nil {
		return err
	}

	return a.streamers.ClearIdentityMismatch(ctx, databaseID)
}

type announcement struct {
	DatabaseID            uuid.UUID
	PreviousSourceCluster *catalog.SourceCluster
	LiveCluster           pgphysical.ClusterIdentity
}

// announce tells the database's notifiers about the new cluster when the database notifies about
// chain failures. A failure to read what the notification needs is logged, because the adoption has
// already committed.
func (a *Adopter) announce(ctx context.Context, adopted announcement) {
	a.logger.InfoContext(ctx, "adopted a new physical source cluster",
		slog.Any("database_id", adopted.DatabaseID),
		slog.Any("previous_version", adopted.PreviousSourceCluster.PostgresqlVersion),
		slog.Any("version", adopted.LiveCluster.Version))

	backupConfig, err := a.configs.GetPhysicalBackupConfig(ctx, adopted.DatabaseID)
	if err != nil {
		a.logger.ErrorContext(ctx, "failed to read the backup config to announce an adoption", slog.Any("error", err))

		return
	}

	if !slices.Contains(backupConfig.NotificationTriggers, config.NotificationTriggerChainBroken) {
		return
	}

	listedDatabases, err := a.databases.GetDatabases(ctx, []uuid.UUID{adopted.DatabaseID})
	if err != nil || len(listedDatabases) == 0 {
		a.logger.ErrorContext(ctx, "failed to read the database to announce an adoption", slog.Any("error", err))

		return
	}

	adoptedDatabase := listedDatabases[0]
	a.notifiers.Notify(ctx, adoptedDatabase.NotifierIDs, notifiers.Notification{
		Category: notifiers.CategoryBackupFailed,
		Heading: fmt.Sprintf("Database %q moved to a new PostgreSQL %s cluster",
			adoptedDatabase.Name, adopted.LiveCluster.Version),
		Message: fmt.Sprintf(
			"database_id=%s moved from PostgreSQL %s to PostgreSQL %s; backups and WAL of the previous "+
				"cluster stay restorable, and a fresh full backup was requested to anchor the new chain",
			adoptedDatabase.ID, adopted.PreviousSourceCluster.PostgresqlVersion, adopted.LiveCluster.Version,
		),
	})
}
