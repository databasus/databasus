package backuping

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

func executeBackup(ctx context.Context, spec backupExecutionSpec) (executionResult Result) {
	defer func() {
		if executionResult.CompletedAt.IsZero() {
			executionResult.CompletedAt = spec.Clock.Now()
		}
	}()
	start := spec.Clock.Now()
	executionStartedAt := spec.ExecutionClock.Now()

	credentialSpec := spec.SourceDB.Engine.GetCredentialSpec()
	credentialSpec.PrivateTempDir = spec.PrivateTempDir
	creds, err := pgshared.WriteCredentialFilesToTempDir(
		credentialSpec,
		spec.SourceDB.Engine.Password,
	)
	if err != nil {
		return errorResult(catalog.BackupErrorPgBasebackupFailed, "write credentials", err)
	}
	defer creds.Remove()

	strategy := newBackupStrategy(spec)
	preparation, refusal, canProceed := strategy.prepare(ctx, spec)
	if !canProceed {
		return refusal
	}

	if preparation.Cleanup != nil {
		defer preparation.Cleanup()
	}

	label := buildBackupLabel(spec.DatabaseName, spec.Backup.ID, start, strategy.labelKind)
	mintAndSaveAttemptName := func() (string, error) {
		attemptName := buildObjectName(backupObjectName{
			DatabaseID: spec.SourceDB.DatabaseID, Label: label, AttemptID: uuid.New(),
		})
		spec.AttemptCopy.FileName = attemptName
		spec.AttemptCopy.ManifestFileName = attemptName + catalog.ManifestSuffix

		if err := spec.Transactor.Transaction(context.WithoutCancel(ctx), func(ctx context.Context) error {
			if err := spec.Publication.Validate(ctx); err != nil {
				return err
			}
			return spec.Copies.Backups.UpdateAttemptFileNames(ctx, spec.AttemptCopy)
		}); err != nil {
			return "", fmt.Errorf("persist the attempt's file names at upload-start: %w", err)
		}

		return attemptName, nil
	}

	var result Result
	isSlotLost, slotErr := WithBackupSlot(ctx, spec.SourceDB, spec.Logger, func() error {
		defer func() {
			if result.CompletedAt.IsZero() {
				result.CompletedAt = spec.Clock.Now()
			}
		}()

		streamResult, err := streamWithCodecFallback(ctx, streamAttemptSpec{
			Common: spec.CommonBackupSpec, BackupID: spec.Backup.ID, Creds: creds,
			Label: label, SystemID: spec.SourceDB.GetSystemIdentifierUint64(),
			IncrementalManifestPath: preparation.ManifestPath,
			Classify:                strategy.classify(preparation), MintAndSaveAttemptName: mintAndSaveAttemptName,
		})
		if errors.Is(err, config.ErrStaleStoragePublication) {
			result = Result{IsSuperseded: true}
			return nil
		}

		if err != nil {
			result = errorResult(catalog.BackupErrorPgBasebackupFailed, strategy.streamOperation, err)
			return nil
		}

		if streamResult.Status != catalog.BackupStatusCompleted {
			result = strategy.recheckFailure(ctx, preparation, streamResult)
			return nil
		}

		if strategy.validate != nil {
			streamResult = strategy.validate(ctx, streamResult)
			if streamResult.Status != catalog.BackupStatusCompleted {
				result = streamResult
				return nil
			}
		}

		streamResult.BackupDurationMs = spec.ExecutionClock.Now().Sub(executionStartedAt).Milliseconds()
		streamResult.CompletedAt = spec.Clock.Now()
		result = streamResult

		return nil
	})
	if slotErr != nil {
		return errorResult(catalog.BackupErrorNetworkFailure, "per-backup slot lifecycle", slotErr)
	}

	if isSlotLost && result.Status == catalog.BackupStatusError {
		result.ErrorMessage = fmt.Sprintf("%v: %s", errBackupSlotLost, result.ErrorMessage)
	}

	return result
}
