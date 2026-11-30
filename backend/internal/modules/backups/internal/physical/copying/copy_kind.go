package copying

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
	"databasus-backend/internal/modules/storages"
)

// slotKind separates the copies that run for hours from the small ones, so a FULL being copied never
// holds back WAL and the WAL of many databases never leaves a FULL waiting.
type slotKind int

const (
	slotLarge slotKind = iota
	slotSmall
)

// copyKind describes one kind of physical backup artifact as the worker copies it: where its copies
// and its rows live, which rows count as committed, how its copies queue up in one target storage
// and which files one copy consists of.
type copyKind struct {
	Name string
	// Write is what a storage that refuses the copy fails to write, as its incident names it.
	Write          storagewriteincidents.WriteKind
	CopyTable      string
	ArtifactTable  string
	ArtifactColumn string
	Slot           slotKind
	// CommittedFilter is the condition on the artifact row under which its copies may be copied.
	CommittedFilter string
	// QueueColumn orders the copies of one target storage. For WAL it is the time of receipt, which
	// follows the WAL position within a database and timeline, so the point a secondary storage can
	// restore to moves forward evenly.
	QueueColumn string
	// LabelExpression names the artifact in the object names of its copies.
	LabelExpression string
	// FileSuffixes holds one suffix per file of a copy, in the order of the copy's name columns.
	FileSuffixes []string
	// FindSourceFiles lists, for every file of a copy, the stored files to copy it from in the order
	// of the config's storage list, then the stored copies outside it.
	FindSourceFiles func(
		ctx context.Context,
		copies *catalog.Copies,
		artifactID uuid.UUID,
	) ([][]storages.StoredFileReference, error)
}

// getClaimOrder lists the kinds in the order a pass claims them: a history file opens a timeline the
// later WAL depends on, and a FULL or INCR anchors the chain the WAL continues.
func getClaimOrder() []copyKind {
	return []copyKind{getHistoryFileKind(), getBackupKind(), getWalSegmentKind()}
}

func getHistoryFileKind() copyKind {
	return copyKind{
		Name:            "history file",
		Write:           storagewriteincidents.WriteKindTimelineHistory,
		CopyTable:       "backups_physical_wal_history_file_copies",
		ArtifactTable:   "backups_physical_wal_history_files",
		ArtifactColumn:  "wal_history_file_id",
		Slot:            slotSmall,
		CommittedFilter: "TRUE",
		QueueColumn:     "artifact.created_at",
		LabelExpression: "'HIST-tl' || artifact.timeline_id",
		FileSuffixes:    []string{".history.zst"},
		FindSourceFiles: func(
			ctx context.Context,
			copies *catalog.Copies,
			artifactID uuid.UUID,
		) ([][]storages.StoredFileReference, error) {
			storedCopies, err := copies.WalHistoryFiles.FindStoredByHistoryFileIDs(ctx, []uuid.UUID{artifactID})
			if err != nil {
				return nil, err
			}

			return [][]storages.StoredFileReference{catalog.GetStoredFilesOfCopies(storedCopies[artifactID])}, nil
		},
	}
}

func getBackupKind() copyKind {
	return copyKind{
		Name:            "backup",
		Write:           storagewriteincidents.WriteKindBackupCopy,
		CopyTable:       "backups_physical_copies",
		ArtifactTable:   "backups_physical",
		ArtifactColumn:  "backup_id",
		Slot:            slotLarge,
		CommittedFilter: "artifact.status = 'COMPLETED'",
		QueueColumn:     "artifact.created_at",
		LabelExpression: "artifact.kind || '-tl' || artifact.timeline_id",
		FileSuffixes:    []string{"", catalog.ManifestSuffix},
		FindSourceFiles: func(
			ctx context.Context,
			copies *catalog.Copies,
			artifactID uuid.UUID,
		) ([][]storages.StoredFileReference, error) {
			storedCopies, err := copies.Backups.FindStoredByBackupIDs(ctx, []uuid.UUID{artifactID})
			if err != nil {
				return nil, err
			}

			return [][]storages.StoredFileReference{
				catalog.GetArchiveFiles(storedCopies[artifactID]),
				catalog.GetManifestFiles(storedCopies[artifactID]),
			}, nil
		},
	}
}

func getWalSegmentKind() copyKind {
	return copyKind{
		Name:            "wal segment",
		Write:           storagewriteincidents.WriteKindWalSegment,
		CopyTable:       "backups_physical_wal_segment_copies",
		ArtifactTable:   "backups_physical_wal_segments",
		ArtifactColumn:  "wal_segment_id",
		Slot:            slotSmall,
		CommittedFilter: "artifact.committed_at IS NOT NULL",
		QueueColumn:     "artifact.received_at",
		LabelExpression: "'WAL-tl' || artifact.timeline_id || '-' || artifact.wal_filename",
		FileSuffixes:    []string{".zst"},
		FindSourceFiles: func(
			ctx context.Context,
			copies *catalog.Copies,
			artifactID uuid.UUID,
		) ([][]storages.StoredFileReference, error) {
			storedCopies, err := copies.WalSegments.FindStoredBySegmentIDs(ctx, []uuid.UUID{artifactID})
			if err != nil {
				return nil, err
			}

			return [][]storages.StoredFileReference{catalog.GetStoredFilesOfCopies(storedCopies[artifactID])}, nil
		},
	}
}
