package config

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) LockBackupConfig(ctx context.Context, databaseID uuid.UUID) (AnyBackupConfig, error) {
	if err := s.repository.LockPhysicalHistory(ctx, databaseID); err != nil {
		return nil, err
	}
	if err := s.databases.LockDatabaseForBackup(ctx, databaseID); err != nil {
		return nil, err
	}
	if err := s.repository.LockDatabaseConfig(ctx, databaseID); err != nil {
		return nil, err
	}
	if _, _, err := s.repository.GetBackupConfig(ctx, databaseID, ForUpdateRowLock); err != nil {
		return nil, err
	}
	return s.ReadBackupConfig(ctx, databaseID)
}

// LockBackupConfigForPublication takes the database and config locks a publication takes, and a
// share lock on the saved config row until the caller's transaction ends. It never waits for the
// physical-history lock, so a save, which takes that lock first, cannot deadlock with it.
func (s *Service) LockBackupConfigForPublication(ctx context.Context, databaseID uuid.UUID) error {
	if err := s.databases.LockDatabaseForBackup(ctx, databaseID); err != nil {
		return err
	}
	if err := s.repository.LockDatabaseConfig(ctx, databaseID); err != nil {
		return err
	}
	_, _, err := s.repository.GetBackupConfig(ctx, databaseID, ForShareRowLock)

	return err
}

// LockBackupConfigForRestoreStream holds the saved config row against a save of the list until the
// caller's transaction ends. A restore stream selects its restore set under it, so a save that removes
// copies either sees the stream registered or commits before the stream reads the catalog.
func (s *Service) LockBackupConfigForRestoreStream(ctx context.Context, databaseID uuid.UUID) error {
	_, _, err := s.repository.GetBackupConfig(ctx, databaseID, ForKeyShareRowLock)

	return err
}
