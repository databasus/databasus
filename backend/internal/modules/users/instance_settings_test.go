package users_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestGetInstanceSettings(t *testing.T) {
	t.Parallel()

	t.Run("returns the defaults of a new instance with registration closed and the second factor off",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t, apptest.WithDefaultInstanceSettings())
			admin := app.CreateAdmin(t)

			response, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())

			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
			assert.False(t, response.JSON200.IsAllowExternalRegistrations)
			assert.True(t, response.JSON200.IsAllowMemberInvitations)
			assert.True(t, response.JSON200.IsMemberAllowedToCreateWorkspaces)
			assert.Equal(t, apiclient.TwoFactorRequirementOFF, response.JSON200.TwoFactorRequirement)
			assert.True(t, response.JSON200.IsEmailConfigured)
		})

	t.Run("returns the settings to a member", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		member := app.CreateNonAdminUser(t, app.CreateAdmin(t))

		response, err := member.Client.GetInstanceSettingsWithResponse(t.Context())

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
	})

	t.Run("reports no mail server when the operator configured none", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithoutMailServer())
		admin := app.CreateAdmin(t)

		response, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.False(t, response.JSON200.IsEmailConfigured)
	})

	t.Run("reports whether the operator set DATABASUS_URL", func(t *testing.T) {
		t.Parallel()

		withoutURL := apptest.New(t).CreateAdmin(t)
		withURL := apptest.New(t, apptest.WithPublicURL("https://databasus.example.com")).CreateAdmin(t)

		responseWithoutURL, err := withoutURL.Client.GetInstanceSettingsWithResponse(t.Context())
		require.NoError(t, err)
		responseWithURL, err := withURL.Client.GetInstanceSettingsWithResponse(t.Context())
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, responseWithoutURL.StatusCode(), string(responseWithoutURL.Body))
		require.Equal(t, http.StatusOK, responseWithURL.StatusCode(), string(responseWithURL.Body))
		assert.False(t, responseWithoutURL.JSON200.IsPublicUrlConfigured)
		assert.True(t, responseWithURL.JSON200.IsPublicUrlConfigured)
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)

		response, err := app.NewClient(t).GetInstanceSettingsWithResponse(t.Context())

		require.NoError(t, err)
		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})
}

func TestUpdateInstanceSettings(t *testing.T) {
	t.Parallel()
	for _, installationType := range []string{"desktop-arm64-rpm", "server-x64-docker"} {
		t.Run("keeps the running installation type on "+installationType, func(t *testing.T) {
			t.Parallel()
			application := apptest.New(
				t,
				apptest.WithInstallationType(installationType),
				apptest.WithDefaultInstanceSettings(),
			)
			admin := application.CreateAdmin(t)
			require.Equal(t, installationType, getSignInOptions(t, application).InstallationType)
			var saved *apiclient.UpdateInstanceSettingsResponse
			if installationType == "server-x64-docker" {
				body := bytes.NewBufferString(
					`{"isAllowExternalRegistrations":true,"isAllowMemberInvitations":true,"isMemberAllowedToCreateWorkspaces":true,"twoFactorRequirement":"OFF","installationType":"desktop-x64-windows"}`,
				)
				response, err := admin.Client.UpdateInstanceSettingsWithBodyWithResponse(
					t.Context(),
					"application/json",
					body,
				)
				require.NoError(t, err)
				saved = response
			} else {
				saved = updateInstanceSettings(t, admin.Client, openRegistrationSettingsUpdate())
			}

			require.Equal(t, http.StatusOK, saved.StatusCode(), string(saved.Body))
			require.Equal(t, installationType, saved.JSON200.InstallationType)
			require.True(t, saved.JSON200.IsAllowExternalRegistrations)
			read, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
			require.NoError(t, err)
			require.Equal(t, saved.JSON200, read.JSON200)
		})
	}

	t.Run("replaces the settings and reads them back when an admin updates them", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		response := updateInstanceSettings(t, admin.Client, apiclient.InstanceSettingsUpdate{
			IsAllowExternalRegistrations:      false,
			IsAllowMemberInvitations:          false,
			IsMemberAllowedToCreateWorkspaces: false,
			TwoFactorRequirement:              apiclient.TwoFactorRequirementEMAIL,
		})

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.False(t, response.JSON200.IsAllowExternalRegistrations)
		assert.False(t, response.JSON200.IsAllowMemberInvitations)
		assert.False(t, response.JSON200.IsMemberAllowedToCreateWorkspaces)
		assert.Equal(t, apiclient.TwoFactorRequirementEMAIL, response.JSON200.TwoFactorRequirement)

		readSettings, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
		require.NoError(t, err)
		assert.Equal(t, apiclient.TwoFactorRequirementEMAIL, readSettings.JSON200.TwoFactorRequirement)
		assert.False(t, readSettings.JSON200.IsAllowExternalRegistrations)
	})

	t.Run("returns 403 permission_denied and keeps the settings when a member updates them", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		twoFactorUpdate := openRegistrationSettingsUpdate()
		twoFactorUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementEMAIL

		response := updateInstanceSettings(t, member.Client, twoFactorUpdate)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)

		readSettings, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
		require.NoError(t, err)
		assert.Equal(t, apiclient.TwoFactorRequirementOFF, readSettings.JSON200.TwoFactorRequirement)
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)

		response := updateInstanceSettings(t, app.NewClient(t), openRegistrationSettingsUpdate())

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})

	t.Run("returns 400 when the body is not json", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		request, err := http.NewRequestWithContext(t.Context(), http.MethodPut, app.URL+"/api/v1/instance-settings",
			http.NoBody)
		require.NoError(t, err)
		request.AddCookie(&http.Cookie{Name: apiclient.SessionCookieName, Value: admin.Token})
		request.Header.Set("Content-Type", "application/json")

		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		_ = response.Body.Close()

		assert.Equal(t, http.StatusBadRequest, response.StatusCode)
	})

	t.Run("keeps the mail server answer when the request carries it", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		request, err := http.NewRequestWithContext(t.Context(), http.MethodPut, app.URL+"/api/v1/instance-settings",
			jsonBody(t, `{"isAllowExternalRegistrations":true,"isAllowMemberInvitations":true,`+
				`"isMemberAllowedToCreateWorkspaces":true,"twoFactorRequirement":"OFF","isEmailConfigured":false}`))
		require.NoError(t, err)
		request.AddCookie(&http.Cookie{Name: apiclient.SessionCookieName, Value: admin.Token})
		request.Header.Set("Content-Type", "application/json")

		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		_ = response.Body.Close()
		require.Equal(t, http.StatusOK, response.StatusCode)

		readSettings, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
		require.NoError(t, err)
		assert.True(t, readSettings.JSON200.IsEmailConfigured)
	})

	t.Run("records the old and the new value of each changed switch in the audit log", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		closedRegistration := openRegistrationSettingsUpdate()
		closedRegistration.IsAllowExternalRegistrations = false

		response := updateInstanceSettings(t, admin.Client, closedRegistration)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Contains(t, listGlobalAuditMessages(t, admin), "isAllowExternalRegistrations: true -> false")
	})

	t.Run("records nothing in the audit log when no switch changes", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		auditMessagesBefore := listGlobalAuditMessages(t, admin)

		response := updateInstanceSettings(t, admin.Client, openRegistrationSettingsUpdate())

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Len(t, listGlobalAuditMessages(t, admin), len(auditMessagesBefore))
	})
}

func TestTwoFactorSetting(t *testing.T) {
	t.Parallel()

	t.Run("refuses to turn the second factor on and names the mail server when there is none", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithoutMailServer())
		admin := app.CreateAdmin(t)
		twoFactorUpdate := openRegistrationSettingsUpdate()
		twoFactorUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementEMAIL

		response := updateInstanceSettings(t, admin.Client, twoFactorUpdate)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
			apiclient.ProblemCodeEmailNotConfigured)
		assert.Contains(t, response.ApplicationproblemJSON409.Detail, "mail server")
	})

	t.Run("refuses to turn the second factor on and names the admin whose address is not usable",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t)
			admin := app.CreateAdmin(t)
			placeholderAdmin := app.CreateNonAdminUser(t, admin)
			app.ExecuteSQL(t, "UPDATE users SET role = 'ADMIN', email = 'admin' WHERE id = ?", placeholderAdmin.UserID)
			twoFactorUpdate := openRegistrationSettingsUpdate()
			twoFactorUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementEMAIL

			response := updateInstanceSettings(t, admin.Client, twoFactorUpdate)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
				apiclient.ProblemCodeAdminEmailMissing)
			assert.Contains(t, response.ApplicationproblemJSON409.Detail, `"admin"`)

			readSettings, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
			require.NoError(t, err)
			assert.Equal(t, apiclient.TwoFactorRequirementOFF, readSettings.JSON200.TwoFactorRequirement)
		})

	t.Run("turns the second factor on when the admin without a usable address is deactivated", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		placeholderAdmin := app.CreateNonAdminUser(t, admin)
		app.ExecuteSQL(t, "UPDATE users SET role = 'ADMIN', email = 'admin', status = 'INACTIVE' WHERE id = ?",
			placeholderAdmin.UserID)
		twoFactorUpdate := openRegistrationSettingsUpdate()
		twoFactorUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementEMAIL

		response := updateInstanceSettings(t, admin.Client, twoFactorUpdate)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
	})

	t.Run("lets an admin turn the second factor off after the mail server is gone", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithoutMailServer())
		admin := app.CreateAdmin(t)
		requireTwoFactorAfterMailServerLoss(t, app, admin)

		response := updateInstanceSettings(t, admin.Client, openRegistrationSettingsUpdate())

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, apiclient.TwoFactorRequirementOFF, response.JSON200.TwoFactorRequirement)
	})

	t.Run("requires the authenticator app method on an instance without a mail server", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithoutMailServer())
		admin := app.CreateAdmin(t)
		appUpdate := openRegistrationSettingsUpdate()
		appUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementAUTHENTICATORAPP

		response := updateInstanceSettings(t, admin.Client, appUpdate)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, apiclient.TwoFactorRequirementAUTHENTICATORAPP, response.JSON200.TwoFactorRequirement)
		assert.Contains(t, listGlobalAuditMessages(t, admin), "twoFactorRequirement: OFF -> AUTHENTICATOR_APP")
	})

	t.Run("refuses moving from the authenticator app to the emailed code without a mail server", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithoutMailServer())
		admin := app.CreateAdmin(t)
		appUpdate := openRegistrationSettingsUpdate()
		appUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementAUTHENTICATORAPP
		require.Equal(t, http.StatusOK, updateInstanceSettings(t, admin.Client, appUpdate).StatusCode())
		emailUpdate := openRegistrationSettingsUpdate()
		emailUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementEMAIL

		response := updateInstanceSettings(t, admin.Client, emailUpdate)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
			apiclient.ProblemCodeEmailNotConfigured)
		readSettings, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
		require.NoError(t, err)
		assert.Equal(t, apiclient.TwoFactorRequirementAUTHENTICATORAPP, readSettings.JSON200.TwoFactorRequirement)
	})

	t.Run("returns 400 when the requirement is not a known method", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		unknownUpdate := openRegistrationSettingsUpdate()
		unknownUpdate.TwoFactorRequirement = "SMS"

		response := updateInstanceSettings(t, admin.Client, unknownUpdate)

		require.Equal(t, http.StatusBadRequest, response.StatusCode(), string(response.Body))
	})

	t.Run("keeps a session working when the method changes", func(t *testing.T) {
		t.Parallel()

		app, admin := newTwoFactorApp(t)
		member := app.CreateNonAdminUser(t, admin)
		appUpdate := openRegistrationSettingsUpdate()
		appUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementAUTHENTICATORAPP

		response := updateInstanceSettings(t, admin.Client, appUpdate)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		readUser := getUser(t, member.Client, member.UserID)
		require.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
	})

	t.Run("keeps a session that predates the switch working", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		twoFactorUpdate := openRegistrationSettingsUpdate()
		twoFactorUpdate.TwoFactorRequirement = apiclient.TwoFactorRequirementEMAIL
		require.Equal(t, http.StatusOK, updateInstanceSettings(t, admin.Client, twoFactorUpdate).StatusCode())

		response := getUser(t, member.Client, member.UserID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
	})
}

func TestSignUpWithClosedRegistration(t *testing.T) {
	t.Parallel()

	t.Run("returns 403 registration_closed for a second account on a fresh instance", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithDefaultInstanceSettings())
		admin := app.CreateAdmin(t)

		response := signUp(t, app, apptest.NewTestEmail("stranger"), apptest.TestPassword, "Stranger")

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodeRegistrationClosed)
		userPage := requireUserPage(t, admin.Client, &apiclient.ListUsersParams{Limit: nil, After: nil, Query: nil})
		assert.Len(t, userPage.Items, 1)
	})

	t.Run("makes the first account the admin on a fresh instance", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithDefaultInstanceSettings())

		admin := app.SignUp(t, apptest.NewTestEmail("owner"))

		readUser := getUser(t, admin.Client, admin.UserID)
		require.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
		assert.Equal(t, apiclient.UserRoleADMIN, readUser.JSON200.Role)
	})

	t.Run("makes the new account a member after the admin opens registration", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithDefaultInstanceSettings())
		admin := app.CreateAdmin(t)
		require.Equal(t, http.StatusOK,
			updateInstanceSettings(t, admin.Client, openRegistrationSettingsUpdate()).StatusCode())

		response := signUp(t, app, apptest.NewTestEmail("visitor"), apptest.TestPassword, "Visitor")

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		readUser := getUser(
			t,
			app.NewSessionClient(t, apiclient.GetSessionToken(t, response.HTTPResponse)),
			response.JSON201.UserId,
		)
		require.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
		assert.Equal(t, apiclient.UserRoleMEMBER, readUser.JSON200.Role)
	})
}
