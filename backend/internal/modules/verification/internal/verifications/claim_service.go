package verifications

import (
	"context"
	"fmt"
	"maps"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/verification/internal/agents"
)

func (s *Service) ClaimVerification(
	ctx context.Context,
	agent *agents.Agent,
	claim ClaimRequest,
) (*VerificationAssignment, error) {
	capacity := claim.Capacity
	if capacity.MaxCPU < 0 || capacity.MaxRAMMb < 0 || capacity.MaxDiskGb < 0 || capacity.MaxConcurrentJobs < 0 {
		return nil, apierror.NewInvalidFieldsProblem(
			[]apierror.FieldError{{Field: "capacity", Detail: "must be nonnegative"}},
		)
	}

	assignment, err := s.claimVerification(ctx, agent.ID, claim)
	if err != nil {
		//nolint:errorlint // The agent contract must not expose another module's Problem code.
		return nil, fmt.Errorf("claim verification: %v", err)
	}
	return assignment, nil
}

func (s *Service) claimVerification(
	ctx context.Context,
	agentID uuid.UUID,
	claim ClaimRequest,
) (*VerificationAssignment, error) {
	var assignment *VerificationAssignment
	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		// SKIP LOCKED separates candidates but two claims could still spend the same free disk.
		agent, isActive, err := s.agents.LockForClaim(ctx, agentID)
		if err != nil {
			return err
		}

		if !isActive || !hasFreshAcceptedHeartbeat(&agent, s.clock.Now()) {
			return nil
		}

		reservedDiskMb, err := s.verificationRepository.GetRunningReservedDiskMb(ctx, agent.ID)
		if err != nil {
			return err
		}

		capacityMb := int64(claim.Capacity.MaxDiskGb) * 1024
		freeDiskMb := capacityMb - reservedDiskMb
		diskShareMb := capacityMb / int64(max(1, claim.Capacity.MaxConcurrentJobs))

		pending, err := s.verificationRepository.LockOldestPendingTop100(ctx)
		if err != nil {
			return err
		}

		plans, err := s.planClaims(ctx, pending, claimBatch{
			Verifications:            nil,
			Databases:                nil,
			Capacity:                 claim.Capacity,
			FreeDiskMb:               freeDiskMb,
			CanVerifyPhysicalBackups: claim.CanVerifyPhysicalBackups,
		})
		if err != nil {
			return err
		}

		for _, failure := range plans.Failures {
			if err := s.requeueOrFail(ctx, failure); err != nil {
				return err
			}
		}

		for _, verification := range pending {
			plan, isPlanned := plans.Plans[verification.ID]
			if !isPlanned {
				continue
			}

			budgetMb := min(freeDiskMb, max(plan.DiskEstimateMb, diskShareMb))
			plan.Assignment.MaxContainerDiskMb = float64(budgetMb)

			if err := s.verificationRepository.UpdateClaim(
				ctx,
				ClaimUpdate{
					VerificationID: verification.ID,
					AgentID:        agent.ID,
					StartedAt:      s.clock.Now(),
					ReservedDiskMb: budgetMb,
				},
			); err != nil {
				return err
			}

			if plan.PhysicalSourceClusterID != nil {
				if err := s.verificationRepository.WritePhysicalSourceCluster(
					ctx,
					verification.ID,
					*plan.PhysicalSourceClusterID,
				); err != nil {
					return err
				}
			}

			assignment = &plan.Assignment
			return nil
		}

		return nil
	})
	return assignment, err
}

// planClaims plans every pending verification through its method. The caller takes the oldest
// planned one, so the queue keeps its order across methods.
func (s *Service) planClaims(
	ctx context.Context,
	pending []*Verification,
	batchTemplate claimBatch,
) (claimPlans, error) {
	databaseIDs := make([]uuid.UUID, len(pending))
	for index, verification := range pending {
		databaseIDs[index] = verification.DatabaseID
	}

	foundDatabases, err := s.databases.GetDatabases(ctx, databaseIDs)
	if err != nil {
		return claimPlans{}, err
	}

	databasesByID := make(map[uuid.UUID]databases.Database, len(foundDatabases))
	for _, database := range foundDatabases {
		databasesByID[database.ID] = database
	}

	pendingByMethod := map[verificationMethod][]*Verification{}
	for _, verification := range pending {
		method, isFound := s.methods.getForVerification(verification)
		if !isFound {
			continue
		}

		pendingByMethod[method] = append(pendingByMethod[method], verification)
	}

	plans := claimPlans{Plans: map[uuid.UUID]claimPlan{}, Failures: nil}
	for method, methodPending := range pendingByMethod {
		batch := batchTemplate
		batch.Verifications = methodPending
		batch.Databases = databasesByID

		methodPlans, err := method.planClaims(ctx, batch)
		if err != nil {
			return claimPlans{}, err
		}

		maps.Copy(plans.Plans, methodPlans.Plans)
		plans.Failures = append(plans.Failures, methodPlans.Failures...)
	}

	return plans, nil
}
