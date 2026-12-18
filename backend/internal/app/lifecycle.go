package app

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"databasus-backend/internal/engines/postgresql/internaldb"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/instancebackups"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/verification"
	"databasus-backend/migrations"
)

// Recovery must finish before migrations touch the database.
func OpenServerLifecycle(ctx context.Context, environment *Environment) error {
	deps, err := newStartupDeps(environment)
	if err != nil {
		return err
	}

	if err := instancebackups.OpenServerLifecycle(ctx, deps); err != nil {
		return err
	}

	if deps.IsDesktop {
		return internaldb.EnsureApplicationDatabase(ctx, deps.DatabaseDsn)
	}

	return nil
}

func PublishAcceptedRecovery(
	ctx context.Context,
	environment *Environment,
	isDrained bool,
) error {
	deps, err := newStartupDeps(environment)
	if err != nil {
		return err
	}

	return instancebackups.PublishAcceptedRecovery(ctx, deps, isDrained)
}

func CheckConsoleStartup(environment *Environment) error {
	return instancebackups.CheckConsoleStartup(environment.recoveryJournal, environment.Config.SecretKeyPath)
}

func newStartupDeps(environment *Environment) (instancebackups.StartupDeps, error) {
	bundle, err := database.ReadMigrationBundle(migrations.Files)
	if err != nil {
		return instancebackups.StartupDeps{}, fmt.Errorf("read the migration bundle: %w", err)
	}

	return instancebackups.StartupDeps{
		DatabaseDsn:         environment.Config.DatabaseDsn,
		Journal:             environment.recoveryJournal,
		SecretKeyPath:       environment.Config.SecretKeyPath,
		DataFolder:          environment.Config.DataFolder,
		IsDesktop:           environment.Config.IsDesktop(),
		ClientToolsDir:      environment.ClientToolsDir,
		Release:             environment.Config.AppVersion,
		Bundle:              bundle,
		DumpPath:            environment.Config.RecoveryDumpPath,
		MasterKeyPath:       environment.Config.RecoveryMasterKeyPath,
		NewerSchemaGuidance: olderVersionRefusal,
		Normalizers:         getRecoveredStateNormalizers(),
		Clock:               environment.Clock,
		Logger:              environment.Logging.GetLogger(),
		InspectDisk:         environment.InspectDisk,
	}, nil
}

// getRecoveredStateNormalizers lists every module whose tables hold work or credentials of the lost
// instance, so a recovered snapshot starts with none of it.
func getRecoveredStateNormalizers() []instancebackups.RecoveredStateNormalizer {
	return []instancebackups.RecoveredStateNormalizer{
		func(ctx context.Context, db *gorm.DB, _ time.Time) (int, error) {
			return 0, users.NormalizeRecoveredState(ctx, db)
		},
		func(ctx context.Context, db *gorm.DB, _ time.Time) (int, error) {
			return storages.NormalizeRecoveredState(ctx, db)
		},
		func(ctx context.Context, db *gorm.DB, now time.Time) (int, error) {
			return 0, backups.NormalizeRecoveredState(ctx, db, now)
		},
		func(ctx context.Context, db *gorm.DB, now time.Time) (int, error) {
			return 0, verification.NormalizeRecoveredState(ctx, db, now)
		},
	}
}
