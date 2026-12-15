package backuping

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/privatefiles"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

func downloadParentManifest(
	ctx context.Context,
	spec backupExecutionSpec,
) (manifestPath string, cleanup func(), err error) {
	opened, openedStorageID, err := openParentManifest(ctx, spec)
	if err != nil {
		return "", func() {}, fmt.Errorf("fetch parent manifest: %w", &parentManifestOpenError{Err: err})
	}
	defer func() { _ = opened.Close() }()

	return stageManifest(spec, opened, openedStorageID)
}

func stageManifest(
	spec backupExecutionSpec,
	opened io.Reader,
	openedStorageID uuid.UUID,
) (manifestPath string, cleanup func(), err error) {
	tmpDir, err := privatefiles.NewTempDirectory(spec.PrivateTempDir, "pgincr_")
	if err != nil {
		return "", func() {}, fmt.Errorf("create temp dir: %w", err)
	}

	cleanupAll := func() { _ = os.RemoveAll(tmpDir) }

	reader := &storageStreamReader{reader: opened, readErr: nil}
	decoded := io.Reader(reader)

	if spec.ParentManifest.Encryption == catalog.BackupEncryptionEncrypted {
		decoded, err = decryptParentManifest(reader, spec)
		if err != nil {
			cleanupAll()

			if reader.readErr != nil {
				return "", func() {}, fmt.Errorf("read parent manifest: %w",
					&parentManifestStreamError{StorageID: openedStorageID, Err: reader.readErr})
			}

			return "", func() {}, err
		}
	}

	manifestPath = filepath.Join(tmpDir, "backup_manifest")

	out, err := os.Create(manifestPath)
	if err != nil {
		cleanupAll()

		return "", func() {}, fmt.Errorf("create manifest temp file: %w", err)
	}

	if _, err := io.Copy(out, decoded); err != nil {
		_ = out.Close()
		cleanupAll()

		if reader.readErr != nil {
			return "", func() {}, fmt.Errorf("read parent manifest: %w",
				&parentManifestStreamError{StorageID: openedStorageID, Err: reader.readErr})
		}

		if spec.ParentManifest.Encryption == catalog.BackupEncryptionEncrypted {
			return "", func() {}, fmt.Errorf("decrypt parent manifest: %w", &parentManifestUnreadableError{Err: err})
		}

		return "", func() {}, fmt.Errorf("copy manifest into temp file: %w", err)
	}

	if err := out.Close(); err != nil {
		cleanupAll()

		return "", func() {}, fmt.Errorf("close manifest temp file: %w", err)
	}

	return manifestPath, cleanupAll, nil
}

// openParentManifest opens the first stored copy of the manifest that opens, in the order of its
// references, and says which storage serves it, so a stream that breaks off later names that storage.
func openParentManifest(ctx context.Context, spec backupExecutionSpec) (io.ReadCloser, uuid.UUID, error) {
	if len(spec.ParentManifest.Files) == 0 {
		return nil, uuid.Nil, storages.ErrNoStoredFileReference
	}

	openErrors := make([]error, 0, len(spec.ParentManifest.Files))

	for _, reference := range spec.ParentManifest.Files {
		opened, err := storages.OpenFirstStoredFile(ctx, spec.FileStore, []storages.StoredFileReference{reference})
		if err != nil {
			openErrors = append(openErrors, err)

			continue
		}

		return opened, reference.StorageID, nil
	}

	return nil, uuid.Nil, errors.Join(openErrors...)
}

func decryptParentManifest(reader io.Reader, spec backupExecutionSpec) (io.Reader, error) {
	salt, err := base64.StdEncoding.DecodeString(spec.ParentManifest.Salt)
	if err != nil {
		return nil, fmt.Errorf("decode parent manifest salt: %w", err)
	}

	nonce, err := base64.StdEncoding.DecodeString(spec.ParentManifest.IV)
	if err != nil {
		return nil, fmt.Errorf("decode parent manifest nonce: %w", err)
	}

	dec, err := crypto.NewDecryptingReader(
		reader, spec.MasterKey, spec.ParentManifest.BackupID, crypto.StreamHeader{Salt: salt, Nonce: nonce},
	)
	if err != nil {
		return nil, fmt.Errorf("init decryption reader: %w", err)
	}

	return dec, nil
}

// storageStreamReader keeps the storage's read error apart from a decryption or write error, which
// the copy reports in its place.
type storageStreamReader struct {
	reader  io.Reader
	readErr error
}

func (r *storageStreamReader) Read(buffer []byte) (int, error) {
	readCount, err := r.reader.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		r.readErr = err
	}

	return readCount, err
}
