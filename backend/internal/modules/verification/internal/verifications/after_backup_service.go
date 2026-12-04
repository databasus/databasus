package verifications

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/verification/internal/configs"
)

func (s *Service) scheduleVerificationForCompletedLogicalBackup(
	ctx context.Context,
	databaseID uuid.UUID,
) error {
	logger := s.logger.With(slog.Any("database_id", databaseID))

	config, err := s.configService.GetConfigWithoutAuth(ctx, databaseID)
	if err != nil {
		return fmt.Errorf("load verification config on backup completion: %w", err)
	}

	if !config.IsAutomaticVerificationEnabled ||
		config.ScheduleType != configs.VerificationScheduleAfterBackup {
		return nil
	}

	verification, isFound, err := s.logicalMethod.getAfterBackupVerification(ctx, databaseID)
	if err != nil {
		return fmt.Errorf("load latest completed backup: %w", err)
	}

	if !isFound {
		logger.InfoContext(ctx, "skipping after-backup verification: no verifiable backup yet")
		return nil
	}

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		return s.replaceAutomaticVerification(ctx, verification)
	})
	if err != nil {
		return fmt.Errorf("enqueue after-backup verification: %w", err)
	}

	return nil
}

// scheduleVerificationForCompletedPhysicalBackup runs in the transaction that publishes the backup,
// so the backup does not complete without the verification its config asks for.
func (s *Service) scheduleVerificationForCompletedPhysicalBackup(
	ctx context.Context,
	event backups.PhysicalBackupCompleted,
) error {
	config, err := s.configService.GetConfigWithoutAuth(ctx, event.DatabaseID)
	if err != nil {
		return fmt.Errorf("load verification config on physical backup completion: %w", err)
	}

	if !s.physicalMethod.isVerifiedAfter(config, configs.BackupKind(event.Kind)) {
		return nil
	}

	verification := s.physicalMethod.newPending(event.DatabaseID, VerificationTriggerAfterBackup, PhysicalDetails{})

	if err := s.replaceAutomaticVerification(ctx, verification); err != nil {
		return fmt.Errorf("enqueue after-backup verification of a physical backup: %w", err)
	}

	return nil
}

// replaceAutomaticVerification cancels the database's pending automatic verifications, which the
// new one supersedes, and creates it.
func (s *Service) replaceAutomaticVerification(ctx context.Context, verification *Verification) error {
	if err := s.cancelPendingAutoScheduledVerificationsByDatabaseID(ctx, verification.DatabaseID); err != nil {
		return err
	}

	return s.verificationRepository.Create(ctx, verification)
}

func (s *Service) cancelPendingAutoScheduledVerificationsByDatabaseID(
	ctx context.Context,
	databaseID uuid.UUID,
) error {
	existing, err := s.verificationRepository.GetActiveForDatabase(ctx, databaseID)
	if err != nil {
		return err
	}

	for _, row := range existing {
		if row.Trigger == VerificationTriggerManual {
			continue
		}

		if row.Status == VerificationStatusPending {
			if cancelErr := s.verificationRepository.MarkTerminal(
				ctx,
				TerminalUpdate{VerificationID: row.ID, Status: VerificationStatusCanceled, Fields: map[string]any{
					"fail_message": cancelMessageSupersededByBackup,
				}, FinishedAt: s.clock.Now()},
			); cancelErr != nil {
				return cancelErr
			}
		}
	}

	return nil
}
