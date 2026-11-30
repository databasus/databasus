package config

import (
	"context"
	"slices"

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

	if !isFound || current.HistoryGeneration != publication.Generation {
		return ErrStaleStoragePublication
	}

	isSelected := slices.ContainsFunc(current.Storages, func(configStorage ConfigStorage) bool {
		return configStorage.ID == publication.ConfigStorageID
	})
	if !isSelected {
		return ErrStaleStoragePublication
	}

	return nil
}
