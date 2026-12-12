package config

import (
	"context"
	"slices"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/storages"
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

func (p StoragePublication) GetWriteSelection() storages.LocalFileRegistering {
	return storages.LocalFileRegistering{
		DatabaseID:        p.DatabaseID,
		ConfigStorageID:   p.ConfigStorageID,
		HistoryGeneration: &p.Generation,
	}
}

func (s *Service) CheckWriteSelection(ctx context.Context, event storages.LocalFileRegistering) error {
	if event.HistoryGeneration != nil {
		return s.CheckStoragePublication(
			ctx,
			StoragePublication{
				DatabaseID:      event.DatabaseID,
				ConfigStorageID: event.ConfigStorageID,
				Generation:      *event.HistoryGeneration,
			},
		)
	}
	if err := s.LockBackupConfigForPublication(ctx, event.DatabaseID); err != nil {
		return err
	}
	isSelected, err := s.IsConfigStorageSelected(ctx, event.ConfigStorageID)
	if err != nil {
		return err
	}
	if !isSelected {
		return ErrStaleStoragePublication
	}
	return nil
}
