package pipeline

import (
	"context"
	"log/slog"

	"databasus-backend/internal/modules/databases"
)

// recordVersionChange writes the version a dump source found on the server when it differs from the
// version the backup read from the record, before the dump starts. The record keeps a version a user
// saved in the meantime, which the databases module reports as not recorded.
func recordVersionChange(
	ctx context.Context,
	databaseRecords sourceDatabases,
	change databases.DetectedVersionChange,
	logger *slog.Logger,
) error {
	if change.DetectedVersion == change.RecordedVersion {
		return nil
	}

	isRecorded, err := databaseRecords.RecordDetectedVersion(ctx, change)
	if err != nil {
		return err
	}

	logger.InfoContext(ctx, "server version changed since the database was saved",
		slog.String("recorded_version", change.RecordedVersion),
		slog.String("detected_version", change.DetectedVersion),
		slog.Bool("is_recorded", isRecorded))

	return nil
}
