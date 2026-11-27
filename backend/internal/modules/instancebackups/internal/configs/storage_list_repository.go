package configs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

// storageListRepository keeps one list of storage references: the manual selection or the
// exclusions. Both have the same shape and change only as a whole or when storages are deleted.
type storageListRepository struct {
	db            *gorm.DB
	table         string
	addedAtColumn string
}

func (r *storageListRepository) list(ctx context.Context) ([]uuid.UUID, error) {
	storageIDs := []uuid.UUID{}

	err := database.Conn(ctx, r.db).
		Raw("SELECT storage_id FROM " + r.table + " ORDER BY storage_id").
		Scan(&storageIDs).Error
	if err != nil {
		return nil, fmt.Errorf("list %s: %w", r.table, err)
	}

	return storageIDs, nil
}

// replace keeps the time a storage was added to the list while it stays in it.
func (r *storageListRepository) replace(ctx context.Context, storageIDs []uuid.UUID, now time.Time) error {
	conn := database.Conn(ctx, r.db)

	var deletionErr error
	if len(storageIDs) == 0 {
		deletionErr = conn.Exec("DELETE FROM " + r.table).Error
	} else {
		deletionErr = conn.Exec("DELETE FROM "+r.table+" WHERE storage_id NOT IN ?", storageIDs).Error
	}

	if deletionErr != nil {
		return fmt.Errorf("replace %s: %w", r.table, deletionErr)
	}

	for _, storageID := range storageIDs {
		err := conn.Exec("INSERT INTO "+r.table+" (storage_id, "+r.addedAtColumn+") VALUES (?, ?) "+
			"ON CONFLICT (storage_id) DO NOTHING", storageID, now).Error
		if err != nil {
			return fmt.Errorf("replace %s: %w", r.table, err)
		}
	}

	return nil
}

func (r *storageListRepository) deleteByStorageIDs(ctx context.Context, storageIDs []uuid.UUID) error {
	if len(storageIDs) == 0 {
		return nil
	}

	err := database.Conn(ctx, r.db).Exec("DELETE FROM "+r.table+" WHERE storage_id IN ?", storageIDs).Error
	if err != nil {
		return fmt.Errorf("delete storages from %s: %w", r.table, err)
	}

	return nil
}
