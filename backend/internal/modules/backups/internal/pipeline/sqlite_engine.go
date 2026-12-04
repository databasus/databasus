package pipeline

import (
	"context"
	"io"
	"log/slog"

	"github.com/google/uuid"

	sqliteengine "databasus-backend/internal/engines/sqlite"
)

// bytesInMegabyte divides a byte count exactly: a power of two in float64 keeps every whole byte
// count below 2^53, so the download gets the exact length of the database back.
const bytesInMegabyte = 1024 * 1024

// sqliteEngine stores the zstd frame the SQLite reader made on the server as it is, and downloads it
// decompressed, as the .db file. It does not restore: the user puts the file in place.
type sqliteEngine struct {
	databases    sourceDatabases
	readerBuilds sqliteengine.ReaderBuilds
}

func (e *sqliteEngine) GetStoredCompression() storedCompression {
	return getStoredCompressionNone()
}

func (e *sqliteEngine) GetFileExtension() string {
	return ".db"
}

func (e *sqliteEngine) IsDecompressedOnDownload() bool {
	return true
}

func (e *sqliteEngine) OpenDumpSource(
	ctx context.Context,
	databaseID uuid.UUID,
	logger *slog.Logger,
) (logicalDumpSource, error) {
	logger.InfoContext(ctx, "creating sqlite backup via the sqlite reader")

	connectionSettings, err := e.databases.GetSqliteConnectionSettings(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	return &sqliteDumpSource{
		source: sqliteengine.NewSource(connectionSettings.Engine, e.readerBuilds),
		logger: logger,
	}, nil
}

func (e *sqliteEngine) OpenRestoreTarget(context.Context, restoreTargetSpec) (logicalRestoreSink, error) {
	return nil, ErrRestoreNotSupported
}

// sqliteDumpSource opens its SSH session in Dump: the copy is the whole operation.
type sqliteDumpSource struct {
	source *sqliteengine.Source
	logger *slog.Logger
}

// GetSizeEstimate knows nothing before the copy; Dump measures the size exactly.
func (s *sqliteDumpSource) GetSizeEstimate(context.Context) SizeEstimate {
	return SizeEstimate{RawDbSizeMb: 0, LargestIndexSizesMb: nil}
}

func (s *sqliteDumpSource) GetTimescaleDBVersion(context.Context) string {
	return ""
}

func (s *sqliteDumpSource) GetDatabaseVersion() string {
	return ""
}

func (s *sqliteDumpSource) Dump(ctx context.Context, output io.Writer) (DumpResult, error) {
	rawSizeBytes, err := s.source.Copy(ctx, s.logger, output)
	if err != nil {
		return getDumpResultUnmeasured(), err
	}

	return DumpResult{RawDbSizeMb: float64(rawSizeBytes) / bytesInMegabyte}, nil
}

func (s *sqliteDumpSource) Close() {}
