package config

import (
	"context"

	"databasus-backend/internal/lib/database"
)

func (s *Service) CheckStoragePublication(ctx context.Context, publication StoragePublication) error {
	if err := database.RequireTransaction(ctx); err != nil {
		return err
	}

	if err := s.databases.LockDatabaseForBackup(ctx, publication.DatabaseID); err != nil {
		return err
	}
	if err := s.repository.LockDatabaseConfig(ctx, publication.DatabaseID); err != nil {
		return err
	}

	current, isFound, err := s.repository.GetBackupConfig(ctx, publication.DatabaseID, ForShareRowLock)
	if err != nil {
		return err
	}

	primaryStorageID := current.GetPrimaryStorageID()
	if !isFound || current.StorageGeneration != publication.Generation || primaryStorageID == nil ||
		*primaryStorageID != publication.StorageID {
		return ErrStaleStoragePublication
	}
	return nil
}
