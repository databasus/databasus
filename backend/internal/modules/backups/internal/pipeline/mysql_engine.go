package pipeline

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"

	mysql_engine "databasus-backend/internal/engines/mysql"
	"databasus-backend/internal/modules/databases"
)

type mysqlEngine struct {
	privateTempDir string
	databases      sourceDatabases
	clientToolsDir string
}

func (e *mysqlEngine) GetStoredCompression() storedCompression {
	return newZstdStoredCompression(mysql_engine.StoredZstdCompressionLevel)
}

func (e *mysqlEngine) GetFileExtension() string {
	return ".sql.zst"
}

func (e *mysqlEngine) IsDecompressedOnDownload() bool {
	return false
}

func (e *mysqlEngine) OpenDumpSource(
	ctx context.Context,
	databaseID uuid.UUID,
	logger *slog.Logger,
) (logicalDumpSource, error) {
	logger.InfoContext(ctx, "creating mysql backup via mysqldump")

	connectionSettings, err := e.databases.GetMysqlConnectionSettings(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	dumpSource, err := openMysqlDumpSource(
		ctx,
		connectionSettings,
		mysql_engine.ClientTools{Root: e.clientToolsDir},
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

func (e *mysqlEngine) OpenRestoreTarget(ctx context.Context, spec restoreTargetSpec) (logicalRestoreSink, error) {
	target, isOfEngine := spec.target.(MysqlRestoreTarget)
	if !isOfEngine {
		return nil, ErrTargetOfAnotherEngine
	}

	err := target.Settings.Validate()
	if err != nil {
		return nil, toInvalidTargetSettingError(err)
	}

	sourceSettings, err := e.databases.GetMysqlConnectionSettings(ctx, spec.sourceDatabaseID)
	if err != nil {
		return nil, err
	}

	clientTools := mysql_engine.ClientTools{Root: e.clientToolsDir}

	target.Settings.PrivateTempDir = e.privateTempDir
	tunnel, err := mysql_engine.NewSource(target.Settings, clientTools).OpenTunnel(ctx, spec.logger)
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

	backupVersion := mysql_engine.Version(spec.backupVersion)

	isDowngrade, err := mysql_engine.IsBackupVersionHigherThanRestoreVersion(backupVersion, targetVersion)
	if err != nil {
		tunnel.Close()

		return nil, err
	}

	if isDowngrade {
		tunnel.Close()

		return nil, fmt.Errorf("%w: the backup is of MySQL %s and the target runs MySQL %s",
			ErrTargetVersionTooOld, backupVersion, targetVersion)
	}

	return &mysqlRestoreSink{
		tunnel: tunnel,
		spec: mysql_engine.RestoreSpec{
			Version:            targetVersion,
			SourceDatabaseName: sourceSettings.Engine.Database,
			Logger:             spec.logger,
		},
	}, nil
}

type mysqlDumpSource struct {
	tunnel *mysql_engine.Tunnel
	spec   mysql_engine.DumpSpec
	logger *slog.Logger
}

func openMysqlDumpSource(
	ctx context.Context,
	connectionSettings databases.MysqlConnectionSettings,
	clientTools mysql_engine.ClientTools,
	logger *slog.Logger,
) (*mysqlDumpSource, error) {
	tunnel, err := mysql_engine.NewSource(connectionSettings.Engine, clientTools).OpenTunnel(ctx, logger)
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

	return &mysqlDumpSource{
		tunnel: tunnel,
		spec: mysql_engine.DumpSpec{
			Version:        detectedVersion,
			TableSelection: connectionSettings.TableSelection,
			Privileges:     connectionSettings.Privileges,
			Logger:         logger,
		},
		logger: logger,
	}, nil
}

func (s *mysqlDumpSource) GetSizeEstimate(ctx context.Context) SizeEstimate {
	rawSizeMb, err := s.tunnel.GetSource().GetRawSizeMb(ctx, s.logger, s.spec.Version, s.spec.TableSelection)
	if err != nil {
		s.logger.WarnContext(ctx, "failed to fetch raw db size before backup", slog.Any("error", err))

		return SizeEstimate{RawDbSizeMb: 0, LargestIndexSizesMb: nil}
	}

	return SizeEstimate{RawDbSizeMb: rawSizeMb, LargestIndexSizesMb: nil}
}

func (s *mysqlDumpSource) GetTimescaleDBVersion(context.Context) string {
	return ""
}

func (s *mysqlDumpSource) GetDatabaseVersion() string {
	return string(s.spec.Version)
}

func (s *mysqlDumpSource) Dump(ctx context.Context, output io.Writer) (DumpResult, error) {
	return getDumpResultUnmeasured(), s.tunnel.GetSource().Dump(ctx, s.spec, output)
}

func (s *mysqlDumpSource) Close() {
	s.tunnel.Close()
}

type mysqlRestoreSink struct {
	tunnel *mysql_engine.Tunnel
	spec   mysql_engine.RestoreSpec
}

func (s *mysqlRestoreSink) IsArchiveFileNeeded() bool {
	return false
}

func (s *mysqlRestoreSink) Restore(ctx context.Context, input io.Reader) error {
	return s.tunnel.GetSource().Restore(ctx, s.spec, input)
}

func (s *mysqlRestoreSink) Close() {
	s.tunnel.Close()
}
