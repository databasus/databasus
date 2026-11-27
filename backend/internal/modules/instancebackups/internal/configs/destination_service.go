package configs

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
)

// destinationRule decides which storages are destinations: every storage except the excluded ones,
// or the manual selection.
type destinationRule struct {
	ShouldBackUpEveryStorage bool
	AllStorageIDs            []uuid.UUID
	SelectedStorageIDs       []uuid.UUID
	ExcludedStorageIDs       []uuid.UUID
}

func getDestinationIDs(rule destinationRule) []uuid.UUID {
	if !rule.ShouldBackUpEveryStorage {
		return uniqueIDs(rule.SelectedStorageIDs)
	}

	return uniqueIDs(slices.DeleteFunc(slices.Clone(rule.AllStorageIDs), func(storageID uuid.UUID) bool {
		return slices.Contains(rule.ExcludedStorageIDs, storageID)
	}))
}

// destinationReconciliation tells how the delivery states changed to match the destinations.
type destinationReconciliation struct {
	PreviousCount     int
	CurrentCount      int
	AddedStorageIDs   []uuid.UUID
	RemovedStorageIDs []uuid.UUID
}

func (r destinationReconciliation) isFirstAppearance() bool {
	return r.PreviousCount == 0 && r.CurrentCount > 0
}

func (r destinationReconciliation) isLastRemoval() bool {
	return r.PreviousCount > 0 && r.CurrentCount == 0
}

// GetDestinationIDs computes the storages that are destinations now. A storage created after the
// last reconciliation is one already, before it has a delivery state.
func (s *Service) GetDestinationIDs(ctx context.Context) ([]uuid.UUID, error) {
	config, err := s.configs.get(ctx)
	if err != nil {
		return nil, err
	}

	return s.computeDestinationIDs(ctx, config)
}

// ReconcileDestinationsAndProtection gives every storage that became a destination a delivery state
// and drops the state of storages that stopped being one. When the first destination appears, such
// as a storage a member created in every-storage mode, it starts protection and requests a backup.
// It locks the storages it adds before the settings row, so it never deadlocks with a deletion; a
// storage created meanwhile waits for the next call.
func (s *Service) ReconcileDestinationsAndProtection(ctx context.Context) error {
	isCurrent, err := s.isReconciled(ctx)
	if err != nil || isCurrent {
		return err
	}

	return s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		unlockedConfig, err := s.configs.get(txCtx)
		if err != nil {
			return err
		}

		destinationIDs, err := s.computeDestinationIDs(txCtx, unlockedConfig)
		if err != nil {
			return err
		}

		lockedStorages, err := s.storages.GetStoragesBlockingChanges(txCtx, destinationIDs)
		if err != nil {
			return err
		}

		config, err := s.configs.getForUpdate(txCtx)
		if err != nil {
			return err
		}

		currentIDs, err := s.computeDestinationIDs(txCtx, config)
		if err != nil {
			return err
		}

		now := s.clock.Now()

		reconciliation, err := s.reconcileDestinations(
			txCtx,
			config,
			intersectIDs(currentIDs, getStorageIDs(lockedStorages)),
			now,
		)
		if err != nil || !reconciliation.isFirstAppearance() {
			return err
		}

		for _, storageID := range reconciliation.AddedStorageIDs {
			if err := s.destinations.markOutstanding(txCtx, storageID, now); err != nil {
				return err
			}
		}

		if err := s.applyProtectionTransition(txCtx, config, reconciliation); err != nil {
			return err
		}

		return s.configs.updateIsRunRequested(txCtx, true)
	})
}

// OnStorageDeleting refuses a deletion that would remove the last destination and otherwise drops
// the deleted storages from the manual selection, the exclusions and the delivery states. The
// deletion already holds the storages' rows; this locks the settings row next and locks no other
// storage, so two deletions of the last two destinations serialize instead of both passing.
func (s *Service) OnStorageDeleting(ctx context.Context, storageIDs []uuid.UUID) error {
	config, err := s.configs.getForUpdate(ctx)
	if err != nil {
		return err
	}

	destinationIDs, err := s.computeDestinationIDs(ctx, config)
	if err != nil {
		return err
	}

	remainingIDs := slices.DeleteFunc(slices.Clone(destinationIDs), func(storageID uuid.UUID) bool {
		return slices.Contains(storageIDs, storageID)
	})

	if len(destinationIDs) > 0 && len(remainingIDs) == 0 {
		return ErrDatabasusBackupInUse
	}

	if err := s.selectedStorages.deleteByStorageIDs(ctx, storageIDs); err != nil {
		return err
	}

	if err := s.excludedStorages.deleteByStorageIDs(ctx, storageIDs); err != nil {
		return err
	}

	return s.destinations.deleteByStorageIDs(ctx, storageIDs)
}

func (s *Service) computeDestinationIDs(ctx context.Context, config Config) ([]uuid.UUID, error) {
	rule := destinationRule{
		ShouldBackUpEveryStorage: config.ShouldBackUpEveryStorage,
		AllStorageIDs:            nil,
		SelectedStorageIDs:       nil,
		ExcludedStorageIDs:       nil,
	}

	var err error

	if !config.ShouldBackUpEveryStorage {
		rule.SelectedStorageIDs, err = s.selectedStorages.list(ctx)

		return getDestinationIDs(rule), err
	}

	allStorages, err := s.storages.GetAllStorages(ctx)
	if err != nil {
		return nil, err
	}

	rule.AllStorageIDs = getStorageIDs(allStorages)

	rule.ExcludedStorageIDs, err = s.excludedStorages.list(ctx)
	if err != nil {
		return nil, err
	}

	return getDestinationIDs(rule), nil
}

// isReconciled tells, without locks, whether every destination has a delivery state and nothing
// else has one, so a pass with nothing to change takes no lock.
func (s *Service) isReconciled(ctx context.Context) (bool, error) {
	destinationIDs, err := s.GetDestinationIDs(ctx)
	if err != nil {
		return false, err
	}

	destinations, err := s.destinations.list(ctx)
	if err != nil {
		return false, err
	}

	return slices.Equal(destinationIDs, getDestinationStorageIDs(destinations)), nil
}

// reconcileDestinations makes the delivery states match destinationIDs. A new state owes no copy yet,
// so its first deadline follows the schedule unless the caller marks it outstanding.
func (s *Service) reconcileDestinations(
	ctx context.Context,
	config Config,
	destinationIDs []uuid.UUID,
	now time.Time,
) (destinationReconciliation, error) {
	destinations, err := s.destinations.list(ctx)
	if err != nil {
		return destinationReconciliation{}, err
	}

	trackedIDs := getDestinationStorageIDs(destinations)

	removedIDs := slices.DeleteFunc(slices.Clone(trackedIDs), func(storageID uuid.UUID) bool {
		return slices.Contains(destinationIDs, storageID)
	})

	addedIDs := slices.DeleteFunc(slices.Clone(destinationIDs), func(storageID uuid.UUID) bool {
		return slices.Contains(trackedIDs, storageID)
	})

	if err := s.destinations.deleteByStorageIDs(ctx, removedIDs); err != nil {
		return destinationReconciliation{}, err
	}

	nextGeneration := config.NextDestinationGeneration

	for _, storageID := range addedIDs {
		err := s.destinations.insert(ctx, Destination{
			StorageID:                storageID,
			DestinationGeneration:    nextGeneration,
			DestinationSince:         now,
			OutstandingDueAt:         nil,
			LastSuccessfulSnapshotAt: nil,
			LastError:                nil,
		})
		if err != nil {
			return destinationReconciliation{}, err
		}

		nextGeneration++
	}

	if nextGeneration != config.NextDestinationGeneration {
		if err := s.configs.updateNextDestinationGeneration(ctx, nextGeneration); err != nil {
			return destinationReconciliation{}, err
		}
	}

	return destinationReconciliation{
		PreviousCount:     len(trackedIDs),
		CurrentCount:      len(trackedIDs) - len(removedIDs) + len(addedIDs),
		AddedStorageIDs:   addedIDs,
		RemovedStorageIDs: removedIDs,
	}, nil
}

func getDestinationStorageIDs(destinations []Destination) []uuid.UUID {
	storageIDs := make([]uuid.UUID, 0, len(destinations))
	for _, destination := range destinations {
		storageIDs = append(storageIDs, destination.StorageID)
	}

	return uniqueIDs(storageIDs)
}
