package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/agent/api"
	"databasus-backend/internal/agent/config"
	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/agent/restore"
	"databasus-backend/internal/agent/verifier"
	"databasus-backend/internal/engines/postgresql/logical/pgrestore"
	"databasus-backend/internal/lib/agentclient"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/backoff"
)

const (
	jobName = "verification_runner"

	claimErrorBackoff         = 5 * time.Second
	idleClaimBackoff          = 15 * time.Second
	maxBackupDownloadAttempts = 5
	streamIdleTimeout         = 60 * time.Second
	maxBackupDownloadBackoff  = 32 * time.Second

	// archive layout inside the per-job container's writable volume.
	inContainerArchiveDir = "/tmp"

	logicalDatabaseType  = "POSTGRES_LOGICAL"
	physicalDatabaseType = "POSTGRES_PHYSICAL"
	// Databasus takes physical backups from PostgreSQL 17, the first major with incremental backups.
	minPhysicalPgMajor = 17
)

type SpawnRequest struct {
	PgMajor            string
	CPUPerJob          int
	RAMMbPerJob        int
	VerificationID     uuid.UUID
	TimescaledbVersion string
	IsPhysical         bool
}

type Runner struct {
	group                   *background.Group
	diskWatchInterval       time.Duration
	serverPollInterval      time.Duration
	backupDownloadBackoffFn func(int) time.Duration
	api                     APIClient
	capacity                config.Capacity
	pool                    *Pool
	spawner                 Spawner
	restorer                Restorer
	verifier                StatsCollector
	heartbeat               Registrar
	isRestoredDatabaseAlive func(ctx context.Context, exec containerexec.Runner, conn dbconn.Conn) bool
	diagnosticSecrets       []string
	verifiedPostgresMajors  []string
	hasRun                  atomic.Bool
	log                     *slog.Logger
}

type Deps struct {
	DiagnosticSecrets []string
	// VerifiedPostgresMajors are the majors this agent release names a restore image for.
	VerifiedPostgresMajors []string
	APIClient              APIClient
	Capacity               config.Capacity
	Pool                   *Pool
	Spawner                Spawner
	Restorer               Restorer
	StatsCollector         StatsCollector
	Heartbeat              Registrar
	Logger                 *slog.Logger
	Group                  *background.Group
}

func NewRunner(deps Deps) *Runner {
	return &Runner{
		diagnosticSecrets:       slices.Clone(deps.DiagnosticSecrets),
		verifiedPostgresMajors:  getNumericallySortedMajors(deps.VerifiedPostgresMajors),
		group:                   deps.Group,
		diskWatchInterval:       3 * time.Second,
		serverPollInterval:      time.Second,
		backupDownloadBackoffFn: backupDownloadBackoff,
		api:                     deps.APIClient,
		capacity:                deps.Capacity,
		pool:                    deps.Pool,
		spawner:                 deps.Spawner,
		restorer:                deps.Restorer,
		verifier:                deps.StatsCollector,
		heartbeat:               deps.Heartbeat,
		isRestoredDatabaseAlive: verifier.IsRestoredDatabaseAlive,
		log:                     deps.Logger,
	}
}

func (r *Runner) Run(ctx context.Context) error {
	if r.hasRun.Swap(true) {
		panic(fmt.Sprintf("%T.Run() called multiple times", r))
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	jobErrors := make(chan error, 1)

	logger := r.log.With(slog.Any("job_id", uuid.New()), slog.Any("job_name", jobName))
	logger.InfoContext(ctx, "runner loop started")

	for ctx.Err() == nil {
		// Gate claiming on local capacity so we never hold a server-claimed
		// job we cannot start immediately.
		if r.pool.IsSaturated() {
			if !sleepOrDone(ctx, 1*time.Second) {
				break
			}

			continue
		}

		capacity := agentclient.AgentCapacity{
			MaxCPU:            r.capacity.MaxCPU,
			MaxRAMMb:          r.capacity.MaxRAMMb,
			MaxDiskGb:         r.capacity.MaxDiskGb,
			MaxConcurrentJobs: r.capacity.MaxConcurrentJobs,
		}

		assignment, err := r.api.ClaimVerification(ctx, capacity)
		if err != nil {
			logger.WarnContext(ctx, "claim failed", slog.Any("error", err))

			if !sleepOrDone(ctx, claimErrorBackoff) {
				break
			}

			continue
		}

		if assignment == nil {
			if !sleepOrDone(ctx, idleClaimBackoff) {
				break
			}

			continue
		}

		r.pool.Go(ctx, r.group, func(ctx context.Context) error {
			err := background.RunRecovering(ctx, func(ctx context.Context) error {
				r.executeJob(ctx, assignment)
				return nil
			})
			if err != nil {
				select {
				case jobErrors <- err:
				default:
				}
				cancel()
			}

			return err
		})
	}

	logger.InfoContext(ctx, "runner loop draining in-flight jobs")
	r.pool.Wait()
	logger.InfoContext(ctx, "runner loop stopped")

	select {
	case err := <-jobErrors:
		return err
	default:
		return nil
	}
}

func (r *Runner) downloadBackupIntoContainer(
	spec verificationJobSpec,
	prepare func() error,
	stage func(context.Context, io.Reader) error,
) error {
	jobCtx, logger := spec.JobContext, spec.Logger
	var lastErr error

	for attempt := 1; attempt <= maxBackupDownloadAttempts; attempt++ {
		if jobCtx.Err() != nil {
			return jobCtx.Err()
		}

		if prepare != nil {
			if err := prepare(); err != nil {
				return err
			}
		}

		err := r.downloadBackupIntoContainerOnce(spec, stage)
		if err == nil || errors.Is(err, errAbortNoReport) {
			return err
		}

		if respErr, isResponseError := errors.AsType[*api.ResponseError](err); isResponseError {
			if respErr.IsGone() {
				logger.InfoContext(jobCtx, "backup stream gone (410); dropping without report")

				return errAbortNoReport
			}

			if !respErr.IsRetryable() {
				return fmt.Errorf("backup stream non-retryable: %w", err)
			}
		}

		lastErr = err
		logger.WarnContext(
			jobCtx,
			"backup stream attempt failed",
			slog.Any("attempt", attempt),
			slog.Any("max_attempts", maxBackupDownloadAttempts),
			slog.Any("error", err),
		)

		if !sleepOrDone(jobCtx, r.backupDownloadBackoffFn(attempt)) {
			return jobCtx.Err()
		}
	}

	return fmt.Errorf("backup stream failed after %d attempts: %w", maxBackupDownloadAttempts, lastErr)
}

func (r *Runner) downloadBackupIntoContainerOnce(
	spec verificationJobSpec,
	stage func(context.Context, io.Reader) error,
) error {
	body, err := r.api.DownloadBackup(spec.JobContext, spec.Assignment.VerificationID)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()

	dlCtx, dlCancel := context.WithCancelCause(spec.JobContext)
	defer dlCancel(nil)

	idleReader := api.NewIdleTimeoutReader(body, streamIdleTimeout, dlCancel)
	defer idleReader.Stop()

	return stage(dlCtx, idleReader)
}

func (r *Runner) reportSuccess(
	ctx context.Context,
	verificationID uuid.UUID,
	restoreResult restore.Result,
	stats verifier.Stats,
	logger *slog.Logger,
) {
	tableStats := make([]agentclient.ReportTableStat, 0, len(stats.TableStats))
	for _, ts := range stats.TableStats {
		tableStats = append(tableStats, agentclient.ReportTableStat{
			SchemaName: ts.SchemaName,
			Name:       ts.Name,
			RowCount:   ts.RowCount,
		})
	}

	req := agentclient.VerificationReport{
		Status:                  agentclient.VerificationReportStatusCOMPLETED,
		PgRestoreExitCode:       &restoreResult.PgRestoreExitCode,
		RestoreDurationMs:       &restoreResult.DurationMs,
		DBSizeBytesAfterRestore: &stats.DBSizeBytes,
		TableCount:              &stats.TableCount,
		SchemaCount:             &stats.SchemaCount,
		TableStats:              tableStats,
	}

	r.sendReport(ctx, verificationID, req, logger)
}

// reportDiskLimitExceeded posts the terminal disk-budget verdict. FailureKind
// makes the backend classify it DISK_LIMIT_EXCEEDED (terminal) instead of the
// retryable nil-exit-code path: the budget is server-computed, so retrying the
// same job against the same budget would fail identically.
func (r *Runner) reportDiskLimitExceeded(
	ctx context.Context,
	verificationID uuid.UUID,
	failMessage string,
	logger *slog.Logger,
) {
	if r.shouldSkipFailedReport(ctx, verificationID, logger) {
		return
	}

	message := failMessage
	diagnostic := pgrestore.GetFailureDiagnostic(
		pgrestore.FailureDiagnosticSpec{Output: failMessage, Secrets: r.diagnosticSecrets, IsTruncated: false},
	)
	report := agentclient.VerificationReport{
		Status:      agentclient.VerificationReportStatusFAILED,
		FailMessage: &message,
	}
	if diagnostic != nil {
		report.FailureDiagnostic = &agentclient.VerificationFailureDiagnostic{
			Output:      diagnostic.Output,
			IsTruncated: diagnostic.IsTruncated,
		}
	}
	kind := "DISK_LIMIT_EXCEEDED"
	report.FailureKind = &kind

	r.sendReport(ctx, verificationID, report, logger)
}

// shouldSkipFailedReport is the abort/report-race guard (the only agent-side
// lever with a frozen FAILED path): never POST FAILED for an aborted/cancelled
// ID — a spurious FAILED would flip CANCELED→FAILED or resurrect a cancelled
// row.
func (r *Runner) shouldSkipFailedReport(
	ctx context.Context, verificationID uuid.UUID, logger *slog.Logger,
) bool {
	if ctx.Err() != nil || r.heartbeat.IsAborted(verificationID) {
		logger.InfoContext(ctx, "skipping FAILED report: verification aborted/cancelled")

		return true
	}

	return false
}

func (r *Runner) sendReport(
	ctx context.Context,
	verificationID uuid.UUID,
	req agentclient.VerificationReport,
	logger *slog.Logger,
) {
	req = sanitizeFailureReport(req, r.diagnosticSecrets)

	err := r.api.Report(ctx, verificationID, req)
	if err == nil {
		logger.InfoContext(ctx, "report accepted", slog.Any("status", req.Status))

		return
	}

	switch {
	case errors.Is(err, api.ErrReportGone):
		logger.InfoContext(ctx, "report dropped: verification no longer owned by this agent (410)")
	case errors.Is(err, api.ErrReportBudgetExhausted):
		logger.WarnContext(ctx, "report abandoned: retry budget exhausted; backend will reclaim on next heartbeat")
	default:
		logger.WarnContext(ctx, "report failed", slog.Any("error", err))
	}
}

func (r *Runner) getPgMajor(db agentclient.AssignedDatabase) (string, error) {
	pgMajor, err := getAssignedPgMajor(db)
	if err != nil {
		return "", err
	}

	if !slices.Contains(r.verifiedPostgresMajors, pgMajor) {
		return "", &unverifiedPostgresMajorError{major: pgMajor, verifiedMajors: r.verifiedPostgresMajors}
	}

	return pgMajor, nil
}

func getAssignedPgMajor(db agentclient.AssignedDatabase) (string, error) {
	switch db.Type {
	case logicalDatabaseType:
		if db.PostgresqlLogical == nil || db.PostgresqlLogical.Version == "" {
			return "", errors.New("assignment missing postgresql version")
		}

		return db.PostgresqlLogical.Version, nil
	case physicalDatabaseType:
		if db.PostgresqlPhysical == nil || db.PostgresqlPhysical.Version == "" {
			return "", errors.New("assignment missing postgresql version")
		}

		pgMajor := db.PostgresqlPhysical.Version
		if major, err := strconv.Atoi(pgMajor); err != nil || major < minPhysicalPgMajor {
			return "", fmt.Errorf(
				"physical backups of PostgreSQL %s cannot be verified; physical verification starts at PostgreSQL %d",
				pgMajor, minPhysicalPgMajor,
			)
		}

		return pgMajor, nil
	default:
		return "", fmt.Errorf("unsupported database type %q", db.Type)
	}
}

func getNumericallySortedMajors(majors []string) []string {
	sortedMajors := slices.Clone(majors)
	slices.SortFunc(sortedMajors, func(firstMajor, secondMajor string) int {
		firstNumber, _ := strconv.Atoi(firstMajor)
		secondNumber, _ := strconv.Atoi(secondMajor)

		return firstNumber - secondNumber
	})

	return sortedMajors
}

func backupDownloadBackoff(attempt int) time.Duration {
	return backoff.Exponential{First: 2 * time.Second, Max: maxBackupDownloadBackoff}.GetDelay(attempt)
}

func sleepOrDone(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
