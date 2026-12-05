package files

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

// quickStopLimit is well below the 30-second SSH handshake timeout, so a stop that only the timeout
// ended fails the check.
const quickStopLimit = 10 * time.Second

//nolint:tparallel // The scenarios share one server.
func TestFilesBackupDuringSshHandshake(t *testing.T) {
	t.Parallel()

	server := startFilesServer(t)

	t.Run("records a cancel at once without marking the database as failing", func(t *testing.T) {
		tm := enginetest.NewTeam(t)
		webhook := startFailureWebhook(t, tm)
		databaseID := createDatabaseWithNotifier(t, tm, server.newSettings("/srv"), webhook.notifierID)
		silentServer := startCountingListener(t)
		routeToEndpoint(t, tm, databaseID, silentServer.endpoint)
		runningBackup := startBackup(t, tm, databaseID)
		silentServer.waitForConnection(t)
		cancelledAt := time.Now()

		cancelResponse, err := tm.Owner.Client.CancelLogicalBackupWithResponse(t.Context(), runningBackup.Id)

		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, cancelResponse.StatusCode(), string(cancelResponse.Body))
		assert.Equal(t, apiclient.LogicalBackupStatusCANCELED, tm.WaitForBackupOutcome(t, runningBackup.Id).Status)
		tm.App.WaitForBackupRuns(t)
		assert.Less(t, time.Since(cancelledAt), quickStopLimit)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Zero(t, webhook.requestCount.Load())
		assert.Nil(t, getLastBackupErrorMessage(t, tm, databaseID))
	})

	t.Run("records the shutdown message and notifies when Databasus stops", func(t *testing.T) {
		tm := enginetest.NewTeam(t)
		webhook := startFailureWebhook(t, tm)
		databaseID := createDatabaseWithNotifier(t, tm, server.newSettings("/srv"), webhook.notifierID)
		silentServer := startCountingListener(t)
		routeToEndpoint(t, tm, databaseID, silentServer.endpoint)
		runningBackup := startBackup(t, tm, databaseID)
		silentServer.waitForConnection(t)
		stoppedAt := time.Now()

		tm.App.RestartModules(t)

		assert.Less(t, time.Since(stoppedAt), quickStopLimit)
		failedBackup := tm.WaitForBackupOutcome(t, runningBackup.Id)
		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Equal(t, "backup interrupted by application shutdown", getFailMessage(failedBackup))
		tm.App.WaitForBackupRuns(t)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Equal(t, int64(1), webhook.requestCount.Load())
	})
}
