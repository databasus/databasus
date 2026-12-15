package configs

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/audit"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/schedule"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces"
)

// maxListedStorages bounds the manual selection and the exclusions, so a request stays small.
const maxListedStorages = 50

type Deps struct {
	Repositories Repositories
	Transactor   *database.Transactor
	Clock        clock.Source
	AuditLog     *audit.Log
	Users        users.Module
	Storages     storages.Module
	Workspaces   workspaces.Module
	Databases    databases.Module
	// OnSettingsCommitted runs after a settings update committed, so the work it wakes sees the change.
	OnSettingsCommitted func(change SettingsChange)
	// OnLastDestinationRemoved runs in the transaction of the settings update that left no
	// destination, so the stopped protection is recorded exactly when the change commits.
	OnLastDestinationRemoved func(ctx context.Context) error
}

type Service struct {
	configs          *configRepository
	destinations     *destinationRepository
	selectedStorages *storageListRepository
	excludedStorages *storageListRepository
	transactor       *database.Transactor
	clock            clock.Source
	auditLog         *audit.Log
	users            users.Module
	storages         storages.Module
	workspaces       workspaces.Module
	databases        databases.Module
	onCommitted      func(change SettingsChange)
	onStopped        func(ctx context.Context) error
}

func NewService(deps Deps) *Service {
	return &Service{
		configs:          deps.Repositories.configs,
		destinations:     deps.Repositories.destinations,
		selectedStorages: deps.Repositories.selectedStorages,
		excludedStorages: deps.Repositories.excludedStorages,
		transactor:       deps.Transactor,
		clock:            deps.Clock,
		auditLog:         deps.AuditLog,
		users:            deps.Users,
		storages:         deps.Storages,
		workspaces:       deps.Workspaces,
		databases:        deps.Databases,
		onCommitted:      deps.OnSettingsCommitted,
		onStopped:        deps.OnLastDestinationRemoved,
	}
}

// SettingsChange tells what a committed settings update did to the destinations, so the caller can
// request a run or report stopped protection.
type SettingsChange struct {
	Settings          Settings
	AddedStorageIDs   []uuid.UUID
	RemovedStorageIDs []uuid.UUID
	IsLastRemoval     bool
}

func (s *Service) IsInstanceBackupEnabled(ctx context.Context) (bool, error) {
	return s.configs.isEnabled(ctx)
}

func (s *Service) GetSettings(ctx context.Context, actor users.Actor) (Settings, error) {
	if _, err := s.users.RequireRootAdmin(ctx, actor); err != nil {
		return Settings{}, err
	}

	return s.readSettings(ctx)
}

func (s *Service) GetConfig(ctx context.Context) (Config, error) {
	return s.configs.get(ctx)
}

// GetDestinations returns the delivery state of the destinations Databasus last reconciled. A
// storage that became a destination since then has no state yet.
func (s *Service) GetDestinations(ctx context.Context) ([]Destination, error) {
	return s.destinations.list(ctx)
}

// UpdateSettings replaces the schedule, the retention, the mode and both storage lists in one
// transaction. It locks the storages before the settings row, the order every change of the
// destinations follows, so it never deadlocks with a storage deletion.
func (s *Service) UpdateSettings(ctx context.Context, actor users.Actor, settings Settings) (Settings, error) {
	rootAdmin, err := s.users.RequireRootAdmin(ctx, actor)
	if err != nil {
		return Settings{}, err
	}

	if err := validateSettings(settings); err != nil {
		return Settings{}, err
	}

	var change SettingsChange

	err = s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		change, err = s.replaceSettings(txCtx, settings)
		if err != nil {
			return err
		}

		if change.IsLastRemoval {
			if err := s.onStopped(txCtx); err != nil {
				return err
			}
		}

		return s.auditLog.Record(txCtx, audit.Event{
			Author:      rootAdmin.GetAuditAuthor(),
			WorkspaceID: nil,
			Message:     describeChange(change),
		})
	})
	if err != nil {
		return Settings{}, err
	}

	s.onCommitted(change)

	return change.Settings, nil
}

// MarkProtected records the first successful copy after a selection or a stop.
func (s *Service) MarkProtected(ctx context.Context) error {
	return s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		config, err := s.configs.getForUpdate(txCtx)
		if err != nil {
			return err
		}

		switch config.ProtectionState {
		case ProtectionStateInitializing, ProtectionStateResuming:
			return s.configs.updateProtectionState(txCtx, ProtectionStateProtected)
		case ProtectionStateNotConfigured, ProtectionStateProtected, ProtectionStateStopped:
			return nil
		}

		return nil
	})
}

// RequestRun asks for a Databasus backup at the next production pass.
func (s *Service) RequestRun(ctx context.Context) error {
	return s.configs.updateIsRunRequested(ctx, true)
}

// RecordOutstanding records, for every destination, the earliest scheduled occurrence due by now that
// no successful copy covers. An occurrence already recorded is kept, so later occurrences, polls and
// retries never move a destination's overdue deadline.
func (s *Service) RecordOutstanding(ctx context.Context, now time.Time) error {
	config, err := s.configs.get(ctx)
	if err != nil {
		return err
	}

	return s.recordOutstanding(ctx, config.GetSchedule(), now)
}

func (s *Service) LockCurrentDestination(
	ctx context.Context,
	storageID uuid.UUID,
	generation int64,
) (Config, bool, error) {
	settings, err := s.configs.getForUpdate(ctx)
	if err != nil {
		return Config{}, false, err
	}

	_, isCurrent, err := s.destinations.getCurrentForUpdate(ctx, storageID, generation)
	return settings, isCurrent, err
}

// RecordDelivery runs in the caller's transaction, which publishes the copy or schedules its retry,
// before that transaction changes the copy. It reports false and records nothing when the storage
// stopped being a destination, or became one again, since the copy was planned, so a late upload
// never marks a destination protected. It locks the settings row before the destination, the order
// a storage deletion follows.
func (s *Service) RecordDelivery(ctx context.Context, outcome DeliveryOutcome) (bool, error) {
	_, isCurrent, err := s.LockCurrentDestination(ctx, outcome.StorageID, outcome.DestinationGeneration)
	if err != nil || !isCurrent {
		return false, err
	}

	if outcome.LastError != nil {
		return true, s.destinations.recordFailure(ctx, outcome.StorageID, *outcome.LastError)
	}

	if err := s.destinations.recordSuccess(ctx, outcome); err != nil {
		return false, err
	}

	return true, s.MarkProtected(ctx)
}

// RecordDumpFailure records a failed dump as the latest attempt of every current destination. It
// locks the settings row before the destinations, the order a storage deletion follows.
func (s *Service) RecordDumpFailure(ctx context.Context, failureReason string) error {
	return s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		if _, err := s.configs.getForUpdate(txCtx); err != nil {
			return err
		}

		return s.destinations.recordFailureOfAll(txCtx, failureReason)
	})
}

// TakeRunRequest clears a pending run request and reports whether there was one.
func (s *Service) TakeRunRequest(ctx context.Context) (bool, error) {
	isRequested := false

	err := s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		config, err := s.configs.getForUpdate(txCtx)
		if err != nil {
			return err
		}

		isRequested = config.IsRunRequested
		if !isRequested {
			return nil
		}

		return s.configs.updateIsRunRequested(txCtx, false)
	})

	return isRequested, err
}

// AcknowledgeMasterKey records that root admin saved the key whose digest is masterKeySha256.
func (s *Service) AcknowledgeMasterKey(ctx context.Context, actor users.Actor, masterKeySha256 string) error {
	rootAdmin, err := s.users.RequireRootAdmin(ctx, actor)
	if err != nil {
		return err
	}

	now := s.clock.Now()

	return s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		if err := s.configs.updateMasterKeyAcknowledgment(txCtx, &masterKeySha256, &now); err != nil {
			return err
		}

		return s.auditLog.Record(txCtx, audit.Event{
			Author:      rootAdmin.GetAuditAuthor(),
			WorkspaceID: nil,
			Message:     "Root admin confirmed that the master key is saved outside the server",
		})
	})
}

func (s *Service) recordOutstanding(ctx context.Context, currentSchedule schedule.Schedule, now time.Time) error {
	destinations, err := s.destinations.list(ctx)
	if err != nil {
		return err
	}

	for _, destination := range destinations {
		if destination.OutstandingDueAt != nil {
			continue
		}

		dueAt := destination.GetOutstandingDueAt(currentSchedule, now)
		if dueAt == nil {
			continue
		}

		if err := s.destinations.markOutstanding(ctx, destination.StorageID, *dueAt); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) readSettings(ctx context.Context) (Settings, error) {
	config, err := s.configs.get(ctx)
	if err != nil {
		return Settings{}, err
	}

	selectedStorageIDs, err := s.selectedStorages.list(ctx)
	if err != nil {
		return Settings{}, err
	}

	excludedStorageIDs, err := s.excludedStorages.list(ctx)
	if err != nil {
		return Settings{}, err
	}

	return Settings{
		Schedule:                 config.GetSchedule(),
		RetentionDays:            config.RetentionDays,
		ShouldBackUpEveryStorage: config.ShouldBackUpEveryStorage,
		SelectedStorageIDs:       selectedStorageIDs,
		ExcludedStorageIDs:       excludedStorageIDs,
	}, nil
}

// replaceSettings locks every storage the settings name or make a destination before the settings
// row. A listed storage deleted before its lock is refused; a storage of every-storage mode deleted
// meanwhile simply is no destination.
func (s *Service) replaceSettings(ctx context.Context, settings Settings) (SettingsChange, error) {
	allStorages, err := s.storages.GetAllStorages(ctx)
	if err != nil {
		return SettingsChange{}, err
	}

	destinationIDs := getDestinationIDs(destinationRule{
		ShouldBackUpEveryStorage: settings.ShouldBackUpEveryStorage,
		AllStorageIDs:            getStorageIDs(allStorages),
		SelectedStorageIDs:       settings.SelectedStorageIDs,
		ExcludedStorageIDs:       settings.ExcludedStorageIDs,
	})

	lockedStorages, err := s.storages.GetStoragesBlockingChanges(
		ctx, uniqueIDs(slices.Concat(destinationIDs, settings.SelectedStorageIDs, settings.ExcludedStorageIDs)),
	)
	if err != nil {
		return SettingsChange{}, err
	}

	lockedIDs := getStorageIDs(lockedStorages)

	if !isSubset(settings.SelectedStorageIDs, lockedIDs) {
		return SettingsChange{}, newInvalidStorageIDsProblem(
			selectedStorageIDsField,
			"a selected storage does not exist",
		)
	}

	if !isSubset(settings.ExcludedStorageIDs, lockedIDs) {
		return SettingsChange{}, newInvalidStorageIDsProblem(
			excludedStorageIDsField,
			"an excluded storage does not exist",
		)
	}

	config, err := s.configs.getForUpdate(ctx)
	if err != nil {
		return SettingsChange{}, err
	}

	now := s.clock.Now()

	// The occurrences already due under the old schedule stay owed, so a schedule edit never
	// erases or moves an overdue deadline.
	if err := s.recordOutstanding(ctx, config.GetSchedule(), now); err != nil {
		return SettingsChange{}, err
	}

	if err := s.selectedStorages.replace(ctx, settings.SelectedStorageIDs, now); err != nil {
		return SettingsChange{}, err
	}

	if err := s.excludedStorages.replace(ctx, settings.ExcludedStorageIDs, now); err != nil {
		return SettingsChange{}, err
	}

	reconciliation, err := s.reconcileDestinations(ctx, config, intersectIDs(destinationIDs, lockedIDs), now)
	if err != nil {
		return SettingsChange{}, err
	}

	// A destination root admin adds owes a copy at once, and the run requested below makes it.
	for _, storageID := range reconciliation.AddedStorageIDs {
		if err := s.destinations.markOutstanding(ctx, storageID, now); err != nil {
			return SettingsChange{}, err
		}
	}

	config.ScheduleType = settings.Schedule.Type
	config.ScheduleTimeOfDay = settings.Schedule.TimeOfDay
	config.ScheduleWeekday = settings.Schedule.Weekday
	config.ScheduleDayOfMonth = settings.Schedule.DayOfMonth
	config.ScheduleCronExpression = settings.Schedule.CronExpression
	config.RetentionDays = settings.RetentionDays

	if err := s.configs.updateScheduleAndRetention(ctx, config); err != nil {
		return SettingsChange{}, err
	}

	if err := s.configs.updateShouldBackUpEveryStorage(ctx, settings.ShouldBackUpEveryStorage); err != nil {
		return SettingsChange{}, err
	}

	if err := s.applyProtectionTransition(ctx, config, reconciliation); err != nil {
		return SettingsChange{}, err
	}

	if len(reconciliation.AddedStorageIDs) > 0 {
		if err := s.configs.updateIsRunRequested(ctx, true); err != nil {
			return SettingsChange{}, err
		}
	}

	change := SettingsChange{
		Settings:          Settings{},
		AddedStorageIDs:   reconciliation.AddedStorageIDs,
		RemovedStorageIDs: reconciliation.RemovedStorageIDs,
		IsLastRemoval:     reconciliation.isLastRemoval(),
	}

	change.Settings, err = s.readSettings(ctx)
	if err != nil {
		return SettingsChange{}, err
	}

	return change, nil
}

// applyProtectionTransition starts protection when the first destination appears and stops it when
// the last one goes. Protection that already runs keeps its state.
func (s *Service) applyProtectionTransition(
	ctx context.Context,
	config Config,
	reconciliation destinationReconciliation,
) error {
	nextState := config.ProtectionState

	switch {
	case reconciliation.isLastRemoval():
		nextState = ProtectionStateStopped
	case reconciliation.isFirstAppearance() && config.ProtectionState == ProtectionStateStopped:
		nextState = ProtectionStateResuming
	case reconciliation.isFirstAppearance() && config.ProtectionState == ProtectionStateNotConfigured:
		nextState = ProtectionStateInitializing
	}

	if nextState == config.ProtectionState {
		return nil
	}

	return s.configs.updateProtectionState(ctx, nextState)
}

func validateSettings(settings Settings) error {
	if err := settings.Schedule.Validate(); err != nil {
		return newInvalidScheduleProblem(err.Error())
	}

	if settings.RetentionDays < 1 || settings.RetentionDays > 3650 {
		return newInvalidRetentionProblem()
	}

	if err := validateStorageList(selectedStorageIDsField, settings.SelectedStorageIDs); err != nil {
		return err
	}

	return validateStorageList(excludedStorageIDsField, settings.ExcludedStorageIDs)
}

func validateStorageList(field string, storageIDs []uuid.UUID) error {
	if len(storageIDs) > maxListedStorages {
		return newInvalidStorageIDsProblem(field, fmt.Sprintf("at most %d storages can be listed", maxListedStorages))
	}

	if len(uniqueIDs(storageIDs)) != len(storageIDs) {
		return newInvalidStorageIDsProblem(field, "a storage is listed more than once")
	}

	return nil
}

func describeChange(change SettingsChange) string {
	mode := "manual selection"
	if change.Settings.ShouldBackUpEveryStorage {
		mode = fmt.Sprintf("every storage, %d excluded", len(change.Settings.ExcludedStorageIDs))
	}

	switch {
	case change.IsLastRemoval:
		return "Databasus backups stopped: no destination is left (" + mode + ")"
	case len(change.AddedStorageIDs) > 0 || len(change.RemovedStorageIDs) > 0:
		return fmt.Sprintf("Databasus backup destinations changed (%s): %d added, %d removed",
			mode, len(change.AddedStorageIDs), len(change.RemovedStorageIDs))
	default:
		return "Databasus backup settings updated (" + mode + ")"
	}
}

func compareIDs(left, right uuid.UUID) int {
	return strings.Compare(left.String(), right.String())
}
