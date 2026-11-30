// Package copying copies every committed physical backup artifact from a storage that holds it into
// the other storages of its config's list: FULL and INCR backups with their manifests, WAL segments
// and timeline history files.
package copying

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
	"databasus-backend/internal/modules/storages"
)

const (
	CopyDeliveryJobName  = "backups_physical_copy_delivery"
	copyDeliveryInterval = 30 * time.Second
)

type Deps struct {
	Repositories Repositories
	Copies       *catalog.Copies
	Configs      *config.Service
	Storages     storages.Module
	Transactor   *database.Transactor
	Runs         *background.Group
	// WriteIncidents counts the copies a target storage refuses and accepts.
	WriteIncidents *storagewriteincidents.Service
	Clock          clock.Source
	Logger         *slog.Logger
}

type Service struct {
	repository     *copyRepository
	copies         *catalog.Copies
	configs        *config.Service
	storages       storages.Module
	transactor     *database.Transactor
	runs           *background.Group
	writeIncidents *storagewriteincidents.Service
	clock          clock.Source
	logger         *slog.Logger
	loads          *targetLoads
	// appCtx is the application's context that Start keeps; every attempt derives its own from it.
	appCtx atomic.Pointer[context.Context]
}

func New(deps Deps) *Service {
	return &Service{
		repository:     deps.Repositories.copies,
		copies:         deps.Copies,
		configs:        deps.Configs,
		storages:       deps.Storages,
		transactor:     deps.Transactor,
		runs:           deps.Runs,
		writeIncidents: deps.WriteIncidents,
		clock:          deps.Clock,
		logger:         deps.Logger,
		loads:          newTargetLoads(),
		appCtx:         atomic.Pointer[context.Context]{},
	}
}

// Start returns every copy the previous run left copying to pending, so it is copied again into a new
// file.
func (s *Service) Start(appCtx context.Context) error {
	s.appCtx.Store(&appCtx)

	return s.transactor.Transaction(appCtx, s.repository.resetCopying)
}

func (s *Service) GetJob() background.Job {
	return background.Job{
		Name:       CopyDeliveryJobName,
		Interval:   copyDeliveryInterval,
		Run:        s.deliverDueCopies,
		WakeSignal: s.copies.DeliveryWake.GetSignal(),
	}
}

// deliverDueCopies claims the kinds one after another, so the slots a history file takes are counted
// before the WAL of the same storage is claimed.
func (s *Service) deliverDueCopies(ctx context.Context, now time.Time) error {
	for _, kind := range getClaimOrder() {
		free := s.loads.getFreeSlots(kind.Slot)
		if free.Process <= 0 {
			continue
		}

		claimedCopies, err := s.repository.claimDue(ctx, kind, now.UTC(), free)
		if err != nil {
			return err
		}

		for _, claimed := range claimedCopies {
			s.launchAttempt(ctx, claimed)
		}
	}

	return nil
}

func (s *Service) launchAttempt(ctx context.Context, claimed claimedCopy) {
	attemptCtx, cancel := context.WithCancel(s.getAppContext(ctx))
	attemptCtx = logging.With(attemptCtx,
		"copy_id", claimed.ID, "artifact_id", claimed.ArtifactID, "database_id", claimed.DatabaseID,
		"storage_id", claimed.StorageID)

	s.loads.start(claimed.StorageID, claimed.Kind.Slot)
	s.copies.Attempts.Register(claimed.ID, cancel)

	s.runs.Go(attemptCtx, "physical backup copy", func(attemptCtx context.Context) error {
		defer s.copies.DeliveryWake.Wake()
		defer s.loads.finish(claimed.StorageID, claimed.Kind.Slot)
		defer cancel()

		s.runAttempt(attemptCtx, claimed)

		return nil
	})
}

func (s *Service) getAppContext(ctx context.Context) context.Context {
	appCtx := s.appCtx.Load()
	if appCtx == nil {
		return context.WithoutCancel(ctx)
	}

	return *appCtx
}
