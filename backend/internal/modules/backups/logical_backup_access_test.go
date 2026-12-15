package backups_test

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupAccess(t *testing.T) {
	t.Parallel()

	server := startRestoreServer(t, restoreServerImage)

	t.Run(
		"returns 404 without inspecting S3 when a nonmember's backup lookup exceeds the inspection timeout",
		func(t *testing.T) {
			tm := newTeam(t)
			source := newBackupSourceDatabase(t, tm, server)
			namespace := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
			checks := namespace.ObserveInspections(t, tm.owner)
			saveLogicalBackupConfig(t, tm.owner, source.databaseID, namespace.StorageID)
			backup := completeRestorableBackup(t, tm.owner, source.databaseID)
			namespace.SetLegalHold(t, getBackupFileName(t, tm, backup.Id), minio.LegalHoldEnabled)
			stranger := tm.app.SignUp(t, apptest.NewTestEmail("stranger"))
			checks.Requests.Store(0)

			barrier := tm.app.BeginSQLTransaction(t)
			barrier.ExecuteSQL(t, "LOCK TABLE backups_logical IN ACCESS EXCLUSIVE MODE")
			var deletion *apiclient.DeleteLogicalBackupResponse
			var deleteErr error
			var request sync.WaitGroup
			request.Go(func() {
				deletion, deleteErr = stranger.Client.DeleteLogicalBackupWithResponse(t.Context(), backup.Id)
			})
			testwait.Until(t, "the backup lookup waits for the table lock", func(context.Context) error {
				var isBlocked bool
				barrier.QuerySQL(t, &isBlocked, `SELECT EXISTS (
					SELECT 1 FROM pg_locks WHERE relation = 'backups_logical'::regclass
					AND NOT granted AND pg_backend_pid() = ANY(pg_blocking_pids(pid))
				)`)
				if !isBlocked {
					return errors.New("waiting for the backup lookup")
				}
				return nil
			})
			tm.app.Clock.Advance(31 * time.Second)
			barrier.Commit(t)
			request.Wait()

			require.NoError(t, deleteErr)
			requireProblem(t, deletion.StatusCode(), deletion.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
			require.Zero(t, checks.Requests.Load())

			response := requestLogicalBackupDeletion(t, tm.admin, backup.Id)
			requireProblem(t, response.StatusCode(), response.Body, 409, apiclient.ProblemCodeBackupDeletionBlocked)
			require.Positive(t, checks.Requests.Load())
		},
	)

	t.Run("lets a member cancel a running backup and delete a completed one", func(t *testing.T) {
		tm := newTeam(t)
		member := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		source := newBackupSourceDatabase(t, tm, server)
		completedBackup := completeRestorableBackup(t, tm.owner, source.databaseID)
		runningBackup, _ := startBlockedSourceBackup(t, tm, server, source)

		cancelResponse := requestLogicalBackupCancel(t, member, runningBackup.Id)
		deleteResponse := requestLogicalBackupDeletion(t, member, completedBackup.Id)

		require.Equal(t, http.StatusAccepted, cancelResponse.StatusCode(), string(cancelResponse.Body))
		require.Equal(t, http.StatusNoContent, deleteResponse.StatusCode(), string(deleteResponse.Body))
		waitForRestorableBackupStatus(t, member, runningBackup.Id, apiclient.LogicalBackupStatusCANCELED)
		assert.Equal(t, []uuid.UUID{runningBackup.Id}, listLogicalBackupIDs(t, member, source.databaseID))
	})

	t.Run("lets a viewer start a backup, list and read backups and get a download token", func(t *testing.T) {
		tm := newTeam(t)
		viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		source := newBackupSourceDatabase(t, tm, server)

		startResponse := requestLogicalBackupStart(t, viewer, source.databaseID)

		require.Equal(t, http.StatusAccepted, startResponse.StatusCode(), string(startResponse.Body))
		completedBackup := waitForRestorableBackupStatus(t, viewer, startResponse.JSON202.Id,
			apiclient.LogicalBackupStatusCOMPLETED)
		assert.Equal(t, []uuid.UUID{completedBackup.Id}, listLogicalBackupIDs(t, viewer, source.databaseID))
		issueDownloadToken(t, viewer, completedBackup.Id)
	})

	t.Run("refuses a viewer who cancels a running backup or deletes a completed one with 403", func(t *testing.T) {
		tm := newTeam(t)
		viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		source := newBackupSourceDatabase(t, tm, server)
		completedBackup := completeRestorableBackup(t, tm.owner, source.databaseID)
		runningBackup, _ := startBlockedSourceBackup(t, tm, server, source)

		cancelResponse := requestLogicalBackupCancel(t, viewer, runningBackup.Id)
		deleteResponse := requestLogicalBackupDeletion(t, viewer, completedBackup.Id)

		requireProblem(t, cancelResponse.StatusCode(), cancelResponse.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		requireProblem(t, deleteResponse.StatusCode(), deleteResponse.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		assert.Equal(t, apiclient.LogicalBackupStatusINPROGRESS, getLogicalBackupStatus(t, tm.owner, runningBackup.Id))
		assert.Contains(t, listLogicalBackupIDs(t, tm.owner, source.databaseID), completedBackup.Id)
	})

	t.Run("answers 404 not_found to a user outside the workspace and changes nothing", func(t *testing.T) {
		tm := newTeam(t)
		stranger := tm.app.SignUp(t, apptest.NewTestEmail("stranger"))
		source := newBackupSourceDatabase(t, tm, server)
		completedBackup := completeRestorableBackup(t, tm.owner, source.databaseID)
		runningBackup, _ := startBlockedSourceBackup(t, tm, server, source)

		listResponse := requestLogicalBackupPage(t, stranger, newLogicalBackupListParams(source.databaseID))
		readResponse := requestLogicalBackup(t, stranger, completedBackup.Id)
		tokenResponse := requestDownloadToken(t, stranger, completedBackup.Id)
		startResponse := requestLogicalBackupStart(t, stranger, source.databaseID)
		cancelResponse := requestLogicalBackupCancel(t, stranger, runningBackup.Id)
		deleteResponse := requestLogicalBackupDeletion(t, stranger, completedBackup.Id)

		for _, response := range []struct {
			status int
			body   []byte
		}{
			{listResponse.StatusCode(), listResponse.Body},
			{readResponse.StatusCode(), readResponse.Body},
			{tokenResponse.StatusCode(), tokenResponse.Body},
			{startResponse.StatusCode(), startResponse.Body},
			{cancelResponse.StatusCode(), cancelResponse.Body},
			{deleteResponse.StatusCode(), deleteResponse.Body},
		} {
			requireProblem(t, response.status, response.body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
		}

		assert.ElementsMatch(t, []uuid.UUID{runningBackup.Id, completedBackup.Id},
			listLogicalBackupIDs(t, tm.owner, source.databaseID))
		assert.Equal(t, apiclient.LogicalBackupStatusINPROGRESS, getLogicalBackupStatus(t, tm.owner, runningBackup.Id))
	})

	t.Run("answers a user outside the workspace the same as for a backup that does not exist", func(t *testing.T) {
		tm := newTeam(t)
		stranger := tm.app.SignUp(t, apptest.NewTestEmail("stranger"))
		database := newBackedUpDatabase(t, tm, server)

		existingResponse := requestLogicalBackup(t, stranger, database.backup.Id)
		missingResponse := requestLogicalBackup(t, stranger, uuid.New())

		requireProblem(t, existingResponse.StatusCode(), existingResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
		requireProblem(t, missingResponse.StatusCode(), missingResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
		assert.JSONEq(t, string(missingResponse.Body), string(existingResponse.Body))
	})

	t.Run("answers 401 unauthenticated to every backup operation without a session", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		anonymousClient := tm.app.NewClient(t)

		listResponse, err := anonymousClient.ListLogicalBackupsWithResponse(t.Context(),
			new(newLogicalBackupListParams(database.databaseID)))
		require.NoError(t, err)
		readResponse, err := anonymousClient.GetLogicalBackupWithResponse(t.Context(), database.backup.Id)
		require.NoError(t, err)
		cancelResponse, err := anonymousClient.CancelLogicalBackupWithResponse(t.Context(), database.backup.Id)
		require.NoError(t, err)
		deleteResponse, err := anonymousClient.DeleteLogicalBackupWithResponse(t.Context(), database.backup.Id)
		require.NoError(t, err)

		for _, response := range []struct {
			status int
			body   []byte
		}{
			{listResponse.StatusCode(), listResponse.Body},
			{readResponse.StatusCode(), readResponse.Body},
			{cancelResponse.StatusCode(), cancelResponse.Body},
			{deleteResponse.StatusCode(), deleteResponse.Body},
		} {
			requireProblem(t, response.status, response.body, http.StatusUnauthorized,
				apiclient.ProblemCodeUnauthenticated)
		}

		assert.Equal(t, []uuid.UUID{database.backup.Id}, listLogicalBackupIDs(t, tm.owner, database.databaseID))
	})
}
