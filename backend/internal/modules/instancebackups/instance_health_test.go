package instancebackups_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

//nolint:tparallel // Each scenario moves its own application's clock between passes.
func TestGetInstanceHealthWithDatabasusBackups(t *testing.T) {
	t.Parallel()

	t.Run("fails the public status without naming storages when two of three destinations are overdue",
		func(t *testing.T) {
			owner := newInstanceOwner(t)
			storageID := owner.createLocalStorage(t, "Healthy archive")
			firstFailingNamespace := owner.createUnavailableNamespace(t, "First failing")
			secondFailingNamespace := owner.createUnavailableNamespace(t, "Second failing")
			owner.selectDestinations(t, storageID, firstFailingNamespace.StorageID, secondFailingNamespace.StorageID)
			owner.backUp(t)
			owner.App.Clock.Advance(overdueGrace + time.Minute)
			owner.App.RunJobPass(t, incidentJob)
			partialIncident := getStatus(t, owner.RootAdmin).Incident

			response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
			require.NoError(t, err)

			require.NotNil(t, partialIncident)
			assert.Equal(t, apiclient.InstanceBackupIncidentKindPARTIAL, partialIncident.Kind)
			require.Equal(t, http.StatusServiceUnavailable, response.StatusCode(), string(response.Body))
			require.NotNil(t, response.ApplicationproblemJSON503)
			assert.Equal(t, apiclient.ProblemCodeInstanceUnhealthy, response.ApplicationproblemJSON503.Code)
			databasusBackupCheck := findDatabasusBackupCheck(t, response.Body)
			assert.Equal(t, apiclient.HealthCheckOutcomeFAILED, databasusBackupCheck.Outcome)
			require.NotNil(t, databasusBackupCheck.FailureCode)
			assert.Equal(t, apiclient.HealthCheckFailureCodeDESTINATIONSFAILING, *databasusBackupCheck.FailureCode)
			assert.NotContains(t, string(response.Body), firstFailingNamespace.Bucket)
			for _, destination := range getStatus(t, owner.RootAdmin).Destinations {
				assert.NotContains(t, string(response.Body), destination.StorageName)
				assert.NotContains(t, string(response.Body), destination.WorkspaceName)
				if destination.LastError != nil {
					assert.NotContains(t, string(response.Body), *destination.LastError)
				}
			}
		})

	t.Run("passes the Databasus backup check when one of three destinations is overdue", func(t *testing.T) {
		owner := newInstanceOwner(t)
		firstStorageID := owner.createLocalStorage(t, "First")
		secondStorageID := owner.createLocalStorage(t, "Second")
		failingNamespace := owner.createUnavailableNamespace(t, "Failing")
		owner.selectDestinations(t, firstStorageID, secondStorageID, failingNamespace.StorageID)
		owner.backUp(t)
		owner.App.Clock.Advance(overdueGrace + time.Minute)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)

		assert.Nil(t, status.Incident)
		assert.Equal(t, apiclient.HealthCheckOutcomePASSED, findDatabasusBackupCheck(t, response.Body).Outcome)
		// The test clock moved past the overdue deadline, so jobs the test never runs read as stale
		// and the status answers 503; every dependency check, this one included, passes.
		for _, check := range getHealthChecks(t, response.Body) {
			assert.Equal(t, apiclient.HealthCheckOutcomePASSED, check.Outcome, check.Name)
		}
	})

	t.Run("fails the Databasus backup check while an overdue incident is open", func(t *testing.T) {
		owner := newInstanceOwner(t)
		namespace := owner.createUnavailableNamespace(t, "Overdue")
		owner.selectDestinations(t, namespace.StorageID)
		owner.backUp(t)
		owner.App.Clock.Advance(overdueGrace + time.Minute)
		owner.App.RunJobPass(t, deliveryJob)
		owner.App.RunJobPass(t, incidentJob)
		overdueIncident := getStatus(t, owner.RootAdmin).Incident

		response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)

		require.NotNil(t, overdueIncident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindOVERDUE, overdueIncident.Kind)
		databasusBackupCheck := findDatabasusBackupCheck(t, response.Body)
		assert.Equal(t, apiclient.HealthCheckOutcomeFAILED, databasusBackupCheck.Outcome)
		require.NotNil(t, databasusBackupCheck.FailureCode)
		assert.Equal(t, apiclient.HealthCheckFailureCodeDESTINATIONSFAILING, *databasusBackupCheck.FailureCode)
	})

	t.Run("passes the Databasus backup check when protection is stopped", func(t *testing.T) {
		owner := newInstanceOwner(t)
		owner.stopProtection(t, "Archive")
		owner.App.RunJobPass(t, incidentJob)
		stoppedIncident := getStatus(t, owner.RootAdmin).Incident
		require.NotNil(t, stoppedIncident)
		require.Equal(t, apiclient.InstanceBackupIncidentKindSTOPPED, stoppedIncident.Kind)

		response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)

		assert.Equal(t, apiclient.HealthCheckOutcomePASSED, findDatabasusBackupCheck(t, response.Body).Outcome)
	})

	t.Run("fails the Databasus backup check while a failed incident is open", func(t *testing.T) {
		owner := newInstanceOwner(t)
		overdueNamespace := owner.createUnavailableNamespace(t, "Overdue")
		owner.selectDestinations(t, overdueNamespace.StorageID)
		owner.backUp(t)
		owner.App.Clock.Advance(overdueGrace + time.Minute)
		failingNamespace := owner.createUnavailableNamespace(t, "Failing")
		owner.selectDestinations(t, overdueNamespace.StorageID, failingNamespace.StorageID)
		owner.backUp(t)
		owner.App.RunJobPass(t, incidentJob)
		failedIncident := getStatus(t, owner.RootAdmin).Incident

		response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)

		require.NotNil(t, failedIncident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindFAILED, failedIncident.Kind)
		assert.Equal(t, http.StatusServiceUnavailable, response.StatusCode(), string(response.Body))
		databasusBackupCheck := findDatabasusBackupCheck(t, response.Body)
		assert.Equal(t, apiclient.HealthCheckOutcomeFAILED, databasusBackupCheck.Outcome)
		require.NotNil(t, databasusBackupCheck.FailureCode)
		assert.Equal(t, apiclient.HealthCheckFailureCodeDESTINATIONSFAILING, *databasusBackupCheck.FailureCode)
	})

	t.Run("passes the Databasus backup check while protection resumes after a stop", func(t *testing.T) {
		owner := newInstanceOwner(t)
		owner.stopProtection(t, "Archive")
		owner.App.RunJobPass(t, incidentJob)
		returnedNamespace := owner.createUnavailableNamespace(t, "Returned")
		owner.selectDestinations(t, returnedNamespace.StorageID)
		owner.backUp(t)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)

		require.NotNil(t, status.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindSTOPPED, status.Incident.Kind)
		assert.Equal(t, apiclient.HealthCheckOutcomePASSED, findDatabasusBackupCheck(t, response.Body).Outcome)
	})

	t.Run("passes the Databasus backup check when no destination exists", func(t *testing.T) {
		owner := newEveryStorageOwner(t)

		response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)

		assert.Equal(t, apiclient.HealthCheckOutcomePASSED, findDatabasusBackupCheck(t, response.Body).Outcome)
	})

	t.Run("fails the Databasus backup check without the error text when its incident cannot be read",
		func(t *testing.T) {
			owner := newInstanceOwner(t)
			owner.App.ExecuteSQL(t, "ALTER TABLE instancebackups_incidents RENAME TO instancebackups_incidents_hidden")

			response, err := owner.App.NewClient(t).GetInstanceHealthWithResponse(t.Context())
			require.NoError(t, err)
			owner.App.ExecuteSQL(t, "ALTER TABLE instancebackups_incidents_hidden RENAME TO instancebackups_incidents")

			require.Equal(t, http.StatusServiceUnavailable, response.StatusCode(), string(response.Body))
			require.NotNil(t, response.ApplicationproblemJSON503)
			assert.Equal(t, apiclient.ProblemCodeInstanceUnhealthy, response.ApplicationproblemJSON503.Code)
			databasusBackupCheck := findDatabasusBackupCheck(t, response.Body)
			require.NotNil(t, databasusBackupCheck.FailureCode)
			assert.Equal(t, apiclient.HealthCheckFailureCodeQUERYFAILED, *databasusBackupCheck.FailureCode)
			assert.NotContains(t, string(response.Body), "does not exist")
			assert.NotContains(t, string(response.Body), "relation")
		})
}

func getHealthChecks(t *testing.T, body []byte) []apiclient.HealthCheck {
	t.Helper()

	var report struct {
		Checks []apiclient.HealthCheck `json:"checks"`
	}
	require.NoError(t, json.Unmarshal(body, &report))

	return report.Checks
}

func findDatabasusBackupCheck(t *testing.T, body []byte) apiclient.HealthCheck {
	t.Helper()

	for _, check := range getHealthChecks(t, body) {
		if check.Name == apiclient.HealthCheckNameDATABASUSBACKUPS {
			return check
		}
	}

	require.Fail(t, "the Databasus backup check is missing", string(body))

	return apiclient.HealthCheck{}
}
