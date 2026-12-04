package verifications

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/verification/internal/agents"
)

func (s *Service) GetBackupFile(
	ctx context.Context,
	agent *agents.Agent,
	verificationID uuid.UUID,
) (io.ReadCloser, error) {
	verification, isFound, err := s.verificationRepository.GetVerification(ctx, verificationID)
	if err != nil {
		return nil, err
	}

	if !isFound || verification.Status != VerificationStatusRunning || verification.AgentID == nil ||
		*verification.AgentID != agent.ID {
		return nil, ErrVerificationGone
	}

	method, isFound := s.methods.getForVerification(verification)
	if !isFound {
		return nil, ErrVerificationGone
	}

	stream, err := method.openStream(ctx, verification)

	if goneError, isGone := errors.AsType[*restoreSetGoneError](err); isGone {
		if failErr := s.RequeueOrFail(
			ctx,
			goneError.Failure,
		); failErr != nil &&
			!errors.Is(failErr, ErrVerificationGone) {
			return nil, failErr
		}

		return nil, ErrVerificationGone
	}

	return stream, err
}

func (s *Service) SubmitReport(ctx context.Context, agent *agents.Agent, id uuid.UUID, report *ReportRequest) error {
	if report.Status != VerificationStatusCompleted && report.Status != VerificationStatusFailed {
		return apierror.NewInvalidFieldsProblem(
			[]apierror.FieldError{{Field: "status", Detail: "must be COMPLETED or FAILED"}},
		)
	}
	for _, table := range report.TableStats {
		if table.SchemaName == "" || table.Name == "" {
			return apierror.NewInvalidFieldsProblem(
				[]apierror.FieldError{{Field: "tableStats", Detail: "schemaName and name are required"}},
			)
		}
	}
	if err := report.validateAndSanitizeFailure(); err != nil {
		return err
	}

	err := s.transactor.Transaction(
		ctx,
		func(ctx context.Context) error { return s.submitReport(ctx, agent, id, report) },
	)
	if err != nil && !errors.Is(err, ErrVerificationGone) {
		//nolint:errorlint // The agent contract must not expose another module's Problem code.
		return fmt.Errorf("submit verification report: %v", err)
	}
	return err
}

func (s *Service) submitReport(
	ctx context.Context,
	agent *agents.Agent,
	verificationID uuid.UUID,
	req *ReportRequest,
) error {
	verification, isFound, err := s.verificationRepository.LockVerification(ctx, verificationID)
	if err != nil {
		return err
	}

	if !isFound || verification.Status != VerificationStatusRunning || verification.AgentID == nil ||
		*verification.AgentID != agent.ID {
		return ErrVerificationGone
	}

	if req.Status == VerificationStatusFailed {
		return s.requeueOrFail(
			ctx,
			VerificationFailure{
				Verification: verification,
				Reason:       classifyAgentReport(req),
				Message:      req.FailMessage,
				Diagnostic:   req.FailureDiagnostic,
			},
		)
	}

	method, isFound := s.methods.getForVerification(verification)
	if !isFound {
		return ErrVerificationGone
	}

	failure, err := method.checkSuccessReport(ctx, verification, req)
	if err != nil {
		return err
	}

	if failure != nil {
		return s.requeueOrFail(ctx, *failure)
	}

	if err := s.verificationRepository.WriteSuccessReport(
		ctx,
		SuccessReport{VerificationID: verificationID, AgentID: agent.ID, Report: req, FinishedAt: s.clock.Now()},
	); err != nil {
		return err
	}

	return database.AfterCommit(ctx, func(ctx context.Context) {
		s.onTerminal(ctx, verification, VerificationStatusCompleted)
		s.notifyTerminal(ctx, verification, VerificationStatusCompleted, nil)
	})
}
