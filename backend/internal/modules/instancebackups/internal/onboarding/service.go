package onboarding

import (
	"context"
	"slices"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/instancebackups/internal/keyexport"
	"databasus-backend/internal/modules/users"
)

type Deps struct {
	Repositories Repositories
	Transactor   *database.Transactor
	Clock        clock.Source
	Users        users.Module
	KeyExport    *keyexport.Service
}

type Service struct {
	completions *stepCompletionRepository
	transactor  *database.Transactor
	clock       clock.Source
	users       users.Module
	keyExport   *keyexport.Service
}

func NewService(deps Deps) *Service {
	return &Service{
		completions: deps.Repositories.completions,
		transactor:  deps.Transactor,
		clock:       deps.Clock,
		users:       deps.Users,
		keyExport:   deps.KeyExport,
	}
}

func (s *Service) OnDatabaseCreated(ctx context.Context) error {
	return s.completions.insertIfMissing(ctx, StepSetupChoice, s.clock.Now())
}

func (s *Service) GetPendingSteps(ctx context.Context) ([]Step, error) {
	completedSteps, err := s.completions.listCompletedSteps(ctx)
	if err != nil {
		return nil, err
	}

	isKeyAcknowledged, err := s.keyExport.IsAcknowledged(ctx)
	if err != nil {
		return nil, err
	}

	pendingSteps := []Step{}
	for _, step := range getOrderedSteps() {
		isCompleted := slices.Contains(completedSteps, step)
		if step == StepMasterKey {
			isCompleted = isKeyAcknowledged
		}

		if !isCompleted {
			pendingSteps = append(pendingSteps, step)
		}
	}

	return pendingSteps, nil
}

func (s *Service) CompleteStep(ctx context.Context, actor users.Actor, step Step, isCompleted bool) error {
	if _, err := s.users.RequireRootAdmin(ctx, actor); err != nil {
		return err
	}

	if !isCompleted {
		return ErrCompletionNotRequested
	}

	return s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		if err := s.completions.lockChanges(txCtx); err != nil {
			return err
		}

		pendingSteps, err := s.GetPendingSteps(txCtx)
		if err != nil {
			return err
		}

		stepIndex := slices.Index(pendingSteps, step)
		if stepIndex < 0 {
			return nil
		}

		if stepIndex > 0 {
			return ErrStepOutOfOrder
		}

		switch step {
		case StepMasterKey:
			return s.keyExport.AcknowledgeCurrentKey(txCtx, actor)
		case StepLanguage, StepSetupChoice, StepServerLoss, StepCloudLoss:
			return s.completions.insertIfMissing(txCtx, step, s.clock.Now())
		}

		return nil
	})
}
