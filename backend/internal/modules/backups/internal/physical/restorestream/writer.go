package restorestream

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"strconv"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/chains"
	"databasus-backend/internal/modules/storages"
)

// Writer turns a resolved RestoreSet into the single tar stream the user (and,
// later, restore verification) consumes. Every artifact ships as stored — decrypted
// but still compressed: each backup as full/base.tar<ext> and incr-N/base.tar<ext>
// (with its reconstructed backup_manifest beside it), each WAL segment as
// wal/<segment>.zst, history files plaintext as wal/<name>.history. A set that ships
// WAL also names the timeline recovery must follow in RECOVERY_TARGET_TIMELINE. A trailing
// MANIFEST.sha256 lets the recipient verify the transfer. The recovery script that
// decompresses the blobs, folds the chain with pg_combinebackup and arms PITR (it
// takes the target as a CLI argument) is served separately, not shipped in the tar.
// It is transport- and auth-agnostic: callers decide who may stream and where the
// bytes go.
type Writer struct {
	storages storages.Module
}

const recoveryTargetTimelineEntry = "RECOVERY_TARGET_TIMELINE"

// Write fails on an encrypted artifact when masterKey is empty, rather than streaming a corrupt
// download.
func (rw *Writer) Write(
	ctx context.Context,
	w io.Writer,
	set *chains.RestoreSet,
	masterKey *crypto.MasterKey,
) error {
	tarWriter := tar.NewWriter(w)

	readers := newCachedStorageReaders(rw.storages)
	checksums := newChecksumLedger()

	fullSize, err := artifactSizeBytes(set.RootFull.ID, set.RootFull.BackupSizeMb)
	if err != nil {
		return fmt.Errorf("stream full backup: %w", err)
	}

	fullCopies := set.BackupCopies[set.RootFull.ID]
	if err := rw.writeBackupDir(ctx, tarWriter, "full", backupArtifact{
		ArchiveFiles:   catalog.GetArchiveFiles(fullCopies),
		Encryption:     set.RootFull.Encryption,
		EncryptionSalt: set.RootFull.EncryptionSalt,
		EncryptionIV:   set.RootFull.EncryptionIV,
		ManifestFiles:  catalog.GetManifestFiles(fullCopies),
		ManifestSalt:   set.RootFull.ManifestEncryptionSalt,
		ManifestIV:     set.RootFull.ManifestEncryptionIV,
		RowID:          set.RootFull.ID,
		Compression:    set.RootFull.Compression,
		SizeBytes:      fullSize,
	}, masterKey, readers, checksums); err != nil {
		return fmt.Errorf("stream full backup: %w", err)
	}

	for i, incremental := range set.Incrementals {
		incrSize, err := artifactSizeBytes(incremental.ID, incremental.BackupSizeMb)
		if err != nil {
			return fmt.Errorf("stream incremental %s: %w", incremental.ID, err)
		}

		incrementalCopies := set.BackupCopies[incremental.ID]
		if err := rw.writeBackupDir(ctx, tarWriter, fmt.Sprintf("incr-%d", i+1), backupArtifact{
			ArchiveFiles:   catalog.GetArchiveFiles(incrementalCopies),
			Encryption:     incremental.Encryption,
			EncryptionSalt: incremental.EncryptionSalt,
			EncryptionIV:   incremental.EncryptionIV,
			ManifestFiles:  catalog.GetManifestFiles(incrementalCopies),
			ManifestSalt:   incremental.ManifestEncryptionSalt,
			ManifestIV:     incremental.ManifestEncryptionIV,
			RowID:          incremental.ID,
			Compression:    incremental.Compression,
			SizeBytes:      incrSize,
		}, masterKey, readers, checksums); err != nil {
			return fmt.Errorf("stream incremental %s: %w", incremental.ID, err)
		}
	}

	for _, segment := range set.WalSegments {
		segmentFiles := catalog.GetStoredFilesOfCopies(set.WalSegmentCopies[segment.ID])
		if err := rw.writeWalSegment(ctx, tarWriter, segment, segmentFiles, masterKey, readers, checksums); err != nil {
			return fmt.Errorf("stream wal segment %s: %w", segment.WalFilename, err)
		}
	}

	for _, history := range set.HistoryFiles {
		historyFiles := catalog.GetStoredFilesOfCopies(set.WalHistoryFileCopies[history.ID])
		if err := rw.writeHistoryFile(
			ctx,
			tarWriter,
			history,
			historyFiles,
			masterKey,
			readers,
			checksums,
		); err != nil {
			return fmt.Errorf("stream history file %s: %w", history.HistoryFilename, err)
		}
	}

	if set.TargetTimelineID != nil {
		targetTimeline := []byte(strconv.Itoa(*set.TargetTimelineID) + "\n")
		if err := writeTarBytes(tarWriter, recoveryTargetTimelineEntry, 0o644, targetTimeline, checksums); err != nil {
			return err
		}
	}

	if err := writeTarBytes(tarWriter, "MANIFEST.sha256", 0o644, checksums.render(), checksums.skip()); err != nil {
		return err
	}

	return tarWriter.Close()
}

// The recovery script decompresses the blob into a directory and pg_combinebackup reads
// the manifest from there, one per input directory, so the manifest must ship beside the blob.
func (rw *Writer) writeBackupDir(
	ctx context.Context,
	tarWriter *tar.Writer,
	dirName string,
	artifact backupArtifact,
	masterKey *crypto.MasterKey,
	readers storages.StorageReaders,
	checksums *checksumLedger,
) error {
	// Ship as stored (decrypt only, still compressed); the recovery script
	// decompresses on the restore side. Decompressing here would inflate the blob
	// by its compression ratio and blow the download up by that factor.
	reader, cleanup, err := openArtifact(
		ctx,
		readers,
		masterKey,
		artifactSource{
			files:      artifact.ArchiveFiles,
			encryption: artifact.Encryption,
			salt:       artifact.EncryptionSalt,
			iv:         artifact.EncryptionIV,
			keyID:      artifact.RowID,
			codec:      catalog.BackupCompressionNone,
		},
	)
	if err != nil {
		return err
	}
	defer cleanup()

	blobName := dirName + "/base.tar" + compressionExtension(artifact.Compression)
	if err := streamSizedTarEntry(tarWriter, blobName, 0o600, artifact.SizeBytes, reader, checksums); err != nil {
		return err
	}

	return rw.writeManifest(ctx, tarWriter, dirName, artifact, masterKey, readers, checksums)
}

func (rw *Writer) writeManifest(
	ctx context.Context,
	tarWriter *tar.Writer,
	dirName string,
	artifact backupArtifact,
	masterKey *crypto.MasterKey,
	readers storages.StorageReaders,
	checksums *checksumLedger,
) error {
	// The manifest sidecar is stored as raw bytes (encrypted with the backup's
	// row ID but a fresh salt/IV), never zstd-compressed.
	reader, cleanup, err := openArtifact(
		ctx,
		readers,
		masterKey,
		artifactSource{
			files:      artifact.ManifestFiles,
			encryption: artifact.Encryption,
			salt:       artifact.ManifestSalt,
			iv:         artifact.ManifestIV,
			keyID:      artifact.RowID,
			codec:      catalog.BackupCompressionNone,
		},
	)
	if err != nil {
		return fmt.Errorf("open the manifest: %w", err)
	}
	defer cleanup()

	return streamTarEntry(tarWriter, dirName+"/backup_manifest", 0o600, reader, checksums)
}

func (rw *Writer) writeWalSegment(
	ctx context.Context,
	tarWriter *tar.Writer,
	segment *catalog.WalSegment,
	segmentFiles []storages.StoredFileReference,
	masterKey *crypto.MasterKey,
	readers storages.StorageReaders,
	checksums *checksumLedger,
) error {
	// WAL ships as stored (decrypt only, still zstd) under its bare name + .zst;
	// the recovery script decompresses on demand at replay time. Decompressing
	// here would re-inflate every near-empty segment back to a full 16 MB and
	// blow the download up by orders of magnitude.
	reader, cleanup, err := openArtifact(
		ctx,
		readers,
		masterKey,
		artifactSource{
			files:      segmentFiles,
			encryption: segment.Encryption,
			salt:       segment.EncryptionSalt,
			iv:         segment.EncryptionIV,
			keyID:      segment.ID,
			codec:      catalog.BackupCompressionNone,
		},
	)
	if err != nil {
		return err
	}
	defer cleanup()

	return streamTarEntry(tarWriter, "wal/"+segment.WalFilename+".zst", 0o600, reader, checksums)
}

func (rw *Writer) writeHistoryFile(
	ctx context.Context,
	tarWriter *tar.Writer,
	history *catalog.WalHistoryFile,
	historyFiles []storages.StoredFileReference,
	masterKey *crypto.MasterKey,
	readers storages.StorageReaders,
	checksums *checksumLedger,
) error {
	reader, cleanup, err := openHistoryArtifact(ctx, readers, masterKey, history, historyFiles)
	if err != nil {
		return err
	}
	defer cleanup()

	return streamTarEntry(tarWriter, "wal/"+history.HistoryFilename, 0o600, reader, checksums)
}
