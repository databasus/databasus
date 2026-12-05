package pipeline

import (
	"context"
	"io"
	"log/slog"

	"github.com/google/uuid"

	filesengine "databasus-backend/internal/engines/files"
)

// filesEngine stores the gzip-compressed tar the engine writes as it is, and downloads it the same
// way, as a .tar.gz file. It does not restore: the user extracts the archive on the server.
type filesEngine struct {
	databases sourceDatabases
}

func (e *filesEngine) GetStoredCompression() storedCompression {
	return getStoredCompressionNone()
}

func (e *filesEngine) GetFileExtension() string {
	return ".tar.gz"
}

func (e *filesEngine) IsDecompressedOnDownload() bool {
	return false
}

func (e *filesEngine) OpenDumpSource(
	ctx context.Context,
	databaseID uuid.UUID,
	logger *slog.Logger,
) (logicalDumpSource, error) {
	logger.InfoContext(ctx, "creating files backup over sftp")

	connectionSettings, err := e.databases.GetFilesConnectionSettings(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	return &filesDumpSource{source: filesengine.NewSource(connectionSettings.Engine), logger: logger}, nil
}

func (e *filesEngine) OpenRestoreTarget(context.Context, restoreTargetSpec) (logicalRestoreSink, error) {
	return nil, ErrRestoreNotSupported
}

// filesDumpSource opens its SFTP session in Dump: the archive is the whole operation.
type filesDumpSource struct {
	source *filesengine.Source
	logger *slog.Logger
}

// GetSizeEstimate knows nothing before the archive; Dump counts the archived bytes exactly.
func (s *filesDumpSource) GetSizeEstimate(context.Context) SizeEstimate {
	return SizeEstimate{RawDbSizeMb: 0, LargestIndexSizesMb: nil}
}

func (s *filesDumpSource) GetTimescaleDBVersion(context.Context) string {
	return ""
}

func (s *filesDumpSource) GetDatabaseVersion() string {
	return ""
}

func (s *filesDumpSource) Dump(ctx context.Context, output io.Writer) (DumpResult, error) {
	archivedBytes, err := s.source.Archive(ctx, s.logger, output)
	if err != nil {
		return getDumpResultUnmeasured(), err
	}

	return DumpResult{RawDbSizeMb: float64(archivedBytes) / bytesInMegabyte}, nil
}

func (s *filesDumpSource) Close() {}
