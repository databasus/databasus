package logical

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/google/uuid"

	files_utils "databasus-backend/internal/lib/filename"
	"databasus-backend/internal/modules/databases"
)

const bytesInMegabyte = 1024 * 1024

// GetBackupWithDatabase reads the backup and its database without an access check, for a download
// whose token already names the backup.
func (s *Service) GetBackupWithDatabase(
	ctx context.Context,
	backupID uuid.UUID,
) (LogicalBackup, databases.Database, error) {
	backup, isFound, err := s.repository.get(ctx, backupID)
	if err != nil {
		return LogicalBackup{}, databases.Database{}, err
	}

	if !isFound {
		return LogicalBackup{}, databases.Database{}, ErrBackupNotFound
	}

	backupDatabase, err := s.getDatabase(ctx, backup.DatabaseID)
	if err != nil {
		return LogicalBackup{}, databases.Database{}, err
	}

	return backup, backupDatabase, nil
}

// OpenBackupFile opens the stored file of the backup, decrypted.
func (s *Service) OpenBackupFile(ctx context.Context, backup LogicalBackup) (io.ReadCloser, error) {
	storedBackup, err := backup.GetStoredBackup()
	if err != nil {
		return nil, err
	}

	return s.pipeline.OpenBackupFile(ctx, storedBackup)
}

type DownloadFile struct {
	File      io.ReadCloser
	SizeBytes int64
}

// OpenDownloadFile opens the file a download of the backup sends: the stored file decrypted, or the
// database itself for an engine whose backups are downloaded decompressed.
func (s *Service) OpenDownloadFile(
	ctx context.Context,
	backup LogicalBackup,
	backupDatabase databases.Database,
) (DownloadFile, error) {
	storedBackup, err := backup.GetStoredBackup()
	if err != nil {
		return DownloadFile{}, err
	}

	downloadFile, err := s.pipeline.OpenDownloadFile(ctx, backupDatabase.Type, storedBackup)
	if err != nil {
		return DownloadFile{}, err
	}

	sizeMb := backup.BackupSizeMb
	if downloadFile.IsDecompressed {
		sizeMb = backup.BackupRawDbSizeMb
	}

	return DownloadFile{File: downloadFile.File, SizeBytes: int64(math.Round(sizeMb * bytesInMegabyte))}, nil
}

// GetDownloadFileName names a downloaded copy of the backup after its database, its time and the
// format of its engine.
func (s *Service) GetDownloadFileName(backup LogicalBackup, backupDatabase databases.Database) (string, error) {
	extension, err := s.pipeline.GetFileExtension(backupDatabase.Type)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s_backup_%s%s",
		files_utils.SanitizeFilename(backupDatabase.Name),
		backup.CreatedAt.UTC().Format("2006-01-02_15-04-05"),
		extension,
	), nil
}
