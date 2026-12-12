package timelines

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/klauspost/compress/zstd"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/storages"
)

type HistoryUploadSpec struct {
	Publication config.PublicationFence
	TimelineID  int
	// SourceClusterID is the source cluster the history is published into: the one the source answers for.
	SourceClusterID uuid.UUID
	FileStore       storages.Module
	Clock           clock.Source
	Transactor      *database.Transactor
	SourceDB        databases.PostgresqlPhysicalConnectionSettings
	StorageID       uuid.UUID
	// ConfigStorageID is the selection of StorageID in the config's list.
	ConfigStorageID uuid.UUID
	HistoryRepo     *catalog.WalHistoryRepository
	Copies          *catalog.Copies
	Encryption      catalog.BackupEncryption
	MasterKey       *crypto.MasterKey
	// WriteIncidents counts the uploads the storage refuses and accepts.
	WriteIncidents *storagewriteincidents.Service
	Logger         *slog.Logger
}

// Idempotent on (source_cluster_id, timeline_id) through the UNIQUE constraint: a
// duplicate insert returns the existing row instead of an error.
func UploadHistoryFile(
	ctx context.Context,
	spec HistoryUploadSpec,
) (*catalog.WalHistoryFile, error) {
	timelineID := spec.TimelineID
	historyRepo := spec.HistoryRepo
	encryption := spec.Encryption
	masterKey := spec.MasterKey
	logger := spec.Logger
	storageID := spec.StorageID

	databaseID := spec.SourceDB.DatabaseID

	expectedSystemIdentifier := ""
	if spec.SourceDB.SystemIdentifier != nil {
		expectedSystemIdentifier = *spec.SourceDB.SystemIdentifier
	}
	history, err := pgphysical.NewSource(spec.SourceDB.Engine).
		GetTimelineHistory(ctx, pgphysical.TimelineHistoryRequest{
			ExpectedSystemIdentifier: expectedSystemIdentifier, TimelineID: timelineID,
		})
	if err != nil {
		return nil, err
	}

	existing, err := findPublishedHistory(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("query existing history row: %w", err)
	}

	if existing != nil {
		return reconcilePublishedHistory(ctx, spec, existing, history.Fork)
	}

	historyFilename := history.Filename
	body := history.Body

	historyFileID := uuid.New()
	// The row's own identity is the per-attempt component: a retry for the same
	// timeline writes a different object than the one a pending cleanup owns.
	storageObjectName := fmt.Sprintf("%s-HIST-tl%d-%s.history.zst", databaseID, timelineID, historyFileID)

	artifactReader, err := buildHistoryArtifactReader(historyArtifactSpec{
		Body: body, Encryption: encryption, MasterKey: masterKey, HistoryFileID: historyFileID,
	})
	if err != nil {
		return nil, err
	}

	artifactReference := storages.StoredFileReference{StorageID: storageID, FileName: storageObjectName}
	artifactReceipt, err := spec.FileStore.WriteSelectedFile(
		ctx,
		storages.SelectedFile{
			Reference: artifactReference,
			Selection: spec.Publication.Publication.GetWriteSelection(),
		},
		artifactReader,
	)
	pendingID := artifactReceipt.PendingDeletionID
	if registered, ok := errors.AsType[*storages.RegisteredWriteError](err); ok {
		pendingID = registered.PendingDeletionID
	}
	if err != nil {
		defer logger.DebugContext(
			ctx,
			"upload attempt failed",
			slog.String("file_name", storageObjectName),
			slog.Any("error", err),
		)
	}

	hasPublishedHistory := false
	defer func() {
		if hasPublishedHistory || pendingID == uuid.Nil {
			return
		}

		discardCtx := context.WithoutCancel(ctx)
		if discardErr := spec.Transactor.Transaction(discardCtx, func(ctx context.Context) error {
			return spec.FileStore.RequestDiscardedFileDeletions(ctx, storages.DiscardedFiles{
				PendingDeletionID: pendingID,
				DatabaseID:        databaseID,
				References:        []storages.StoredFileReference{artifactReference},
			})
		}); discardErr != nil {
			logger.WarnContext(discardCtx, "failed to discard a history upload",
				slog.Any("file_name", storageObjectName), slog.Any("error", discardErr))
		}
	}()

	if err != nil {
		if ctx.Err() == nil {
			failure := storagewriteincidents.WriteFailure{
				Selection: spec.Publication.Publication.GetWriteSelection(),
				Kind:      storagewriteincidents.WriteKindTimelineHistory,
				Cause:     err,
			}
			if _, failureErr := spec.WriteIncidents.RecordWriteFailure(ctx, failure); failureErr != nil {
				return nil, fmt.Errorf("upload history artifact: %w", failureErr)
			}
		}

		return nil, fmt.Errorf("upload history artifact: %w", err)
	}

	compressedSizeBytes := artifactReader.Size()

	row := &catalog.WalHistoryFile{
		ID:               historyFileID,
		DatabaseID:       databaseID,
		SourceClusterID:  spec.SourceClusterID,
		TimelineID:       timelineID,
		HistoryFilename:  historyFilename,
		ParentTimelineID: &history.Fork.ParentTimelineID,
		ForkLSN:          &history.Fork.ForkLSN,
		IsConflicting:    false,
		CompressedSizeMb: float64(compressedSizeBytes) / (1024 * 1024),
		CreatedAt:        spec.Clock.Now(),
	}

	err = spec.Transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := spec.Publication.Validate(ctx); err != nil {
			return err
		}

		publishedAt := spec.Clock.Now()
		if insertErr := historyRepo.Insert(ctx, row, publishedAt); insertErr != nil {
			return insertErr
		}

		if insertErr := spec.Copies.WalHistoryFiles.Insert(ctx, &catalog.WalHistoryFileCopy{
			WalHistoryFileID: historyFileID, StorageID: storageID, ConfigStorageID: spec.ConfigStorageID,
			FileName: storageObjectName, Status: catalog.CopyStatusStored, NextAttemptAt: publishedAt,
			StoredAt: &publishedAt, CreatedAt: publishedAt,
		}); insertErr != nil {
			return insertErr
		}

		if planErr := spec.Copies.WalHistoryFiles.PlanInListedStorages(
			ctx,
			historyFileID,
			publishedAt,
		); planErr != nil {
			return planErr
		}

		return spec.FileStore.ConfirmFileWrites(ctx, []storages.WriteReceipt{artifactReceipt})
	})
	if err != nil {
		if isUniqueViolation(err) {
			logger.DebugContext(
				ctx,
				"history row inserted by concurrent caller",
				slog.Any("database_id", databaseID),
				slog.Any("timeline_id", timelineID),
			)

			existing, lookupErr := findPublishedHistory(ctx, spec)
			if lookupErr != nil {
				return nil, lookupErr
			}

			if existing == nil {
				return nil, ErrHistoryPublicationMissing
			}

			return reconcilePublishedHistory(ctx, spec, existing, history.Fork)
		}

		return nil, fmt.Errorf("insert history row: %w", err)
	}

	hasPublishedHistory = true
	spec.Copies.DeliveryWake.Wake()
	spec.WriteIncidents.RecordWriteSuccess(ctx, spec.ConfigStorageID)

	return row, nil
}

// reconcilePublishedHistory compares a fresh verified history with the row already published for
// its timeline. A row without a fork point predates fork points and is reused as it is. A row whose
// fork point differs, as when a cluster restored from a backup reuses the timeline number on another
// branch, is marked conflicting for good, so no line crosses it.
func reconcilePublishedHistory(
	ctx context.Context,
	spec HistoryUploadSpec,
	published *catalog.WalHistoryFile,
	fork pgphysical.TimelineFork,
) (*catalog.WalHistoryFile, error) {
	isLegacy := published.ParentTimelineID == nil || published.ForkLSN == nil
	isMatching := !isLegacy && *published.ParentTimelineID == fork.ParentTimelineID &&
		*published.ForkLSN == fork.ForkLSN
	if isLegacy || isMatching || published.IsConflicting {
		spec.Logger.DebugContext(
			ctx,
			"history file already in catalog",
			slog.Any("database_id", spec.SourceDB.DatabaseID),
			slog.Any("timeline_id", spec.TimelineID),
		)

		return published, nil
	}

	if err := spec.HistoryRepo.MarkConflicting(ctx, published.ID); err != nil {
		return nil, fmt.Errorf("mark conflicting history: %w", err)
	}
	published.IsConflicting = true

	spec.Logger.WarnContext(
		ctx,
		"timeline history conflicts with the published history; its fork point will not be crossed",
		slog.Any("database_id", spec.SourceDB.DatabaseID),
		slog.Any("timeline_id", spec.TimelineID),
	)

	return published, nil
}

type historyArtifactSpec struct {
	Body          []byte
	Encryption    catalog.BackupEncryption
	MasterKey     *crypto.MasterKey
	HistoryFileID uuid.UUID
}

// Timeline history is small enough to compress in memory before uploading. An encrypted file carries
// its salt and nonce in the header it starts with, which is how a restore finds them.
func buildHistoryArtifactReader(spec historyArtifactSpec) (*bytes.Reader, error) {
	compressed, err := compressZstd(spec.Body)
	if err != nil {
		return nil, err
	}

	if spec.Encryption != catalog.BackupEncryptionEncrypted {
		return bytes.NewReader(compressed), nil
	}

	var encBuf bytes.Buffer

	encryptingWriter, _, err := crypto.NewEncryptingWriter(&encBuf, spec.MasterKey, spec.HistoryFileID)
	if err != nil {
		return nil, fmt.Errorf("setup history encryption: %w", err)
	}

	if _, err := encryptingWriter.Write(compressed); err != nil {
		return nil, fmt.Errorf("encrypt history body: %w", err)
	}

	if err := encryptingWriter.Close(); err != nil {
		return nil, fmt.Errorf("close history encryption writer: %w", err)
	}

	return bytes.NewReader(encBuf.Bytes()), nil
}

func compressZstd(input []byte) ([]byte, error) {
	var buf bytes.Buffer

	encoder, err := zstd.NewWriter(&buf, zstd.WithEncoderLevel(zstd.SpeedDefault))
	if err != nil {
		return nil, fmt.Errorf("init zstd writer: %w", err)
	}

	if _, err := io.Copy(encoder, bytes.NewReader(input)); err != nil {
		_ = encoder.Close()

		return nil, fmt.Errorf("zstd encode: %w", err)
	}

	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("close zstd writer: %w", err)
	}

	return buf.Bytes(), nil
}

func isUniqueViolation(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && postgresError.Code == "23505"
}

func findPublishedHistory(ctx context.Context, spec HistoryUploadSpec) (*catalog.WalHistoryFile, error) {
	var history *catalog.WalHistoryFile
	err := spec.Transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := spec.Publication.Validate(ctx); err != nil {
			return err
		}

		var err error
		history, _, err = spec.HistoryRepo.FindBySourceClusterTimeline(ctx, spec.SourceClusterID, spec.TimelineID)

		return err
	})

	return history, err
}
