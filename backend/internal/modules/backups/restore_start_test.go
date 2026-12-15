package backups_test

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/engines/clienttools"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/toolstub"
)

// hugeBackupSizeMb is more than any disk the test runs on has free.
const hugeBackupSizeMb = 1_000_000_000_000

var insufficientDiskSpaceDetail = regexp.MustCompile(`needs (\d+) bytes .* but (\d+) bytes are free`)

//nolint:tparallel // The subtests share one source server.
func TestStartRestore(t *testing.T) {
	t.Parallel()

	server := startRestoreServer(t, restoreServerImage)

	t.Run("restores every record after storage refused deletion", func(t *testing.T) {
		tm := newTeam(t)
		source := server.createSourceDatabase(t)
		database := apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, server.newDatabaseSettings(t, source))
		namespace := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
		checks := namespace.ObserveInspections(t, tm.owner)
		saveLogicalBackupConfig(t, tm.owner, database.Id, namespace.StorageID)
		backup := completeRestorableBackup(t, tm.owner, database.Id)
		name := getBackupFileName(t, tm, backup.Id)
		namespace.SetLegalHold(t, name, minio.LegalHoldEnabled)
		refused := requestLogicalBackupDeletion(t, tm.owner, backup.Id)
		require.Equal(t, 409, refused.StatusCode())
		require.Equal(t, "backup_deletion_blocked", string(refused.ApplicationproblemJSON409.Code))
		target := server.newTargetSpec(t)
		restore := requireStartedRestore(t, tm.owner, backup.Id, server.newRestoreTarget(t, target))
		waitForRestoreStatus(t, tm.owner, restore.Id, apiclient.RestoreStatusCOMPLETED)
		require.Equal(t, 3, server.countItems(t, target.databaseName))

		namespace.SetLegalHold(t, name, minio.LegalHoldDisabled)
		checks.IsRefused.Store(true)
		blocked := requestLogicalBackupDeletion(t, tm.owner, backup.Id)
		require.Equal(t, 409, blocked.StatusCode())
		require.Equal(t, refused.ApplicationproblemJSON409, blocked.ApplicationproblemJSON409)
		require.Empty(t, listPendingDeletionFileNames(t, tm, namespace.StorageID))
		checks.IsRefused.Store(false)
		require.Equal(t, 204, requestLogicalBackupDeletion(t, tm.owner, backup.Id).StatusCode())
	})
	t.Run("returns 202 and completes the restore with a reachable target of the same version", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		targetSpec := server.newTargetSpec(t)

		startedRestore := requireStartedRestore(t, tm.owner, database.backup.Id, server.newRestoreTarget(t, targetSpec))

		assert.Equal(t, database.backup.Id, startedRestore.BackupId)
		waitForRestoreStatus(t, tm.owner, startedRestore.Id, apiclient.RestoreStatusCOMPLETED)
		assert.Equal(t, 3, server.countItems(t, targetSpec.databaseName))
	})

	t.Run("returns 400 database_connection_failed when the target refuses the connection", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		unreachableTarget := newPostgresRestoreTarget(t, containers.Endpoint{Host: "127.0.0.1", Port: 1},
			server.newTargetSpec(t))

		response := startRestore(t, tm.owner, database.backup.Id, unreachableTarget)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeDatabaseConnectionFailed)
		assert.Zero(t, countRestoresOfBackup(t, tm, database.backup.Id))
	})

	t.Run("returns 400 database_connection_failed when the target refuses the credentials", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		targetSpec := server.newTargetSpec(t)
		targetSpec.password = "wrong-password"

		response := startRestore(t, tm.owner, database.backup.Id, server.newRestoreTarget(t, targetSpec))

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeDatabaseConnectionFailed)
		assert.Zero(t, countRestoresOfBackup(t, tm, database.backup.Id))
	})

	t.Run("returns 409 already_running when a restore of the same database runs", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		runningRestore, _ := startBlockedRestore(t, tm.owner, server, database.backup.Id)

		response := startRestore(t, tm.owner, database.backup.Id, server.newRestoreTarget(t, server.newTargetSpec(t)))

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
			apiclient.ProblemCodeAlreadyRunning)
		assert.Equal(t, 1, countRestoresOfBackup(t, tm, database.backup.Id))
		assert.Equal(t, apiclient.RestoreStatusINPROGRESS, getRestore(t, tm.owner, runningRestore.Id).Status)
	})

	t.Run("returns 400 invalid_request when the backup failed", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		server.exec(t, containers.PostgresDatabase, "DROP DATABASE "+database.sourceName+" WITH (FORCE)")
		failedBackup := startRestorableBackup(t, tm.owner, database.databaseID)
		waitForRestorableBackupStatus(t, tm.owner, failedBackup.Id, apiclient.LogicalBackupStatusFAILED)

		response := startRestore(t, tm.owner, failedBackup.Id, server.newRestoreTarget(t, server.newTargetSpec(t)))

		requireInvalidField(t, response.StatusCode(), response.Body, "backupId")
		assert.Zero(t, countRestoresOfBackup(t, tm, failedBackup.Id))
	})

	t.Run("returns 400 invalid_request when the target is of another engine", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)

		var mysqlTarget apiclient.RestoreTarget
		require.NoError(t, mysqlTarget.FromMysqlRestoreTarget(apiclient.MysqlRestoreTarget{
			Type:      apiclient.MysqlRestoreTargetTypeMYSQL,
			Host:      server.endpoint.Host,
			Port:      server.endpoint.Port,
			Username:  containers.PostgresUsername,
			Password:  new(containers.PostgresPassword),
			Database:  "target",
			IsHttps:   false,
			SshTunnel: newDisabledRestoreSSHTunnel(),
		}))

		response := startRestore(t, tm.owner, database.backup.Id, mysqlTarget)

		requireInvalidField(t, response.StatusCode(), response.Body, "target.type")
		assert.Zero(t, countRestoresOfBackup(t, tm, database.backup.Id))
	})

	t.Run("returns 400 invalid_request naming the SSL mode when the target's SSL settings do not fit together",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newBackedUpDatabase(t, tm, server)
			postgresqlTarget, err := server.newRestoreTarget(t, server.newTargetSpec(t)).AsPostgresqlRestoreTarget()
			require.NoError(t, err)
			postgresqlTarget.SslRootCert = new("-----BEGIN CERTIFICATE-----")

			var mismatchedTarget apiclient.RestoreTarget
			require.NoError(t, mismatchedTarget.FromPostgresqlRestoreTarget(postgresqlTarget))

			response := startRestore(t, tm.owner, database.backup.Id, mismatchedTarget)

			requireInvalidField(t, response.StatusCode(), response.Body, "target.sslMode")
			assert.Zero(t, countRestoresOfBackup(t, tm, database.backup.Id))
		})

	t.Run("returns 400 invalid_request when the target runs an older major version", func(t *testing.T) {
		olderServer := startRestoreServer(t, "postgres:15")
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)

		response := startRestore(t, tm.owner, database.backup.Id,
			olderServer.newRestoreTarget(t, olderServer.newTargetSpec(t)))

		requireInvalidField(t, response.StatusCode(), response.Body, "target")
		assert.Zero(t, countRestoresOfBackup(t, tm, database.backup.Id))
	})

	t.Run("streams an oversized PostgreSQL 13 backup into PostgreSQL 14 with one core", func(t *testing.T) {
		source := startRestoreServer(t, "postgres:13")
		target := startRestoreServer(t, "postgres:14")
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, source)
		tm.app.ExecuteSQL(
			t,
			"UPDATE backups_logical SET backup_size_mb = ? WHERE id = ?",
			hugeBackupSizeMb,
			database.backup.Id,
		)
		spec := target.newTargetSpec(t)
		restored := requireStartedRestore(t, tm.owner, database.backup.Id, target.newRestoreTarget(t, spec))
		waitForRestoreStatus(t, tm.owner, restored.Id, apiclient.RestoreStatusCOMPLETED)
		assert.Equal(t, 3, target.countItems(t, spec.databaseName))
	})

	type diskCase struct {
		image                  string
		name                   string
		cores                  int
		isSkippingUserMappings bool
		isExcludingExtensions  bool
		isTimescaleDB          bool
	}
	scenarios := []diskCase{
		{
			name:                  "returns 409 when a single job excludes extensions without space for the archive",
			cores:                 1,
			isExcludingExtensions: true,
		},
		{name: "returns 409 insufficient_disk_space with the bytes when a parallel restore needs more disk", cores: 2},
		{
			name:                   "returns 409 when a single job skips user mappings without space for the archive",
			cores:                  1,
			isSkippingUserMappings: true,
		},
		{
			name:          "returns 409 when four cores are requested for TimescaleDB without space for the archive",
			cores:         4,
			isTimescaleDB: true,
		},
	}
	if runtime.GOOS == "windows" {
		for _, image := range []string{"postgres:12", "postgres:13"} {
			scenarios = append(
				scenarios,
				diskCase{
					image: image,
					cores: 1,
					name:  "returns 409 for a one core restore without space on Windows with " + image,
				},
			)
		}
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			source := server
			if scenario.image != "" {
				source = startRestoreServer(t, scenario.image)
			}
			source.isSkippingUserMappings = scenario.isSkippingUserMappings
			if scenario.isTimescaleDB {
				source = restoreServer{
					endpoint:      containers.StartTimescaleDB(t, "timescale/timescaledb:2.17.0-pg17"),
					isTimescaleDB: true,
				}
			}

			var restore *toolstub.Stub
			var options []apptest.Option
			if scenario.image != "" {
				directory := t.TempDir()
				version := pgshared.Version(strings.TrimPrefix(scenario.image, "postgres:"))
				cwd, err := os.Getwd()
				require.NoError(t, err)
				root, err := clienttools.FindBundleRoot(cwd)
				require.NoError(t, err)
				clients := pgshared.ClientTools{Root: root}
				tools := pgshared.ClientTools{Root: directory}
				for _, client := range []pgshared.Executable{pgshared.ExecutablePgDump, pgshared.ExecutablePsql} {
					toolstub.Write(
						t,
						tools.GetExecutable(version, client),
						toolstub.Spec{Forward: clients.GetExecutable(version, client)},
					)
				}
				restore = toolstub.Write(
					t,
					tools.GetExecutable(version, pgshared.ExecutablePgRestore),
					toolstub.Spec{ExitCode: 1},
				)
				options = append(options, apptest.WithClientToolsDir(directory))
			}
			tm := newTeam(t, options...)
			database := newBackedUpDatabase(t, tm, source)
			tm.app.ExecuteSQL(t, "UPDATE backups_logical SET backup_size_mb = ? WHERE id = ?",
				hugeBackupSizeMb, database.backup.Id)
			targetSpec := source.newTargetSpec(t)
			targetSpec.cpuCount = scenario.cores
			targetSpec.isExcludingExtensions = scenario.isExcludingExtensions
			source.exec(
				t,
				targetSpec.databaseName,
				"CREATE TABLE original (value int); INSERT INTO original VALUES (42)",
			)

			response := startRestore(t, tm.owner, database.backup.Id, source.newRestoreTarget(t, targetSpec))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
				apiclient.ProblemCodeInsufficientDiskSpace)

			var problem apiclient.Problem
			require.NoError(t, json.Unmarshal(response.Body, &problem))

			detailBytes := insufficientDiskSpaceDetail.FindStringSubmatch(problem.Detail)
			require.Len(t, detailBytes, 3, problem.Detail)

			neededBytes, err := strconv.ParseInt(detailBytes[1], 10, 64)
			require.NoError(t, err)
			freeBytes, err := strconv.ParseInt(detailBytes[2], 10, 64)
			require.NoError(t, err)

			assert.GreaterOrEqual(t, neededBytes, int64(hugeBackupSizeMb*1024*1024))
			assert.Less(t, freeBytes, neededBytes)
			assert.Empty(t, listRestores(t, tm.owner, database.backup.Id))
			if restore != nil {
				assert.Empty(t, restore.GetInvocations(t))
			}
			var value int
			require.NoError(
				t,
				source.connect(t, targetSpec.databaseName).
					QueryRow(t.Context(), "SELECT value FROM original").
					Scan(&value),
			)
			assert.Equal(t, 42, value)
			assert.False(t, source.hasItemsTable(t, targetSpec.databaseName))
		})
	}
}
