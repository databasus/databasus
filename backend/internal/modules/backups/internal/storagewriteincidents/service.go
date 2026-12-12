// Package storagewriteincidents tells the members of a workspace when a storage of a database's
// list stops accepting the database's writes, and when it accepts them again. The rule is the same
// for logical and physical backups; docs/architecture.md, "Backup copies", explains it.
package storagewriteincidents

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/notifiers"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/workspaces"
)

const (
	JobName     = "backups_storage_write_incidents"
	jobInterval = time.Minute
)

// Timings decide when an incident notifies: once Threshold has passed since its first failure, and
// again every RepeatInterval while the failure lasts.
type Timings struct {
	Threshold      time.Duration
	RepeatInterval time.Duration
}

func ProductionTimings() Timings {
	return Timings{Threshold: 15 * time.Minute, RepeatInterval: 24 * time.Hour}
}

type Deps struct {
	Transactor   *database.Transactor
	Configs      *config.Service
	Repositories Repositories
	Databases    databases.Module
	Workspaces   workspaces.Module
	Storages     storages.Module
	Notifiers    notifiers.Module
	Clock        clock.Source
	Logger       *slog.Logger
	Timings      Timings
}

type Service struct {
	transactor *database.Transactor
	configs    *config.Service
	incidents  *incidentRepository
	databases  databases.Module
	workspaces workspaces.Module
	storages   storages.Module
	notifiers  notifiers.Module
	clock      clock.Source
	logger     *slog.Logger
	timings    Timings
}

func New(deps Deps) *Service {
	return &Service{
		transactor: deps.Transactor,
		configs:    deps.Configs,
		incidents:  deps.Repositories.incidents,
		databases:  deps.Databases,
		workspaces: deps.Workspaces,
		storages:   deps.Storages,
		notifiers:  deps.Notifiers,
		clock:      deps.Clock,
		logger:     deps.Logger,
		timings:    deps.Timings,
	}
}

func (s *Service) GetJob() background.Job {
	return background.Job{Name: JobName, Interval: jobInterval, Run: s.notifyDueIncidents, WakeSignal: nil}
}

type WriteFailure struct {
	Selection     storages.LocalFileRegistering
	Kind          WriteKind
	Cause         error
	RecordAttempt func(context.Context) (bool, error)
}

// Source failures and incident transaction rollbacks still need a retry. A stale
// selection returns to waiting without counting a failed attempt.
func (s *Service) RecordCopyFailure(ctx context.Context, failure WriteFailure, isTargetFailure bool) (bool, error) {
	var isConfirmed bool
	if isTargetFailure {
		var err error
		isConfirmed, err = s.RecordWriteFailure(ctx, failure)
		if err == nil || errors.Is(err, config.ErrStaleStoragePublication) {
			return isConfirmed, err
		}
	}

	isCurrent, err := failure.RecordAttempt(ctx)
	return isConfirmed && isCurrent, err
}

// A superseded attempt cannot start an incident even if creation failed before registration.
func (s *Service) RecordWriteFailure(ctx context.Context, failure WriteFailure) (bool, error) {
	if _, ok := errors.AsType[*storages.SelectionCheckError](failure.Cause); ok {
		return false, failure.Cause
	}

	ctx = database.WithoutTransaction(context.WithoutCancel(ctx))
	var isConfirmed bool
	err := s.transactor.Transaction(ctx, func(tx context.Context) error {
		registered, ok := errors.AsType[*storages.RegisteredWriteError](failure.Cause)
		if !ok || registered.RequiresSelectionCheck {
			if err := s.configs.CheckWriteSelection(tx, failure.Selection); err != nil {
				return err
			}
		}

		if failure.RecordAttempt != nil {
			isCurrent, err := failure.RecordAttempt(tx)
			if err != nil || !isCurrent {
				return err
			}
		}

		isConfirmed = true
		return s.incidents.recordFailure(tx, failure.Selection.ConfigStorageID, failure.Kind, s.clock.Now().UTC())
	})
	if err == nil {
		return isConfirmed, nil
	}
	if !errors.Is(err, config.ErrStaleStoragePublication) && !database.IsForeignKeyViolation(err) {
		s.logger.ErrorContext(ctx, "failed to record the storage write failure", slog.Any("error", err))
	}
	return isConfirmed, errors.Join(failure.Cause, err)
}

// RecordWriteSuccess closes the selection's incident after a write it accepted has committed. The
// recovery is announced only for an incident that was announced. A failed deletion is logged, and
// the next successful write deletes the row again.
func (s *Service) RecordWriteSuccess(ctx context.Context, configStorageID uuid.UUID) {
	ctx = database.WithoutTransaction(context.WithoutCancel(ctx))

	closedIncident, isClosed, err := s.incidents.deleteForSelection(ctx, configStorageID)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to close the storage write incident",
			slog.String("config_storage_id", configStorageID.String()), slog.Any("error", err))

		return
	}

	if !isClosed || !closedIncident.IsNotified || !closedIncident.IsNotifying {
		return
	}

	s.logger.InfoContext(ctx, "storage write incident closed",
		slog.String("database_id", closedIncident.DatabaseID.String()),
		slog.String("storage_id", closedIncident.StorageID.String()))

	s.notify(ctx, []Incident{closedIncident}, buildRecoveryNotification)
}

// notifyDueIncidents marks the due incidents as notified before it sends anything, so a restart
// never repeats a notification. A crash between the mark and the send loses that one notification.
// Sending runs in the background.
func (s *Service) notifyDueIncidents(ctx context.Context, now time.Time) error {
	now = now.UTC()

	dueIncidents, err := s.incidents.markDueNotified(ctx, dueNotifications{
		now:            now,
		openedBefore:   now.Add(-s.timings.Threshold),
		notifiedBefore: now.Add(-s.timings.RepeatInterval),
	})
	if err != nil {
		return err
	}

	for _, dueIncident := range dueIncidents {
		s.logger.WarnContext(ctx, "storage does not accept the writes of a database",
			slog.String("database_id", dueIncident.DatabaseID.String()),
			slog.String("storage_id", dueIncident.StorageID.String()),
			slog.Time("first_failed_at", dueIncident.FirstFailedAt))
	}

	s.notify(ctx, dueIncidents, buildIncidentNotification)

	return nil
}

// notify sends each incident's notification to its own database's notifiers. The caller has checked
// the BACKUP_FAILED trigger of each config.
func (s *Service) notify(
	ctx context.Context,
	incidents []Incident,
	build func(Incident, incidentNames) notifiers.Notification,
) {
	if len(incidents) == 0 {
		return
	}

	namedIncidents, err := s.nameIncidents(ctx, incidents)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to read the names for the storage write notifications",
			slog.Any("error", err))

		return
	}

	for _, namedIncident := range namedIncidents {
		s.notifiers.Notify(ctx, namedIncident.notifierIDs, build(namedIncident.incident, namedIncident.names))
	}
}

type namedIncident struct {
	incident    Incident
	names       incidentNames
	notifierIDs []uuid.UUID
}

// nameIncidents reads the names in batches. An incident whose database is already gone is left
// out: its deletion closes the incident without a notification.
func (s *Service) nameIncidents(ctx context.Context, incidents []Incident) ([]namedIncident, error) {
	databaseIDs := make([]uuid.UUID, 0, len(incidents))
	storageIDs := make([]uuid.UUID, 0, len(incidents))
	for _, incident := range incidents {
		databaseIDs = append(databaseIDs, incident.DatabaseID)
		storageIDs = append(storageIDs, incident.StorageID)
	}

	foundDatabases, err := s.databases.GetDatabases(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	databasesByID := make(map[uuid.UUID]databases.Database, len(foundDatabases))
	workspaceIDs := make([]uuid.UUID, 0, len(foundDatabases))
	for _, foundDatabase := range foundDatabases {
		databasesByID[foundDatabase.ID] = foundDatabase
		workspaceIDs = append(workspaceIDs, foundDatabase.WorkspaceID)
	}

	foundWorkspaces, err := s.workspaces.GetWorkspaces(ctx, workspaceIDs)
	if err != nil {
		return nil, err
	}

	workspaceNames := make(map[uuid.UUID]string, len(foundWorkspaces))
	for _, foundWorkspace := range foundWorkspaces {
		workspaceNames[foundWorkspace.ID] = foundWorkspace.Name
	}

	foundStorages, err := s.storages.GetStorages(ctx, storageIDs)
	if err != nil {
		return nil, err
	}

	storageNames := make(map[uuid.UUID]string, len(foundStorages))
	for _, foundStorage := range foundStorages {
		storageNames[foundStorage.ID] = foundStorage.Name
	}

	namedIncidents := make([]namedIncident, 0, len(incidents))
	for _, incident := range incidents {
		incidentDatabase, isFound := databasesByID[incident.DatabaseID]
		if !isFound {
			continue
		}

		namedIncidents = append(namedIncidents, namedIncident{
			incident: incident,
			names: incidentNames{
				DatabaseName:  incidentDatabase.Name,
				WorkspaceName: workspaceNames[incidentDatabase.WorkspaceID],
				StorageName:   storageNames[incident.StorageID],
			},
			notifierIDs: incidentDatabase.NotifierIDs,
		})
	}

	return namedIncidents, nil
}
