package reader

import (
	"context"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
)

// compressionLevel is the fastest one: the reader runs on the user's server, where on a small VPS the
// CPU rather than the network limits the copy, and a stronger level saves less traffic than it
// costs time.
const compressionLevel = zstd.SpeedFastest

// copyPages writes the pages of the snapshot to output as one zstd frame. The frame declares the
// size of the database and carries a checksum of it, so Databasus rejects a copy that lost or
// changed any byte on the way.
func copyPages(ctx context.Context, copiedSnapshot *snapshot, output io.Writer) error {
	encoder, err := zstd.NewWriter(nil,
		zstd.WithEncoderLevel(compressionLevel),
		zstd.WithEncoderCRC(true),
		zstd.WithEncoderConcurrency(1),
	)
	if err != nil {
		return fmt.Errorf("create the zstd encoder: %w", err)
	}

	encoder.ResetContentSize(output, copiedSnapshot.getSizeBytes())

	if err := writePages(ctx, copiedSnapshot, encoder); err != nil {
		_ = encoder.Close()

		return err
	}

	if err := encoder.Close(); err != nil {
		return fmt.Errorf("finish the copy of %s: %w", copiedSnapshot.file.path, err)
	}

	return nil
}

func writePages(ctx context.Context, copiedSnapshot *snapshot, encoder *zstd.Encoder) error {
	rows, err := copiedSnapshot.transaction.QueryContext(ctx, "SELECT pgno, data FROM sqlite_dbpage")
	if err != nil {
		return copiedSnapshot.file.classifySqliteError(err)
	}
	defer func() { _ = rows.Close() }()

	expectedPageNumber := int64(1)

	for rows.Next() {
		var (
			pageNumber int64
			page       []byte
		)

		if err := rows.Scan(&pageNumber, &page); err != nil {
			return copiedSnapshot.file.classifySqliteError(err)
		}

		if pageNumber != expectedPageNumber || int64(len(page)) != copiedSnapshot.pageSize {
			return copiedSnapshot.newReadFailure(fmt.Sprintf(
				"page %d of %d bytes came where page %d of %d bytes was expected",
				pageNumber, len(page), expectedPageNumber, copiedSnapshot.pageSize,
			))
		}

		if _, err := encoder.Write(page); err != nil {
			return fmt.Errorf("send page %d of %s: %w", pageNumber, copiedSnapshot.file.path, err)
		}

		expectedPageNumber++
	}

	if err := rows.Err(); err != nil {
		return copiedSnapshot.file.classifySqliteError(err)
	}

	if expectedPageNumber-1 != copiedSnapshot.pageCount {
		return copiedSnapshot.newReadFailure(fmt.Sprintf(
			"read %d pages of the %d the database has", expectedPageNumber-1, copiedSnapshot.pageCount,
		))
	}

	return nil
}

func (s *snapshot) newReadFailure(reason string) error {
	return &readerprotocol.ClassifiedError{
		Class:   readerprotocol.FailureClassReadFailed,
		Message: "cannot copy " + s.file.path + ": " + reason,
	}
}
