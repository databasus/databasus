package pipeline

import (
	"context"
	"io"

	"databasus-backend/internal/modules/storages"
)

// The reader returns the file in its stored format: the dump of PostgreSQL and MongoDB, and the
// zstd-compressed dump of MySQL and MariaDB.
func (p *Pipeline) OpenBackupFile(ctx context.Context, backup StoredBackup) (io.ReadCloser, error) {
	backupFile, err := storages.OpenFirstStoredFile(ctx, p.storages, backup.Files)
	if err != nil {
		return nil, err
	}

	decryptedStream, err := p.decryptIfEncrypted(backupFile, backup)
	if err != nil {
		_ = backupFile.Close()

		return nil, err
	}

	return &decryptedBackupFile{Reader: decryptedStream, storedFile: backupFile}, nil
}

type decryptedBackupFile struct {
	io.Reader

	storedFile io.Closer
}

func (f *decryptedBackupFile) Close() error {
	return f.storedFile.Close()
}
