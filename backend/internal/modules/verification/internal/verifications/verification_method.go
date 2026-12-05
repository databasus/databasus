package verifications

import (
	"context"
	"io"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/verification/internal/configs"
)

// verificationMethod is everything that differs between verifying the backups of a logical and of
// a physical database. The registry maps a database type to its method, and no other code of the
// module branches on the database type or the method.
type verificationMethod interface {
	getMethod() VerificationMethod

	getDefaultConfig(databaseID uuid.UUID) configs.Config
	validateConfig(config configs.Config) []apierror.FieldError

	// getScheduledVerifications returns, for each of databases that has something to verify, the
	// pending verification its schedule creates now.
	getScheduledVerifications(ctx context.Context, databases []databases.Database) (map[uuid.UUID]*Verification, error)

	// getManualStart returns what starting target creates, or nil when target names nothing this
	// method verifies.
	getManualStart(ctx context.Context, target ManualTarget) (*manualStart, error)

	// planClaims plans the batch's verifications of this method on the claiming agent. A
	// verification it cannot plan for this agent has no plan; one that can never run gets a failure.
	planClaims(ctx context.Context, batch claimBatch) (claimPlans, error)

	openStream(ctx context.Context, verification *Verification) (io.ReadCloser, error)

	// checkSuccessReport writes what the report adds to the verification and returns the failure a
	// successful report still shows, or nil.
	checkSuccessReport(
		ctx context.Context,
		verification *Verification,
		report *ReportRequest,
	) (*VerificationFailure, error)

	onTerminal(ctx context.Context, verification *Verification, status VerificationStatus)
	getNotificationLines(verification *Verification) []string
}

// ManualTarget is what a manual start names: exactly one of a backup and a WAL segment.
type ManualTarget struct {
	BackupID     *uuid.UUID
	WalSegmentID *uuid.UUID
}

// manualStart is the pending verification a manual start creates. Refusal is the error the start
// answers with once the caller may see the database, such as a backup that is not completed yet.
type manualStart struct {
	Verification *Verification
	Refusal      error
}

type claimBatch struct {
	Verifications  []*Verification
	Databases      map[uuid.UUID]databases.Database
	Capacity       AgentCapacity
	ReservedDiskMb int64
	// CanVerifyPhysicalBackups is what the claiming agent says it can run.
	CanVerifyPhysicalBackups bool
}

type claimPlans struct {
	Plans map[uuid.UUID]claimPlan
	// Failures end verifications without a retry, because what they restore is gone.
	Failures []VerificationFailure
}

// claimPlan is how a verification runs on the claiming agent.
type claimPlan struct {
	DiskBudgetMb int64
	Assignment   VerificationAssignment
	// PhysicalSourceClusterID pins a physical verification to the source cluster its set came from.
	PhysicalSourceClusterID *uuid.UUID
}

type methodRegistry struct {
	methodsByDatabaseType map[databases.Type]verificationMethod
}

func newMethodRegistry(logical, physical verificationMethod) *methodRegistry {
	return &methodRegistry{
		methodsByDatabaseType: map[databases.Type]verificationMethod{
			databases.TypePostgresqlLogical:  logical,
			databases.TypePostgresqlPhysical: physical,
		},
	}
}

// getForDatabase is the method of a database, or false for a database type that is not verified.
func (r *methodRegistry) getForDatabase(databaseType databases.Type) (verificationMethod, bool) {
	method, isFound := r.methodsByDatabaseType[databaseType]

	return method, isFound
}

func (r *methodRegistry) getForVerification(verification *Verification) (verificationMethod, bool) {
	for _, method := range r.methodsByDatabaseType {
		if method.getMethod() == verification.Method {
			return method, true
		}
	}

	return nil, false
}

func (r *methodRegistry) getAll() []verificationMethod {
	return []verificationMethod{
		r.methodsByDatabaseType[databases.TypePostgresqlLogical],
		r.methodsByDatabaseType[databases.TypePostgresqlPhysical],
	}
}
