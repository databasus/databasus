package instancebackups_test

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestCompleteOnboardingStep(t *testing.T) {
	t.Parallel()

	t.Run("lists every step in order on a new installation", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)

		pendingSteps := getStatus(t, owner.RootAdmin).PendingOnboardingSteps

		assert.Equal(t, []apiclient.OnboardingStep{
			apiclient.OnboardingStepLANGUAGE,
			apiclient.OnboardingStepSETUPCHOICE,
			apiclient.OnboardingStepMASTERKEY,
			apiclient.OnboardingStepSERVERLOSS,
			apiclient.OnboardingStepCLOUDLOSS,
		}, pendingSteps)
	})

	t.Run("skips only the setup choice after another user adds and deletes a database", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.OtherAdmin, "Other")
		settings := startPostgresForOnboardingSettings(t)
		initialSteps := getStatus(t, owner.RootAdmin).PendingOnboardingSteps

		refused, err := owner.OtherAdmin.Client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
			WorkspaceId: workspace.Id,
			Name:        "",
			Settings:    settings,
			NotifierIds: []uuid.UUID{},
		})
		require.NoError(t, err)

		require.Equal(t, http.StatusBadRequest, refused.StatusCode())
		assert.Equal(t, initialSteps, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)

		created := apptest.CreateDatabase(t, owner.OtherAdmin, workspace.Id, settings)

		agentExport := requireMasterKeyExport(t, owner.RootAdmin, nil)
		agentDownload := downloadMasterKey(t, owner.App, agentExport.Token)

		require.Equal(t, http.StatusOK, agentDownload.StatusCode())
		require.NotEmpty(t, agentDownload.Body)

		remaining := []apiclient.OnboardingStep{
			apiclient.OnboardingStepLANGUAGE, apiclient.OnboardingStepMASTERKEY,
			apiclient.OnboardingStepSERVERLOSS, apiclient.OnboardingStepCLOUDLOSS,
		}
		assert.Equal(t, remaining, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)

		ownerSession := signInAgain(t, owner.App, owner.RootAdmin.Email)

		ownerExport := requireMasterKeyExport(t, ownerSession, nil)
		ownerDownload := downloadMasterKey(t, owner.App, ownerExport.Token)

		require.Equal(t, http.StatusOK, ownerDownload.StatusCode())
		assert.True(t, bytes.Equal(agentDownload.Body, ownerDownload.Body), "both exports must return the same key")
		assert.Equal(t, remaining, getStatus(t, ownerSession).PendingOnboardingSteps)

		deleteDatabase(t, owner.OtherAdmin, created.Id)

		assert.Equal(t, remaining, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)
	})

	t.Run("removes completed steps from the list for every session, until it is empty", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSETUPCHOICE)

		assert.Equal(t, []apiclient.OnboardingStep{
			apiclient.OnboardingStepMASTERKEY,
			apiclient.OnboardingStepSERVERLOSS,
			apiclient.OnboardingStepCLOUDLOSS,
		}, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)

		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSERVERLOSS)
		otherSession := signInAgain(t, owner.App, owner.RootAdmin.Email)

		remainingSteps := getStatus(t, otherSession).PendingOnboardingSteps
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepCLOUDLOSS)

		assert.Equal(t, []apiclient.OnboardingStep{apiclient.OnboardingStepCLOUDLOSS}, remainingSteps)
		assert.Empty(t, getStatus(t, otherSession).PendingOnboardingSteps)
	})

	t.Run(
		"acknowledges the current key when the key step is completed, while a download alone does not",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			issuedExport := requireMasterKeyExport(t, owner.RootAdmin, nil)
			download := downloadMasterKey(t, owner.App, issuedExport.Token)
			require.Equal(t, http.StatusOK, download.StatusCode())

			stepsAfterDownload := getStatus(t, owner.RootAdmin).PendingOnboardingSteps
			completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
			completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSETUPCHOICE)
			completeStep(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY)

			assert.Contains(t, stepsAfterDownload, apiclient.OnboardingStepMASTERKEY)
			assert.NotContains(
				t,
				getStatus(t, owner.RootAdmin).PendingOnboardingSteps,
				apiclient.OnboardingStepMASTERKEY,
			)
		},
	)

	t.Run("lists only the key step when the installed key differs from the acknowledged one", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSETUPCHOICE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSERVERLOSS)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepCLOUDLOSS)

		// The installation now runs with another key; the API cannot do that, so the stored digest is replaced.
		owner.App.ExecuteSQL(t, "UPDATE instancebackups_configs SET acknowledged_master_key_sha256 = ?",
			strings.Repeat("cd", 32))

		assert.Equal(t, []apiclient.OnboardingStep{apiclient.OnboardingStepMASTERKEY},
			getStatus(t, owner.RootAdmin).PendingOnboardingSteps)
	})

	for _, hasDatabase := range []bool{false, true} {
		name := "lists pending steps after upgrade with an acknowledged key"
		if hasDatabase {
			name += " and a database"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
			completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSETUPCHOICE)
			completeStep(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY)

			steps := []apiclient.OnboardingStep{apiclient.OnboardingStepLANGUAGE}
			workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Existing")
			var databaseID uuid.UUID
			if hasDatabase {
				databaseID = owner.App.InsertDatabase(t, workspace.Id)
				owner.App.ExecuteSQL(t, "DELETE FROM instancebackups_onboarding_steps WHERE step = 'LANGUAGE'")
			} else {
				owner.App.ExecuteSQL(t, "DELETE FROM instancebackups_onboarding_steps")
				steps = append(steps, apiclient.OnboardingStepSETUPCHOICE)
			}

			steps = append(steps, apiclient.OnboardingStepSERVERLOSS, apiclient.OnboardingStepCLOUDLOSS)
			assert.Equal(t, steps, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)

			if hasDatabase {
				deleteDatabase(t, owner.RootAdmin, databaseID)
			} else {
				apptest.CreateDatabase(t, owner.RootAdmin, workspace.Id, startPostgresForOnboardingSettings(t))
			}

			assert.Equal(t, []apiclient.OnboardingStep{
				apiclient.OnboardingStepLANGUAGE, apiclient.OnboardingStepSERVERLOSS, apiclient.OnboardingStepCLOUDLOSS,
			}, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)
		})
	}

	t.Run("refuses key acknowledgment when setup choice is pending", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
		pending := getStatus(t, owner.RootAdmin).PendingOnboardingSteps

		response := requestStepCompletion(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY, true)

		requireProblemCode(
			t,
			response.StatusCode(),
			response.Body,
			http.StatusConflict,
			apiclient.ProblemCodeOnboardingStepOutOfOrder,
		)
		assert.Equal(t, pending, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)
	})

	t.Run("returns 409 onboarding_step_out_of_order while an earlier step is pending", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSETUPCHOICE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY)

		response := requestStepCompletion(t, owner.RootAdmin, apiclient.OnboardingStepCLOUDLOSS, true)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusConflict, apiclient.ProblemCodeOnboardingStepOutOfOrder)
		assert.Equal(t, []apiclient.OnboardingStep{
			apiclient.OnboardingStepSERVERLOSS,
			apiclient.OnboardingStepCLOUDLOSS,
		}, getStatus(t, owner.RootAdmin).PendingOnboardingSteps)
	})

	t.Run("succeeds without a change when a completed step is completed again", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepLANGUAGE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSETUPCHOICE)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY)
		completeStep(t, owner.RootAdmin, apiclient.OnboardingStepSERVERLOSS)

		response := requestStepCompletion(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY, true)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, []apiclient.OnboardingStep{apiclient.OnboardingStepCLOUDLOSS},
			getStatus(t, owner.RootAdmin).PendingOnboardingSteps)
	})

	t.Run("returns 400 invalid_request when the completion is not requested", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)

		response := requestStepCompletion(t, owner.RootAdmin, apiclient.OnboardingStepMASTERKEY, false)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusBadRequest, apiclient.ProblemCodeInvalidRequest)
		assert.Contains(t, getStatus(t, owner.RootAdmin).PendingOnboardingSteps, apiclient.OnboardingStepMASTERKEY)
	})

	t.Run("returns 403 when an instance admin who is not root admin completes a step", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)

		response := requestStepCompletion(t, owner.OtherAdmin, apiclient.OnboardingStepMASTERKEY, true)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusForbidden, apiclient.ProblemCodePermissionDenied)
		assert.Contains(t, getStatus(t, owner.RootAdmin).PendingOnboardingSteps, apiclient.OnboardingStepMASTERKEY)
	})

	t.Run("returns 401 unauthenticated without a session", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)

		response, err := owner.App.NewClient(t).CompleteOnboardingStepWithResponse(t.Context(),
			apiclient.OnboardingStepMASTERKEY, apiclient.OnboardingStepCompletion{IsCompleted: true})

		require.NoError(t, err)
		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusUnauthorized, apiclient.ProblemCodeUnauthenticated)
	})
}

func startPostgresForOnboardingSettings(t *testing.T) apiclient.DatabaseSettings {
	t.Helper()
	server := containers.StartPostgres(t, "postgres:16")

	return enginetest.NewDatabaseSettings(t, apiclient.PostgresqlLogicalSettings{
		Host:             server.Host,
		Port:             server.Port,
		Username:         containers.PostgresUsername,
		Password:         new(containers.PostgresPassword),
		Database:         new(containers.PostgresDatabase),
		SslMode:          apiclient.PostgresqlSslModeDisable,
		IncludeSchemas:   []string{},
		ExcludeTables:    []string{},
		ExcludeTableData: []string{},
		CpuCount:         1,
	})
}

func completeStep(t *testing.T, session apptest.Session, step apiclient.OnboardingStep) {
	t.Helper()

	response := requestStepCompletion(t, session, step, true)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

func requestStepCompletion(
	t *testing.T,
	session apptest.Session,
	step apiclient.OnboardingStep,
	isCompleted bool,
) *apiclient.CompleteOnboardingStepResponse {
	t.Helper()

	response, err := session.Client.CompleteOnboardingStepWithResponse(t.Context(), step,
		apiclient.OnboardingStepCompletion{IsCompleted: isCompleted})
	require.NoError(t, err)

	return response
}
