package restorestream

import (
	"compress/gzip"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"slices"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

// backupArtifact is the per-FULL/INCR data the writer needs, flattened so the
// FULL and INCR paths share writeBackupDir.
// ArchiveFiles and ManifestFiles come in the order the stream tries the copies.
type backupArtifact struct {
	ArchiveFiles   []storages.StoredFileReference
	Encryption     catalog.BackupEncryption
	EncryptionSalt *string
	EncryptionIV   *string
	ManifestFiles  []storages.StoredFileReference
	ManifestSalt   *string
	ManifestIV     *string
	RowID          uuid.UUID
	Compression    catalog.BackupCompression
	SizeBytes      int64
}

// compressionExtension is the suffix the shipped backup blob carries so the
// recovery script knows how to decompress it before pg_combinebackup.
func compressionExtension(codec catalog.BackupCompression) string {
	switch codec {
	case catalog.BackupCompressionGzip:
		return ".gz"
	case catalog.BackupCompressionZstd:
		return ".zst"
	case catalog.BackupCompressionNone:
		return ""
	default:
		return ""
	}
}

// artifactSizeBytes recovers the exact byte length of the stored, decrypt-only
// (still-compressed) artifact from BackupSizeMb so the blob can be streamed into a
// tar entry, whose header needs the size up front, without buffering it. sizeMb is
// bytes/2²⁰ held in a float64; scaling by a power of two is lossless in IEEE-754,
// so the round trip is exact. A completed backup always records it — a nil here is
// a bug, not a zero-byte file.
func artifactSizeBytes(backupID uuid.UUID, sizeMb *float64) (int64, error) {
	if sizeMb == nil {
		return 0, fmt.Errorf("backup %s has no recorded size", backupID)
	}

	return int64(math.Round(*sizeMb * 1024 * 1024)), nil
}

// artifactSource describes how to open one stored object back into plaintext. files are its copies
// in the order they are tried. codec is catalog.BackupCompressionNone for objects stored raw
// (manifests).
type artifactSource struct {
	files      []storages.StoredFileReference
	encryption catalog.BackupEncryption
	salt, iv   *string
	keyID      uuid.UUID
	codec      catalog.BackupCompression
}

// The returned cleanup tears the decrypt/decompress layers down in order and must be invoked by the
// caller.
func openArtifact(
	ctx context.Context,
	readers storages.StorageReaders,
	masterKey *crypto.MasterKey,
	src artifactSource,
) (io.Reader, func(), error) {
	base, err := storages.OpenFirstStoredFile(ctx, readers, src.files)
	if err != nil {
		return nil, nil, err
	}

	cleanups := []func(){func() { _ = base.Close() }}
	runCleanup := func() {
		for _, cleanup := range slices.Backward(cleanups) {
			cleanup()
		}
	}

	reader := io.Reader(base)

	if src.encryption == catalog.BackupEncryptionEncrypted {
		decryptedReader, err := newDecryptingReader(reader, masterKey, src)
		if err != nil {
			runCleanup()

			return nil, nil, err
		}

		reader = decryptedReader
	}

	decompressed, closeDecompressor, err := newDecompressor(reader, src.codec)
	if err != nil {
		runCleanup()

		return nil, nil, fmt.Errorf("decompress artifact %s: %w", src.keyID, err)
	}

	cleanups = append(cleanups, closeDecompressor)

	return decompressed, runCleanup, nil
}

// newDecompressor wraps r in the reader for codec. The returned closer must be
// called (zstd owns goroutines; gzip holds buffers).
func newDecompressor(
	r io.Reader,
	codec catalog.BackupCompression,
) (io.Reader, func(), error) {
	switch codec {
	case catalog.BackupCompressionZstd:
		decoder, err := zstd.NewReader(r)
		if err != nil {
			return nil, nil, err
		}

		return decoder, decoder.Close, nil

	case catalog.BackupCompressionGzip:
		reader, err := gzip.NewReader(r)
		if err != nil {
			return nil, nil, err
		}

		return reader, func() { _ = reader.Close() }, nil

	case catalog.BackupCompressionNone:
		return r, func() {}, nil

	default:
		return nil, nil, fmt.Errorf("unknown compression codec %q", codec)
	}
}

func newDecryptingReader(
	reader io.Reader,
	masterKey *crypto.MasterKey,
	src artifactSource,
) (io.Reader, error) {
	if masterKey == nil {
		return nil, fmt.Errorf("artifact %s is encrypted but no master key was provided", src.keyID)
	}
	if src.salt == nil || src.iv == nil {
		return nil, fmt.Errorf("artifact %s is encrypted but missing salt/iv", src.keyID)
	}

	salt, err := base64.StdEncoding.DecodeString(*src.salt)
	if err != nil {
		return nil, fmt.Errorf("decode salt of artifact %s: %w", src.keyID, err)
	}

	iv, err := base64.StdEncoding.DecodeString(*src.iv)
	if err != nil {
		return nil, fmt.Errorf("decode iv of artifact %s: %w", src.keyID, err)
	}

	return crypto.NewDecryptingReader(reader, masterKey, src.keyID, crypto.StreamHeader{Salt: salt, Nonce: iv})
}
