package pipeline

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"

	mongodb_engine "databasus-backend/internal/engines/mongodb"
	"databasus-backend/internal/modules/databases"
)

type mongodbEngine struct {
	databases      sourceDatabases
	clientToolsDir string
}

func (e *mongodbEngine) GetStoredCompression() storedCompression {
	return getStoredCompressionNone()
}

func (e *mongodbEngine) GetFileExtension() string {
	return ".archive"
}

func (e *mongodbEngine) IsDecompressedOnDownload() bool {
	return false
}

func (e *mongodbEngine) OpenDumpSource(
	ctx context.Context,
	databaseID uuid.UUID,
	logger *slog.Logger,
) (logicalDumpSource, error) {
	logger.InfoContext(ctx, "creating mongodb backup via mongodump")

	connectionSettings, err := e.databases.GetMongodbConnectionSettings(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	dumpSource, err := openMongodbDumpSource(
		ctx,
		connectionSettings,
		mongodb_engine.ClientTools{Root: e.clientToolsDir},
		logger,
	)
	if err != nil {
		return nil, err
	}

	err = recordVersionChange(ctx, e.databases, databases.DetectedVersionChange{
		DatabaseID:      databaseID,
		RecordedVersion: string(connectionSettings.Version),
		DetectedVersion: dumpSource.GetDatabaseVersion(),
	}, logger)
	if err != nil {
		dumpSource.Close()

		return nil, err
	}

	return dumpSource, nil
}

func (e *mongodbEngine) OpenRestoreTarget(ctx context.Context, spec restoreTargetSpec) (logicalRestoreSink, error) {
	target, isOfEngine := spec.target.(MongodbRestoreTarget)
	if !isOfEngine {
		return nil, ErrTargetOfAnotherEngine
	}

	sourceSettings, err := e.databases.GetMongodbConnectionSettings(ctx, spec.sourceDatabaseID)
	if err != nil {
		return nil, err
	}

	tunnel, err := mongodb_engine.NewSource(target.Settings).OpenTunnel(ctx, spec.logger)
	if err != nil {
		return nil, &TargetConnectionError{Err: err}
	}

	detectCtx, cancelDetect := context.WithTimeout(ctx, targetVersionDetectionTimeout)
	defer cancelDetect()

	targetVersion, err := tunnel.GetSource().DetectVersion(detectCtx, spec.logger)
	if err != nil {
		tunnel.Close()

		return nil, &TargetConnectionError{Err: err}
	}

	backupVersion := mongodb_engine.Version(spec.backupVersion)

	isDowngrade, err := mongodb_engine.IsBackupVersionHigherThanRestoreVersion(backupVersion, targetVersion)
	if err != nil {
		tunnel.Close()

		return nil, err
	}

	if isDowngrade {
		tunnel.Close()

		return nil, fmt.Errorf("%w: the backup is of MongoDB %s and the target runs MongoDB %s",
			ErrTargetVersionTooOld, backupVersion, targetVersion)
	}

	return &mongodbRestoreSink{
		tunnel: tunnel,
		spec: mongodb_engine.RestoreSpec{
			ClientTools:        mongodb_engine.ClientTools{Root: e.clientToolsDir},
			SourceDatabaseName: sourceSettings.Engine.Database,
			InsertionWorkers:   target.CPUCount,
			Logger:             spec.logger,
		},
	}, nil
}

type mongodbDumpSource struct {
	tunnel *mongodb_engine.Tunnel
	// version picks no client, because one mongodump serves every version; the backup keeps it.
	version mongodb_engine.Version
	spec    mongodb_engine.DumpSpec
	logger  *slog.Logger
}

func openMongodbDumpSource(
	ctx context.Context,
	connectionSettings databases.MongodbConnectionSettings,
	clientTools mongodb_engine.ClientTools,
	logger *slog.Logger,
) (*mongodbDumpSource, error) {
	tunnel, err := mongodb_engine.NewSource(connectionSettings.Engine).OpenTunnel(ctx, logger)
	if err != nil {
		return nil, err
	}

	// The dump follows the version the server reports now rather than the recorded one, so a server
	// upgraded or downgraded since the database was saved gets the client designated for it. A
	// version the product does not serve fails the backup with the connection test's reason.
	detectedVersion, err := tunnel.GetSource().DetectVersion(ctx, logger)
	if err != nil {
		tunnel.Close()

		return nil, err
	}

	return &mongodbDumpSource{
		tunnel:  tunnel,
		version: detectedVersion,
		spec: mongodb_engine.DumpSpec{
			ClientTools:         clientTools,
			ExcludeCollections:  connectionSettings.ExcludeCollections,
			ParallelCollections: connectionSettings.CPUCount,
			Logger:              logger,
		},
		logger: logger,
	}, nil
}

func (s *mongodbDumpSource) GetSizeEstimate(ctx context.Context) SizeEstimate {
	rawSizeMb, err := s.tunnel.GetSource().GetRawSizeMb(ctx, s.logger)
	if err != nil {
		s.logger.WarnContext(ctx, "failed to fetch raw db size before backup", slog.Any("error", err))

		return SizeEstimate{RawDbSizeMb: 0, LargestIndexSizesMb: nil}
	}

	return SizeEstimate{RawDbSizeMb: rawSizeMb, LargestIndexSizesMb: nil}
}

func (s *mongodbDumpSource) GetTimescaleDBVersion(context.Context) string {
	return ""
}

func (s *mongodbDumpSource) GetDatabaseVersion() string {
	return string(s.version)
}

func (s *mongodbDumpSource) Dump(ctx context.Context, output io.Writer) (DumpResult, error) {
	return getDumpResultUnmeasured(), s.tunnel.GetSource().Dump(ctx, s.spec, output)
}

func (s *mongodbDumpSource) Close() {
	s.tunnel.Close()
}

type mongodbRestoreSink struct {
	tunnel *mongodb_engine.Tunnel
	spec   mongodb_engine.RestoreSpec
}

func (s *mongodbRestoreSink) IsArchiveFileNeeded() bool {
	return false
}

func (s *mongodbRestoreSink) Restore(ctx context.Context, input io.Reader) error {
	return s.tunnel.GetSource().Restore(ctx, s.spec, input)
}

func (s *mongodbRestoreSink) Close() {
	s.tunnel.Close()
}
