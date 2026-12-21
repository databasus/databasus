package runner

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/lib/agentclient"
)

const physicalDiskBudgetMb = 34434

func physicalJob() *agentclient.VerificationAssignment {
	return &agentclient.VerificationAssignment{
		VerificationID:     uuid.New(),
		BackupID:           nil,
		BackupSizeMb:       4800,
		MaxContainerDiskMb: physicalDiskBudgetMb,
		ParallelJobs:       1,
		Database: agentclient.AssignedDatabase{
			Type:               "POSTGRES_PHYSICAL",
			PostgresqlPhysical: &agentclient.AssignedPostgresqlPhysical{Version: "17", Username: "replicator"},
		},
	}
}

type physicalRun struct {
	apiClient *fakeAPI
	spawner   *fakeSpawner
	cluster   *fakeClusterContainer
}

func runPhysicalJob(
	ctx context.Context,
	t *testing.T,
	cluster *fakeClusterContainer,
	job *agentclient.VerificationAssignment,
) physicalRun {
	t.Helper()
	apiClient := &fakeAPI{downloadBody: []byte("restore bundle")}
	spawner := &fakeSpawner{container: cluster}
	verificationRunner := newTestRunner(t, apiClient, spawner, &fakeRestorer{}, &fakeStats{}, newFakeRegistrar())

	verificationRunner.executeJob(ctx, job)

	return physicalRun{apiClient: apiClient, spawner: spawner, cluster: cluster}
}

func requireOnlyReport(t *testing.T, apiClient *fakeAPI) agentclient.VerificationReport {
	t.Helper()
	require.Equal(t, 1, apiClient.reportCalled)
	report, isReported := apiClient.lastReport()
	require.True(t, isReported)

	return report
}

func getEnvValue(env []string, name string) string {
	for _, entry := range env {
		if value, isNamed := strings.CutPrefix(entry, name+"="); isNamed {
			return value
		}
	}

	return ""
}

func TestPhysicalVerification(t *testing.T) {
	t.Parallel()

	t.Run("reports a retryable failure without downloading when workspace preparation fails", func(t *testing.T) {
		t.Parallel()

		cluster := newHealthyClusterContainer()
		cluster.execErrByCommand = map[string]error{"prepare": errors.New("workspace locked")}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		assert.Zero(t, run.apiClient.downloadCount.Load())
		assert.Empty(t, cluster.findExecs("recovery script"))
		assert.True(t, cluster.isTerminated.Load())

		report := requireOnlyReport(t, run.apiClient)
		assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
		assert.Nil(t, report.PgRestoreExitCode)
		assert.Nil(t, report.FailureKind)
	})

	t.Run("reports the disk budget when extraction fails during stdin copy", func(t *testing.T) {
		t.Parallel()

		cluster := newHealthyClusterContainer()
		cluster.execErrByCommand = map[string]error{"extract": errors.New("broken pipe")}
		cluster.extractResult = containerexec.Result{ExitCode: 1, Stderr: "No space left on device"}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		requirePhysicalDiskBudgetReport(t, requireOnlyReport(t, run.apiClient))
		assert.Empty(t, cluster.findExecs("recovery script"))
	})

	t.Run("reports an agent failure after repeated incomplete transfers", func(t *testing.T) {
		t.Parallel()

		cluster := newHealthyClusterContainer()
		cluster.extractResult = containerexec.Result{ExitCode: 1}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		report := requireOnlyReport(t, run.apiClient)
		assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
		assert.Nil(t, report.PgRestoreExitCode)
		assert.Nil(t, report.FailureKind)
		assert.EqualValues(t, 5, run.apiClient.downloadCount.Load())
		assert.Empty(t, cluster.findExecs("recovery script"))
	})

	t.Run("reports the cluster summary with verified checksums when the set restores", func(t *testing.T) {
		t.Parallel()

		run := runPhysicalJob(t.Context(), t, newHealthyClusterContainer(), physicalJob())

		report := requireOnlyReport(t, run.apiClient)
		assert.Equal(t, agentclient.VerificationReportStatusCOMPLETED, report.Status)
		require.NotNil(t, report.Physical)
		assert.Equal(t, agentclient.PhysicalVerificationReport{
			ReachedLsn:      "0/3000060",
			DatabaseCount:   2,
			ChecksumsStatus: agentclient.PhysicalVerificationReportChecksumsStatusVERIFIED,
		}, *report.Physical)
		assert.Equal(t, new(int64(16_000_000)), report.DBSizeBytesAfterRestore)
		assert.Equal(t, new(3), report.SchemaCount)
		assert.Equal(t, new(5), report.TableCount)
		assert.Nil(t, report.PgRestoreExitCode)
		assert.True(t, run.cluster.isTerminated.Load())

		steps := strings.Join(run.cluster.getSteps(), " ")
		assert.Regexp(t, "extract.*recovery script.*pg_ctl start.*pg_ctl stop.*pg_checksums", steps)

		require.Len(t, run.spawner.requests, 1)
		assert.True(t, run.spawner.requests[0].IsPhysical)
		assert.Equal(t, "17", run.spawner.requests[0].PgMajor)
	})

	t.Run("keeps the first database after a timeout on the second", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			cluster := newHealthyClusterContainer()
			cluster.timeoutsByDatabase = map[string]int{"postgres": 1}

			report := runJobWithRetry(t, cluster, physicalJob())

			require.Equal(t, agentclient.VerificationReportStatusCOMPLETED, report.Status)
			assert.Len(t, cluster.findExecs("recovery script"), 1)

			attempts := cluster.getQueriesByDatabase()
			assert.Len(t, attempts["app"], 1)
			require.Len(t, attempts["postgres"], 2)
			assert.Equal(t, attempts["postgres"][0], attempts["postgres"][1])

			assert.Equal(t, new(int64(16_000_000)), report.DBSizeBytesAfterRestore)
			assert.Equal(t, new(3), report.SchemaCount)
			assert.Equal(t, new(5), report.TableCount)
			assert.Len(t, cluster.findExecs("pg_checksums"), 1)
		})
	})

	t.Run("passes the target time to the script only when the assignment names one", func(t *testing.T) {
		t.Parallel()
		job := physicalJob()
		job.TargetTime = new(time.Date(2026, 11, 30, 14, 30, 5, 123456000, time.UTC))

		run := runPhysicalJob(t.Context(), t, newHealthyClusterContainer(), job)

		script := run.cluster.findExecs("recovery script")[0].cmd
		assert.Equal(t, "2026-11-30 14:30:05.123456+00", getFlagValue(script, "--target-time"))
		assert.Equal(t, agentclient.VerificationReportStatusCOMPLETED, requireOnlyReport(t, run.apiClient).Status)
	})

	t.Run("starts the server without waiting under the agent's settings over the backup's", func(t *testing.T) {
		t.Parallel()

		run := runPhysicalJob(t.Context(), t, newHealthyClusterContainer(), physicalJob())

		start := run.cluster.findExecs("pg_ctl start")[0].cmd
		assert.Equal(t, []string{
			"pg_ctl", "start", "-W",
			"-D", "/var/lib/postgresql/databasus-restore/data",
			"-l", "/var/lib/postgresql/databasus-server.log",
			"-o", "-c hba_file=/var/lib/postgresql/databasus-pg_hba.conf " +
				"-c ident_file=/var/lib/postgresql/databasus-pg_ident.conf " +
				"-c listen_addresses=127.0.0.1 -c port=5432 -c unix_socket_directories=/var/run/postgresql " +
				"-c ssl=off -c shared_preload_libraries='' -c archive_mode=off -c primary_conninfo='' " +
				"-c hot_standby=off -c huge_pages=off -c jit=off -c shared_buffers=512MB " +
				"-c fsync=off -c synchronous_commit=off -c logging_collector=off -c log_destination=stderr",
		}, start)
	})

	t.Run("builds the cluster in the nested data directory of PostgreSQL 18 and newer", func(t *testing.T) {
		t.Parallel()
		job := physicalJob()
		job.Database.PostgresqlPhysical.Version = "18"

		run := runPhysicalJob(t.Context(), t, newHealthyClusterContainer(), job)

		start := run.cluster.findExecs("pg_ctl start")[0].cmd
		assert.Equal(t, "/var/lib/postgresql/databasus-restore/18/docker", start[4])
	})

	t.Run("learns the bootstrap superuser as the assigned role with settings any role may pass", func(t *testing.T) {
		t.Parallel()
		cluster := newHealthyClusterContainer()
		cluster.timeoutsByDatabase = map[string]int{"template1": 1}
		cluster.bootstrapSuperuser = "cluster_owner"

		synctest.Test(t, func(t *testing.T) {
			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())
			assert.Equal(t, agentclient.VerificationReportStatusCOMPLETED, requireOnlyReport(t, run.apiClient).Status)
		})

		var bootstrap []recordedClusterExec
		for _, query := range cluster.findExecs("psql") {
			assert.Contains(t, query.env, "PGCONNECT_TIMEOUT=30")

			if strings.Contains(getFlagValue(query.cmd, "-c"), "oid = 10") {
				bootstrap = append(bootstrap, query)
				continue
			}

			assert.Equal(t, "cluster_owner", getFlagValue(query.cmd, "-U"))
			assert.Equal(t, "-c statement_timeout=300000 -c session_preload_libraries= -c local_preload_libraries= "+
				"-c event_triggers=off -c search_path=pg_catalog", getEnvValue(query.env, "PGOPTIONS"))
		}

		require.Len(t, bootstrap, 2)
		assert.Equal(t, bootstrap[0], bootstrap[1])
		assert.Equal(t, "replicator", getFlagValue(bootstrap[0].cmd, "-U"))
		assert.Equal(t, "template1", getFlagValue(bootstrap[0].cmd, "-d"))
		assert.Equal(t, "-c statement_timeout=300000 -c local_preload_libraries= -c search_path=pg_catalog",
			getEnvValue(bootstrap[0].env, "PGOPTIONS"))
	})

	t.Run(
		"reports checksums not checked without running pg_checksums when the source had them off",
		func(t *testing.T) {
			t.Parallel()
			cluster := newHealthyClusterContainer()
			cluster.checksumVersion = 0

			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

			report := requireOnlyReport(t, run.apiClient)
			assert.Equal(t, agentclient.VerificationReportStatusCOMPLETED, report.Status)
			require.NotNil(t, report.Physical)
			assert.Equal(
				t,
				agentclient.PhysicalVerificationReportChecksumsStatusDISABLEDONSOURCE,
				report.Physical.ChecksumsStatus,
			)
			assert.Empty(t, run.cluster.findExecs("pg_checksums"))
		},
	)

	t.Run("keeps waiting past the readiness timeout while the server replays WAL", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			cluster := newHealthyClusterContainer()
			cluster.pollsUntilReady = 150
			startedAt := time.Now()

			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

			assert.Greater(t, time.Since(startedAt), 2*time.Minute)
			assert.Equal(t, agentclient.VerificationReportStatusCOMPLETED, requireOnlyReport(t, run.apiClient).Status)
		})
	})

	t.Run("stops waiting and removes the container without a report when the verification is cancelled",
		func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				cluster := newHealthyClusterContainer()
				cluster.pollsUntilReady = -1
				cluster.onReadinessPoll = func(poll int32) {
					if poll == 30 {
						cancel()
					}
				}

				run := runPhysicalJob(ctx, t, cluster, physicalJob())

				assert.Zero(t, run.apiClient.reportCalled)
				assert.True(t, run.cluster.isTerminated.Load())
				assert.Equal(t, int32(30), run.cluster.readinessPolls.Load())
			})
		})

	t.Run("reports the disk budget when WAL replay runs out of space", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			cluster := newHealthyClusterContainer()
			cluster.pollsUntilReady = -1
			cluster.isServerGone = true
			cluster.serverLog = "PANIC: could not extend file: No space left on device"

			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

			requirePhysicalDiskBudgetReport(t, requireOnlyReport(t, run.apiClient))
			assert.True(t, cluster.isTerminated.Load())
		})
	})

	t.Run("reports a backup failure with the server log when the server process exits during recovery",
		func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				cluster := newHealthyClusterContainer()
				cluster.pollsUntilReady = -1
				cluster.isServerGone = true
				cluster.serverLog = "LOG:  redo starts at 0/2000028\nPANIC:  could not locate a valid checkpoint record\n"

				run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

				report := requireOnlyReport(t, run.apiClient)
				assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
				require.NotNil(t, report.PgRestoreExitCode)
				require.NotNil(t, report.FailMessage)
				assert.Contains(t, *report.FailMessage, "server process exited during recovery")
				require.NotNil(t, report.FailureDiagnostic)
				assert.Contains(t, report.FailureDiagnostic.Output, "could not locate a valid checkpoint record")
				assert.Empty(t, run.cluster.findExecs("psql"))
			})
		})

	t.Run("reports a retryable agent failure when a staged file cannot be read", func(t *testing.T) {
		t.Parallel()

		cluster := newHealthyClusterContainer()
		cluster.scriptResult = containerexec.Result{ExitCode: 75, Stderr: "Permission denied"}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		report := requireOnlyReport(t, run.apiClient)
		require.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
		assert.Nil(t, report.PgRestoreExitCode)
		assert.Nil(t, report.FailureKind)
		require.NotNil(t, report.FailMessage)
		assert.Contains(t, *report.FailMessage, "Permission denied")
		assert.Empty(t, cluster.findExecs("pg_ctl start"))
	})

	t.Run("reports a backup failure naming the backup when the script finds a manifest mismatch", func(t *testing.T) {
		t.Parallel()
		cluster := newHealthyClusterContainer()
		cluster.scriptResult = containerexec.Result{
			ExitCode: 1,
			Stdout:   "Extracting bundle...\nVerifying backups against their manifests...\n",
			Stderr: "error: backup 'incr-1' does not match its manifest:\n" +
				"pg_verifybackup: error: \"base/5/16384\" has size 8192 on disk but size 16384 in the manifest\n",
		}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		report := requireOnlyReport(t, run.apiClient)
		assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
		assert.Equal(t, new(1), report.PgRestoreExitCode)
		require.NotNil(t, report.FailMessage)
		assert.Contains(t, *report.FailMessage, "error: backup 'incr-1' does not match its manifest")
		require.NotNil(t, report.FailureDiagnostic)
		assert.Contains(t, report.FailureDiagnostic.Output, "has size 8192 on disk")
		assert.Empty(t, run.cluster.findExecs("pg_ctl start"))
	})

	t.Run("names the database after three connection timeouts", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			cluster := newHealthyClusterContainer()
			cluster.timeoutsByDatabase = map[string]int{"app": 3}

			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

			report := requireOnlyReport(t, run.apiClient)
			assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
			require.NotNil(t, report.PgRestoreExitCode)
			require.NotNil(t, report.FailMessage)
			assert.Contains(t, *report.FailMessage, `database "app"`)
			assert.Contains(t, *report.FailMessage, "timeout expired")
			assert.Len(t, cluster.getQueriesByDatabase()["app"], 3)
		})
	})

	t.Run("reports a backup failure naming the database when a restored database refuses the connection",
		func(t *testing.T) {
			t.Parallel()
			cluster := newHealthyClusterContainer()
			cluster.databases[0].isRefusingAccess = true

			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

			report := requireOnlyReport(t, run.apiClient)
			assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
			require.NotNil(t, report.PgRestoreExitCode)
			require.NotNil(t, report.FailMessage)
			assert.Contains(t, *report.FailMessage, `database "app"`)
			assert.Contains(t, *report.FailMessage, "invalid page in block 0")
		})

	t.Run("reports a backup failure with the pg_checksums output when a page checksum does not match",
		func(t *testing.T) {
			t.Parallel()
			cluster := newHealthyClusterContainer()
			cluster.checksumsResult = containerexec.Result{
				ExitCode: 1,
				Stderr:   "pg_checksums: error: checksum verification failed in file \"base/5/16384\", block 0",
				Stdout:   "Checksum operation completed\nBad checksums:  1\n",
			}

			run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

			report := requireOnlyReport(t, run.apiClient)
			assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
			assert.Equal(t, new(1), report.PgRestoreExitCode)
			require.NotNil(t, report.FailMessage)
			assert.Contains(t, *report.FailMessage, "page checksums do not match")
			require.NotNil(t, report.FailureDiagnostic)
			assert.Contains(t, report.FailureDiagnostic.Output, "Bad checksums:  1")
		})

	t.Run("reports a backup failure when the restored cluster answers while still in recovery", func(t *testing.T) {
		t.Parallel()
		cluster := newHealthyClusterContainer()
		cluster.isInRecovery = true

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		report := requireOnlyReport(t, run.apiClient)
		assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
		require.NotNil(t, report.PgRestoreExitCode)
		require.NotNil(t, report.FailMessage)
		assert.Contains(t, *report.FailMessage, "still in recovery")
	})

	t.Run("reports an agent-side failure without an exit code when the container vanishes", func(t *testing.T) {
		t.Parallel()
		cluster := newHealthyClusterContainer()
		cluster.execErrByCommand = map[string]error{"pg_isready": errors.New("No such container: databasus-verif")}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		report := requireOnlyReport(t, run.apiClient)
		assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
		assert.Nil(t, report.PgRestoreExitCode)
		assert.Nil(t, report.FailureKind)
		require.NotNil(t, report.FailMessage)
		assert.Contains(t, *report.FailMessage, "No such container")
	})

	for _, budgetMb := range []int{10240, 24576} {
		t.Run(
			fmt.Sprintf("continues when usage exceeds the estimate but fits the %d MiB budget", budgetMb),
			func(t *testing.T) {
				t.Parallel()
				synctest.Test(t, func(t *testing.T) {
					cluster := newHealthyClusterContainer()
					cluster.diskUsageBytes.Store(6513015267)
					cluster.onReadinessPoll = func(int32) { synctest.Wait() }
					job := physicalJob()
					job.MaxContainerDiskMb = float64(budgetMb)

					run := runPhysicalJob(t.Context(), t, cluster, job)

					require.True(t, cluster.hasMeasuredDisk.Load())
					assert.Equal(
						t,
						agentclient.VerificationReportStatusCOMPLETED,
						requireOnlyReport(t, run.apiClient).Status,
					)
				})
			},
		)
	}

	t.Run("cancels the recovery script when chain assembly exceeds the disk budget", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			cluster := newHealthyClusterContainer()
			var scriptErr error
			cluster.runScript = func(ctx context.Context) error {
				synctest.Wait()
				cluster.diskUsageBytes.Store(physicalDiskBudgetMb*1024*1024 + 1)
				<-ctx.Done()
				scriptErr = ctx.Err()
				return scriptErr
			}
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()

			run := runPhysicalJob(ctx, t, cluster, physicalJob())

			require.NoError(t, ctx.Err())
			require.ErrorIs(t, scriptErr, context.Canceled)
			requirePhysicalDiskBudgetReport(t, requireOnlyReport(t, run.apiClient))
		})
	})

	t.Run("reports an agent-side failure with the budget when the disk watcher reaches it", func(t *testing.T) {
		t.Parallel()
		cluster := newHealthyClusterContainer()
		cluster.pollsUntilReady = -1
		cluster.diskUsageBytes.Store(physicalDiskBudgetMb * 1024 * 1024)
		apiClient := &fakeAPI{downloadBody: []byte("restore bundle")}
		verificationRunner := newTestRunner(
			t, apiClient, &fakeSpawner{container: cluster}, &fakeRestorer{}, &fakeStats{}, newFakeRegistrar(),
		)
		verificationRunner.diskWatchInterval = time.Millisecond

		verificationRunner.executeJob(t.Context(), physicalJob())

		report := requireOnlyReport(t, apiClient)
		requirePhysicalDiskBudgetReport(t, report)
	})

	t.Run("reports an agent-side failure with the budget when the script runs out of space", func(t *testing.T) {
		t.Parallel()
		cluster := newHealthyClusterContainer()
		cluster.scriptResult = containerexec.Result{
			ExitCode: 1,
			Stderr:   "zstd: error 70 : Write error : cannot write block : No space left on device\n",
		}

		run := runPhysicalJob(t.Context(), t, cluster, physicalJob())

		requirePhysicalDiskBudgetReport(t, requireOnlyReport(t, run.apiClient))
	})

	t.Run("reports an agent-side failure without a container when the source is older than PostgreSQL 17",
		func(t *testing.T) {
			t.Parallel()
			job := physicalJob()
			job.Database.PostgresqlPhysical.Version = "16"

			run := runPhysicalJob(t.Context(), t, newHealthyClusterContainer(), job)

			report := requireOnlyReport(t, run.apiClient)
			assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
			assert.Nil(t, report.PgRestoreExitCode)
			assert.Zero(t, run.spawner.spawnCount.Load())
		})
}

func requirePhysicalDiskBudgetReport(t *testing.T, report agentclient.VerificationReport) {
	t.Helper()
	assert.Equal(t, agentclient.VerificationReportStatusFAILED, report.Status)
	assert.Nil(t, report.PgRestoreExitCode, "a full disk is the agent's budget, not a broken backup")
	assert.Nil(t, report.FailureKind, "the server retries a physical verification that reached its budget")
	require.NotNil(t, report.FailMessage)
	assert.Contains(t, *report.FailMessage, "34434 MB")
	assert.Contains(t, *report.FailMessage, "--max-disk-gb")
	assert.NotContains(t, *report.FailMessage, "--max-cpu")
}
