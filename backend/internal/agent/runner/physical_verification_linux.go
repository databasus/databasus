package runner

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"databasus-backend/internal/agent/physicalrestore"
	"databasus-backend/internal/agent/restore"
	"databasus-backend/internal/engines/postgresql/logical/pgrestore"
	"databasus-backend/internal/lib/agentclient"
)

const (
	// A failure of the restored cluster has no exit code of its own, while the server rejects the
	// backup only for a report that carries one.
	clusterFailureExitCode = 1

	minSharedBuffersMb = 16
)

// physicalBackupFailure is a failure the backup set itself caused: the report carries an exit
// code, so the server fails the verification instead of retrying it.
type physicalBackupFailure struct {
	exitCode int
	message  string
	output   string
}

// verifyPhysicalSet restores the downloaded set with the recovery script, starts the cluster under
// the agent's settings, waits for its recovery to end and reports what the cluster holds.
func (r *Runner) verifyPhysicalSet(ctx context.Context, spec verificationRestoreSpec) {
	assigned := spec.Assignment.Database.PostgresqlPhysical
	cluster := physicalrestore.NewCluster(spec.Container, assigned.Version)
	restoreStartedAt := time.Now()

	if !r.runRecoveryScript(ctx, spec, restoreStartedAt) {
		return
	}

	if !r.startRestoredCluster(ctx, spec, cluster, restoreStartedAt) {
		return
	}

	restoreDurationMs := time.Since(restoreStartedAt).Milliseconds()

	summary, err := cluster.Summarize(spec.JobContext, assigned.Username, spec.Logger)
	if err != nil {
		r.reportClusterSummaryFailure(ctx, spec, err, restoreDurationMs)

		return
	}

	checksumsStatus, isChecked := r.checkStoppedClusterChecksums(ctx, spec, cluster, restoreDurationMs)
	if !isChecked {
		return
	}

	if spec.ReportIfDiskLimitHit() {
		return
	}

	r.reportPhysicalSuccess(ctx, spec, physicalSuccess{
		summary:           summary,
		checksumsStatus:   checksumsStatus,
		restoreDurationMs: restoreDurationMs,
	})
}

func (r *Runner) runRecoveryScript(ctx context.Context, spec verificationRestoreSpec, startedAt time.Time) bool {
	if err := physicalrestore.StageScript(spec.JobContext, spec.Container); err != nil {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return false
	}

	scriptResult, err := physicalrestore.RunScript(spec.JobContext, spec.Container, physicalrestore.ScriptSpec{
		BundlePath: spec.ArchivePath,
		TargetTime: spec.Assignment.TargetTime,
	})
	if err != nil {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return false
	}

	if scriptResult.ExitCode == 0 {
		return true
	}

	output := scriptResult.Stdout + "\n" + scriptResult.Stderr
	if r.isPhysicalFailureReported(ctx, spec, output) {
		return false
	}

	r.reportPhysicalBackupFailure(ctx, spec, physicalBackupFailure{
		exitCode: scriptResult.ExitCode,
		message:  "recovery script failed: " + scriptResult.GetErrorLine(),
		output:   output,
	}, time.Since(startedAt).Milliseconds())

	return false
}

func (r *Runner) startRestoredCluster(
	ctx context.Context,
	spec verificationRestoreSpec,
	cluster *physicalrestore.Cluster,
	startedAt time.Time,
) bool {
	if err := cluster.WriteAccessFiles(spec.JobContext); err != nil {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return false
	}

	err := cluster.Start(spec.JobContext, getSharedBuffersMb(r.capacity.RAMMbPerJob))
	if err == nil {
		err = cluster.WaitForRecoveryEnd(spec.JobContext, r.serverPollInterval)
	}

	if err == nil {
		return true
	}

	var commandErr *physicalrestore.CommandError
	isStartRefused := errors.As(err, &commandErr)
	if !isStartRefused && !errors.Is(err, physicalrestore.ErrServerExited) {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return false
	}

	serverLogTail := cluster.GetServerLogTail(spec.JobContext)
	if r.isPhysicalFailureReported(ctx, spec, serverLogTail) {
		return false
	}

	failure := physicalBackupFailure{
		exitCode: clusterFailureExitCode,
		message:  physicalrestore.ErrServerExited.Error(),
		output:   serverLogTail,
	}
	if isStartRefused {
		failure = physicalBackupFailure{
			exitCode: commandErr.ExitCode,
			message:  "the restored server did not start: " + commandErr.Output,
			output:   commandErr.Output + "\n" + serverLogTail,
		}
	}

	r.reportPhysicalBackupFailure(ctx, spec, failure, time.Since(startedAt).Milliseconds())

	return false
}

func (r *Runner) reportClusterSummaryFailure(
	ctx context.Context,
	spec verificationRestoreSpec,
	err error,
	restoreDurationMs int64,
) {
	var databaseErr *physicalrestore.DatabaseError

	switch {
	case errors.As(err, &databaseErr):
		if r.isPhysicalFailureReported(ctx, spec, databaseErr.Error()) {
			return
		}

		r.reportPhysicalBackupFailure(ctx, spec, physicalBackupFailure{
			exitCode: clusterFailureExitCode,
			message: fmt.Sprintf(
				"the restored cluster refused database %q: %v",
				databaseErr.Database,
				databaseErr.Err,
			),
			output: databaseErr.Error(),
		}, restoreDurationMs)
	case errors.Is(err, physicalrestore.ErrStillInRecovery):
		if r.isPhysicalFailureReported(ctx, spec, "") {
			return
		}

		r.reportPhysicalBackupFailure(ctx, spec, physicalBackupFailure{
			exitCode: clusterFailureExitCode,
			message:  err.Error(),
			output:   "",
		}, restoreDurationMs)
	default:
		r.reportPhysicalAgentFailure(ctx, spec, err)
	}
}

// checkStoppedClusterChecksums stops the cluster cleanly and, when the source had page checksums,
// checks every page.
func (r *Runner) checkStoppedClusterChecksums(
	ctx context.Context,
	spec verificationRestoreSpec,
	cluster *physicalrestore.Cluster,
	restoreDurationMs int64,
) (agentclient.PhysicalVerificationReportChecksumsStatus, bool) {
	if err := cluster.Stop(spec.JobContext); err != nil {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return "", false
	}

	hasPageChecksums, err := cluster.HasPageChecksums(spec.JobContext)
	if err != nil {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return "", false
	}

	if !hasPageChecksums {
		return agentclient.PhysicalVerificationReportChecksumsStatusDISABLEDONSOURCE, true
	}

	err = cluster.CheckPageChecksums(spec.JobContext)
	if err == nil {
		return agentclient.PhysicalVerificationReportChecksumsStatusVERIFIED, true
	}

	var commandErr *physicalrestore.CommandError
	if !errors.As(err, &commandErr) {
		r.reportPhysicalAgentFailure(ctx, spec, err)

		return "", false
	}

	if r.isPhysicalFailureReported(ctx, spec, commandErr.Output) {
		return "", false
	}

	r.reportPhysicalBackupFailure(ctx, spec, physicalBackupFailure{
		exitCode: commandErr.ExitCode,
		message:  "page checksums do not match: " + commandErr.Output,
		output:   commandErr.Output,
	}, restoreDurationMs)

	return "", false
}

// isPhysicalFailureReported settles a failure that is not the backup's fault before it can be
// reported as one: a cancelled job reports nothing, and a disk that filled up, whether the watcher
// saw it or a tool's output says so, is the agent-side disk budget failure.
func (r *Runner) isPhysicalFailureReported(ctx context.Context, spec verificationRestoreSpec, output string) bool {
	if spec.ReportIfDiskLimitHit() {
		return true
	}

	if spec.JobContext.Err() != nil {
		return true
	}

	if restore.IsDiskExhausted(output) {
		r.reportPhysicalDiskLimitHit(ctx, spec.verificationJobSpec, spec.DiskBudgetFailMessage)

		return true
	}

	return false
}

// reportPhysicalAgentFailure reports without an exit code, so the server retries the attempt.
func (r *Runner) reportPhysicalAgentFailure(ctx context.Context, spec verificationRestoreSpec, err error) {
	if spec.ReportIfDiskLimitHit() {
		return
	}

	if spec.JobContext.Err() != nil {
		return
	}

	r.reportFailure(ctx, failureReport{
		VerificationID: spec.Assignment.VerificationID,
		RestoreResult:  nil,
		Message:        err.Error(),
		Logger:         spec.Logger,
		Diagnostic:     nil,
		Secrets:        spec.DiagnosticSecrets,
		Cause:          err,
	})
}

func (r *Runner) reportPhysicalBackupFailure(
	ctx context.Context,
	spec verificationRestoreSpec,
	failure physicalBackupFailure,
	restoreDurationMs int64,
) {
	spec.Logger.ErrorContext(
		ctx,
		"physical backup set failed verification",
		slog.Int("exit_code", failure.exitCode),
		slog.String("fail_message", failure.message),
	)

	r.reportFailure(ctx, failureReport{
		VerificationID: spec.Assignment.VerificationID,
		RestoreResult:  &restore.Result{PgRestoreExitCode: failure.exitCode, DurationMs: restoreDurationMs},
		Message:        failure.message,
		Logger:         spec.Logger,
		Diagnostic:     &pgrestore.FailureDiagnostic{Output: failure.output, IsTruncated: false},
		Secrets:        spec.DiagnosticSecrets,
		Cause:          nil,
	})
}

// reportPhysicalDiskLimitHit reports without an exit code or a failure kind: the budget of a
// physical verification is an estimate, so the server retries the attempt instead of failing it.
func (r *Runner) reportPhysicalDiskLimitHit(ctx context.Context, spec verificationJobSpec, failMessage string) {
	r.reportFailure(ctx, failureReport{
		VerificationID: spec.Assignment.VerificationID,
		RestoreResult:  nil,
		Message:        failMessage,
		Logger:         spec.Logger,
		Diagnostic:     nil,
		Secrets:        spec.DiagnosticSecrets,
		Cause:          nil,
	})
}

type physicalSuccess struct {
	summary           physicalrestore.Summary
	checksumsStatus   agentclient.PhysicalVerificationReportChecksumsStatus
	restoreDurationMs int64
}

func (r *Runner) reportPhysicalSuccess(ctx context.Context, spec verificationRestoreSpec, success physicalSuccess) {
	var sizeBytes int64
	var schemaCount, tableCount int
	for _, database := range success.summary.Databases {
		sizeBytes += database.SizeBytes
		schemaCount += database.SchemaCount
		tableCount += database.TableCount
	}

	r.sendReport(ctx, spec.Assignment.VerificationID, agentclient.VerificationReport{
		Status:                  agentclient.VerificationReportStatusCOMPLETED,
		RestoreDurationMs:       &success.restoreDurationMs,
		DBSizeBytesAfterRestore: &sizeBytes,
		SchemaCount:             &schemaCount,
		TableCount:              &tableCount,
		Physical: &agentclient.PhysicalVerificationReport{
			ReachedLsn:      success.summary.ReachedLsn,
			DatabaseCount:   len(success.summary.Databases),
			ChecksumsStatus: success.checksumsStatus,
		},
	}, spec.Logger)
}

// getSharedBuffersMb gives the server a quarter of the container's memory limit, whatever the
// source configured, so the restored server is not killed for exceeding the limit.
func getSharedBuffersMb(ramMbPerJob int) int {
	return max(ramMbPerJob/4, minSharedBuffersMb)
}

func getPhysicalDiskBudgetFailMessage(diskBudgetMb int64) string {
	return fmt.Sprintf(
		"restore exceeded the disk budget of %d MB; raise --max-disk-gb of the agent",
		diskBudgetMb,
	)
}
