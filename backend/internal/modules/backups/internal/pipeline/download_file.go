package pipeline

import (
	"context"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"

	"databasus-backend/internal/modules/databases"
)

// DownloadFile is a backup file as a download gets it. IsDecompressed tells that the file is the
// database itself, without the zstd compression of the stored file, so its length is the raw size
// of the database rather than the stored size.
type DownloadFile struct {
	File           io.ReadCloser
	IsDecompressed bool
}

// OpenDownloadFile opens the stored file of a backup of a database of databaseType, decrypted, and
// decompressed when its engine downloads the database itself.
func (p *Pipeline) OpenDownloadFile(
	ctx context.Context,
	databaseType databases.Type,
	backup StoredBackup,
) (DownloadFile, error) {
	engine, err := p.getEngine(databaseType)
	if err != nil {
		return DownloadFile{}, err
	}

	backupFile, err := p.OpenBackupFile(ctx, backup)
	if err != nil {
		return DownloadFile{}, err
	}

	if !engine.IsDecompressedOnDownload() {
		return DownloadFile{File: backupFile, IsDecompressed: false}, nil
	}

	decoder, err := zstd.NewReader(backupFile, zstd.WithDecoderConcurrency(1))
	if err != nil {
		_ = backupFile.Close()

		return DownloadFile{}, fmt.Errorf("failed to create zstd reader: %w", err)
	}

	return DownloadFile{
		File:           &decompressedBackupFile{decoder: decoder, backupFile: backupFile},
		IsDecompressed: true,
	}, nil
}

type decompressedBackupFile struct {
	decoder    *zstd.Decoder
	backupFile io.Closer
}

func (f *decompressedBackupFile) Read(buffer []byte) (int, error) {
	return f.decoder.Read(buffer)
}

func (f *decompressedBackupFile) Close() error {
	f.decoder.Close()

	return f.backupFile.Close()
}
