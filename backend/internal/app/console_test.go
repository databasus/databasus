package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/totp"
	"databasus-backend/internal/modules/users"
)

const (
	consolePassword = "console-password-123"
	rotatedPassword = "rotated-password-456"
)

func TestRunConsoleCommand(t *testing.T) {
	t.Run("preserves the generated password and session after repeated creation", func(t *testing.T) {
		testApp := newTestApp(t)
		serverURL := newConsoleTestServer(t, testApp)
		command := ConsoleCommand{
			Kind: ConsoleCommandCreateUser, Email: newConsoleEmail(), Role: "admin", ShouldGeneratePassword: true,
		}

		output, err := testApp.RunConsoleCommand(t.Context(), command)
		require.NoError(t, err)

		confirmation, password, hasPassword := strings.Cut(output, "\nPassword: ")
		require.True(t, hasPassword && password != "")
		name, _, _ := strings.Cut(command.Email, "@")
		hasName := strings.Contains(confirmation, "Name: "+name)
		assert.True(t, hasName && strings.Contains(confirmation, "administrator of this instance"))

		session := signInWithCredentials(
			t,
			serverURL,
			apiclient.SignInRequest{Email: command.Email, Password: &password},
		)

		repeated, err := testApp.RunConsoleCommand(t.Context(), command)
		require.NoError(t, err)

		assert.True(t, strings.Contains(repeated, "Nothing changed") && !strings.Contains(repeated, "Password:"))
		hasSecret := strings.Contains(repeated, password)
		assert.False(t, hasSecret)

		profile, err := session.client.GetUserWithResponse(t.Context(), session.userID)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, profile.StatusCode())

		require.NoError(t, signIn(t, apiclient.New(t, serverURL), command.Email, password))

		events, err := session.client.ListAuditEventsWithResponse(t.Context(), &apiclient.ListAuditEventsParams{})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, events.StatusCode())
		assert.False(t, bytes.Contains(events.Body, []byte(password)))
	})

	t.Run("issues a personal token only when the account is active", func(t *testing.T) {
		t.Setenv("IS_DISABLE_ANONYMOUS_TELEMETRY", "false")
		testApp := newTestApp(t)
		serverURL := newConsoleTestServer(t, testApp)
		admin := signInConsoleSession(t, serverURL, createConsoleAdministrator(t, testApp))
		email := newConsoleEmail()
		command := ConsoleCommand{Kind: ConsoleCommandCreateAPIToken, Email: email}

		missing, err := testApp.RunConsoleCommand(t.Context(), command)
		require.ErrorContains(t, err, "no user")

		hasMissingUserToken := missing != ""
		assert.False(t, hasMissingUserToken)

		confirmation, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{
			Kind: ConsoleCommandCreateUser, Email: email, Name: "Alex", Role: "member", Password: consolePassword,
		})
		require.NoError(t, err)
		assert.Contains(t, confirmation, "Name: Alex")

		member := signInConsoleSession(t, serverURL, email)

		token, err := testApp.RunConsoleCommand(t.Context(), command)
		require.NoError(t, err)

		var hasIssuedToken bool
		query := testApp.db.WithContext(t.Context()).Raw("SELECT was_api_token_issued FROM telemetry")
		require.NoError(t, query.Scan(&hasIssuedToken).Error)
		assert.True(t, hasIssuedToken)

		bearer := apiclient.New(t, serverURL, apiclient.WithBearer(token))
		profile, err := bearer.GetUserWithResponse(t.Context(), member.userID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, profile.StatusCode())

		list, err := member.client.ListApiTokensWithResponse(t.Context(), nil)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, list.StatusCode())
		require.Len(t, list.JSON200.Items, 1)
		assert.Equal(t, "CLI", list.JSON200.Items[0].Name)

		events, err := admin.client.ListAuditEventsWithResponse(t.Context(), &apiclient.ListAuditEventsParams{})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, events.StatusCode())

		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))
		assert.False(t, strings.Contains(string(events.Body), token) || strings.Contains(string(events.Body), digest))

		hasHostEvent := false
		for _, event := range events.JSON200.Items {
			if event.Message == "API token created from the host console: "+email {
				hasHostEvent = true
				assert.Nil(t, event.Author)
			}
		}

		assert.True(t, hasHostEvent)

		deactivated, err := admin.client.DeactivateUserWithResponse(t.Context(), member.userID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, deactivated.StatusCode())

		inactive, err := testApp.RunConsoleCommand(t.Context(), command)
		require.ErrorContains(t, err, "inactive")

		hasInactiveUserToken := inactive != ""
		assert.False(t, hasInactiveUserToken)

		activated, err := admin.client.ActivateUserWithResponse(t.Context(), member.userID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, activated.StatusCode())

		reactivated := signInConsoleSession(t, serverURL, email)

		after, err := reactivated.client.ListApiTokensWithResponse(t.Context(), nil)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, after.StatusCode())

		require.Len(t, after.JSON200.Items, 1)
		assert.Equal(t, list.JSON200.Items[0].Id, after.JSON200.Items[0].Id)
	})

	t.Run("creates the bootstrap administrator on an instance without users", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		email := newConsoleEmail()

		output, err := createConsoleUser(t, testApp, email, consolePassword, "admin")

		require.NoError(t, err)
		assert.Contains(t, output, "Created account "+email+" with the ADMIN role.")
		assert.Contains(t, output, "It is the administrator of this instance.")
		assert.True(t, hasAuditRecordContaining(t, testApp,
			"Account created from the host console: "+email+" (role "+string(users.RoleAdmin)+")"))
		assert.True(t, hasAuditRecordContaining(t, testApp, "First account on the instance now administers it: "+email))
		assert.Contains(t, getAdminLine(t, testApp, email), "bootstrap administrator")
		require.NoError(t, signIn(t, client, email, consolePassword))

		signUpResponse, err := requestSignUp(t.Context(), client, newConsoleEmail())
		require.NoError(t, err)
		assert.Equal(t, http.StatusForbidden, signUpResponse.StatusCode(), string(signUpResponse.Body))
		assert.Nil(t, testApp.backgroundGroup)
	})

	t.Run("refuses a member as the first user and creates nothing", func(t *testing.T) {
		testApp := newTestApp(t)

		_, err := createConsoleUser(t, testApp, newConsoleEmail(), consolePassword, "member")

		require.ErrorContains(t, err, "create it with the admin role")
		assert.Zero(t, countUsers(t, testApp))
	})

	t.Run("leaves one bootstrap administrator when a sign-up claims the instance at the same time", func(t *testing.T) {
		for range 5 {
			testApp := newTestApp(t)
			client := newConsoleTestClient(t, testApp)
			consoleEmail := newConsoleEmail()
			signedUpEmail := newConsoleEmail()

			var (
				start        sync.WaitGroup
				done         sync.WaitGroup
				consoleError error
				signUpError  error
				signUpStatus int
			)
			start.Add(1)
			done.Add(2)

			go func() {
				defer done.Done()
				start.Wait()
				_, consoleError = createConsoleUser(t, testApp, consoleEmail, consolePassword, "admin")
			}()
			go func() {
				defer done.Done()
				start.Wait()
				response, err := requestSignUp(t.Context(), client, signedUpEmail)
				signUpError = err
				if err == nil {
					signUpStatus = response.StatusCode()
				}
			}()

			start.Done()
			done.Wait()

			require.NoError(t, consoleError)
			require.NoError(t, signUpError)
			// The sign-up that loses the claim meets the closed registration of a fresh instance.
			require.Contains(t, []int{http.StatusCreated, http.StatusForbidden}, signUpStatus)
			assert.Equal(t, 1, countBootstrapAdministrators(t, testApp))
			assert.Contains(t, getAdminLine(t, testApp, consoleEmail), "| active")
		}
	})

	t.Run("creates an ordinary administrator on an instance with users", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		signUp(t, client, newConsoleEmail())
		email := newConsoleEmail()

		output, err := createConsoleUser(t, testApp, email, consolePassword, "ADMIN")

		require.NoError(t, err)
		assert.NotContains(t, output, "administrator of this instance")
		assert.NotContains(t, getAdminLine(t, testApp, email), "bootstrap administrator")
		assert.False(
			t,
			hasAuditRecordContaining(t, testApp, "First account on the instance now administers it: "+email),
		)
		require.NoError(t, signIn(t, client, email, consolePassword))
	})

	t.Run("creates a member while external registration is closed", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		signUp(t, client, newConsoleEmail())
		executeSQL(
			t,
			SQLExecutionSpec{
				App:       testApp,
				Statement: "UPDATE users_settings SET is_allow_external_registrations = FALSE",
			},
		)
		email := newConsoleEmail()

		output, err := createConsoleUser(t, testApp, email, consolePassword, "member")

		require.NoError(t, err)
		assert.Contains(t, output, "with the MEMBER role")
		require.NoError(t, signIn(t, client, email, consolePassword))
	})

	t.Run("creates an account and keeps a live workspace invitation", func(t *testing.T) {
		testApp := newTestApp(t)
		serverURL := newConsoleTestServer(t, testApp)
		signUpResponse, err := requestSignUp(t.Context(), apiclient.New(t, serverURL), newConsoleEmail())
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, signUpResponse.StatusCode(), string(signUpResponse.Body))
		adminClient := apiclient.New(
			t,
			serverURL,
			apiclient.WithSessionCookie(apiclient.GetSessionToken(t, signUpResponse.HTTPResponse)),
		)
		workspaceID := createConsoleWorkspaceWithInvitation(t, adminClient)

		email := newConsoleEmail()

		_, err = createConsoleUser(t, testApp, email, consolePassword, "member")

		require.NoError(t, err)
		require.NoError(t, signIn(t, apiclient.New(t, serverURL), email, consolePassword))
		listResponse, err := adminClient.ListWorkspaceInvitationsWithResponse(t.Context(),
			&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: workspaceID, Limit: nil, After: nil})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, listResponse.StatusCode(), string(listResponse.Body))
		assert.Len(t, listResponse.JSON200.Items, 1)
	})

	t.Run("names the user after the local part when the name is omitted", func(t *testing.T) {
		testApp := newTestApp(t)
		localPart := "ops-" + uuid.NewString()[:8]
		email := localPart + "@example.com"

		_, err := createConsoleUser(t, testApp, email, consolePassword, "admin")

		require.NoError(t, err)
		user, isFound, err := testApp.usersModule.GetUserByEmail(t.Context(), email)
		require.NoError(t, err)
		require.True(t, isFound)
		assert.Equal(t, localPart, user.Name)
	})

	t.Run("refuses invalid input and creates nothing", func(t *testing.T) {
		testApp := newTestApp(t)

		testCases := []struct {
			name          string
			email         string
			password      string
			role          string
			expectedError string
		}{
			{"not an email address", "ops", consolePassword, "admin", "not a valid email address"},
			{"seven-character password", newConsoleEmail(), "seven77", "admin", "at least 8 characters"},
			{"missing role", newConsoleEmail(), consolePassword, "", "admin or member"},
			{"unknown role", newConsoleEmail(), consolePassword, "owner", "admin or member"},
		}

		for _, testCase := range testCases {
			_, err := createConsoleUser(t, testApp, testCase.email, testCase.password, testCase.role)

			require.ErrorContains(t, err, testCase.expectedError, testCase.name)
		}

		assert.Zero(t, countUsers(t, testApp))
	})

	t.Run("changes nothing when run again for the same user", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		email := createConsoleAdministrator(t, testApp)
		auditRecordCount := countAuditRecords(t, testApp)

		output, err := createConsoleUser(t, testApp, email, "another-password-456", "admin")

		require.NoError(t, err)
		assert.Contains(t, output, "Nothing changed, and its password was not changed.")
		assert.Equal(t, auditRecordCount, countAuditRecords(t, testApp))
		require.NoError(t, signIn(t, client, email, consolePassword))
		require.Error(t, signIn(t, client, email, "another-password-456"))
	})

	t.Run("refuses and changes nothing when the user exists in another state", func(t *testing.T) {
		testApp := newTestApp(t)
		createConsoleAdministrator(t, testApp)

		testCases := []struct {
			name          string
			requestedRole string
			insertedState string
		}{
			{"member asked to become an administrator", "admin", "role = 'MEMBER', status = 'ACTIVE'"},
			{"deactivated user", "member", "role = 'MEMBER', status = 'INACTIVE'"},
			{"administrator without a password", "admin", "role = 'ADMIN', status = 'ACTIVE', hashed_password = NULL"},
		}

		for _, testCase := range testCases {
			email := newConsoleEmail()
			_, err := createConsoleUser(t, testApp, email, consolePassword, "member")
			require.NoError(t, err)
			executeSQL(t, SQLExecutionSpec{
				App:       testApp,
				Statement: "UPDATE users SET " + testCase.insertedState + " WHERE email = ?",
				Values:    []any{email},
			})
			storedStateBefore := readStoredState(t, testApp, email)

			_, err = createConsoleUser(t, testApp, email, rotatedPassword, testCase.requestedRole)

			require.ErrorContains(t, err, "already exists", testCase.name)
			assert.Equal(t, storedStateBefore, readStoredState(t, testApp, email), testCase.name)
		}
	})

	t.Run("prints neither the password nor its hash in any outcome", func(t *testing.T) {
		testApp := newTestApp(t)
		email := newConsoleEmail()

		createdOutput, err := createConsoleUser(t, testApp, email, consolePassword, "admin")
		require.NoError(t, err)
		rerunOutput, err := createConsoleUser(t, testApp, email, rotatedPassword, "admin")
		require.NoError(t, err)
		_, refusal := createConsoleUser(t, testApp, newConsoleEmail(), rotatedPassword, "owner")
		require.Error(t, refusal)

		storedHash := readStoredState(t, testApp, email).HashedPassword
		for _, output := range []string{createdOutput, rerunOutput, refusal.Error()} {
			assert.NotContains(t, output, consolePassword)
			assert.NotContains(t, output, rotatedPassword)
			assert.NotContains(t, output, storedHash)
			assert.NotContains(t, output, "$2a$")
		}
	})

	t.Run(
		"resets the password so only the new one signs in, ends the sessions and records the change",
		func(t *testing.T) {
			testApp := newTestApp(t)
			serverURL := newConsoleTestServer(t, testApp)
			client := apiclient.New(t, serverURL)
			email := createConsoleAdministrator(t, testApp)
			session := signInConsoleSession(t, serverURL, email)

			_, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{
				Kind: ConsoleCommandResetPassword, Email: email, NewPassword: rotatedPassword,
			})

			require.NoError(t, err)
			requireConsoleSessionEnded(t, session)
			require.NoError(t, signIn(t, client, email, rotatedPassword))
			require.Error(t, signIn(t, client, email, consolePassword))
			assert.Equal(t, int64(1), countPasswordChangeRecords(t, testApp, email))
			assert.Nil(t, testApp.backgroundGroup)
		},
	)

	t.Run("refuses a reset to a password shorter than 8 characters", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		email := createConsoleAdministrator(t, testApp)

		_, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{
			Kind: ConsoleCommandResetPassword, Email: email, NewPassword: "seven77",
		})

		require.ErrorContains(t, err, "at least 8 characters")
		require.NoError(t, signIn(t, client, email, consolePassword))
	})

	t.Run("sets the password of the user that still holds the placeholder address", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		email := createConsoleAdministrator(t, testApp)
		executeSQL(t, SQLExecutionSpec{
			App: testApp, Statement: "UPDATE users SET email = 'admin' WHERE email = ?", Values: []any{email},
		})

		_, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{
			Kind: ConsoleCommandResetPassword, Email: "admin", NewPassword: rotatedPassword,
		})

		require.NoError(t, err)
		require.NoError(t, signIn(t, client, "admin", rotatedPassword))
	})

	t.Run("returns an error and changes no user when the address is unknown", func(t *testing.T) {
		testApp := newTestApp(t)
		client := newConsoleTestClient(t, testApp)
		email := createConsoleAdministrator(t, testApp)

		_, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{
			Kind: ConsoleCommandResetPassword, Email: newConsoleEmail(), NewPassword: rotatedPassword,
		})

		require.Error(t, err)
		require.NoError(t, signIn(t, client, email, consolePassword))
	})

	t.Run("switches the second factor off and records it in the audit log", func(t *testing.T) {
		testApp := newTestApp(t)
		executeSQL(
			t,
			SQLExecutionSpec{
				App:       testApp,
				Statement: "INSERT INTO users_settings (two_factor_requirement) VALUES ('EMAIL')",
			},
		)

		output, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{Kind: ConsoleCommandDisableTwoFactor})

		require.NoError(t, err)
		assert.Contains(t, output, "Two-factor authentication is now off")
		assert.Equal(t, "OFF", getTwoFactorRequirement(t, testApp))
		assert.True(
			t,
			hasAuditRecordContaining(
				t,
				testApp,
				"twoFactorRequirement: EMAIL -> OFF (switched off from the host console)",
			),
		)
		assert.Nil(t, testApp.backgroundGroup)
	})

	t.Run("reports no change when the second factor is already off", func(t *testing.T) {
		testApp := newTestApp(t)

		output, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{Kind: ConsoleCommandDisableTwoFactor})

		require.NoError(t, err)
		assert.Contains(t, output, "Two-factor authentication was already off")
		assert.False(t, hasAuditRecordContaining(t, testApp, "twoFactorRequirement"))
	})

	t.Run("resets the authenticator app of an account and records it without an author", func(t *testing.T) {
		testApp := newTestApp(t)
		serverURL := newConsoleTestServer(t, testApp)
		email := createConsoleAdministrator(t, testApp)
		session := connectConsoleAuthenticatorApp(t, serverURL, email)

		output, err := testApp.RunConsoleCommand(t.Context(),
			ConsoleCommand{Kind: ConsoleCommandResetTwoFactor, Email: email})

		require.NoError(t, err)
		assert.Contains(t, output, "are removed")
		requireConsoleSessionEnded(t, session)
		assert.Equal(t, "COMPLETED", getSignInOutcome(t, apiclient.New(t, serverURL), email))
		assert.True(t, hasAuthorlessAuditRecord(t, testApp,
			"Authenticator app reset from the host console: "+email))
	})

	t.Run("reports no change and keeps the sessions for an account without an authenticator app", func(t *testing.T) {
		testApp := newTestApp(t)
		serverURL := newConsoleTestServer(t, testApp)
		email := createConsoleAdministrator(t, testApp)
		session := signInConsoleSession(t, serverURL, email)
		auditRecordCount := countAuditRecords(t, testApp)

		output, err := testApp.RunConsoleCommand(t.Context(),
			ConsoleCommand{Kind: ConsoleCommandResetTwoFactor, Email: email})

		require.NoError(t, err)
		assert.Contains(t, output, "Nothing changed")
		assert.Equal(t, auditRecordCount, countAuditRecords(t, testApp))
		readUser, err := session.client.GetUserWithResponse(t.Context(), session.userID)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
	})

	t.Run("returns an error for an unknown address when resetting an authenticator app", func(t *testing.T) {
		testApp := newTestApp(t)
		createConsoleAdministrator(t, testApp)
		auditRecordCount := countAuditRecords(t, testApp)

		_, err := testApp.RunConsoleCommand(t.Context(),
			ConsoleCommand{Kind: ConsoleCommandResetTwoFactor, Email: newConsoleEmail()})

		require.Error(t, err)
		assert.Equal(t, auditRecordCount, countAuditRecords(t, testApp))
	})

	t.Run("keeps asking a user with an app for its code after the second factor is switched off", func(t *testing.T) {
		testApp := newTestApp(t)
		serverURL := newConsoleTestServer(t, testApp)
		email := createConsoleAdministrator(t, testApp)
		connectConsoleAuthenticatorApp(t, serverURL, email)
		executeSQL(t, SQLExecutionSpec{
			App:       testApp,
			Statement: "UPDATE users_settings SET two_factor_requirement = 'EMAIL'",
		})

		_, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{Kind: ConsoleCommandDisableTwoFactor})

		require.NoError(t, err)
		assert.Equal(t, "AUTHENTICATOR_CODE_REQUIRED", getSignInOutcome(t, apiclient.New(t, serverURL), email))
	})

	t.Run("lists the administrators unmasked, marks the bootstrap one and leaves members out", func(t *testing.T) {
		testApp := newTestApp(t)
		bootstrapEmail := createConsoleAdministrator(t, testApp)
		ordinaryEmail := createConsoleAdministrator(t, testApp)
		deactivatedEmail := createConsoleAdministrator(t, testApp)
		executeSQL(t, SQLExecutionSpec{
			App:       testApp,
			Statement: "UPDATE users SET status = 'INACTIVE' WHERE email = ?",
			Values:    []any{deactivatedEmail},
		})
		memberEmail := newConsoleEmail()
		_, err := createConsoleUser(t, testApp, memberEmail, consolePassword, "member")
		require.NoError(t, err)

		output, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{Kind: ConsoleCommandListAdmins})

		require.NoError(t, err)
		assert.NotContains(t, output, memberEmail)
		assert.NotContains(t, output, "$2a$")
		assert.Contains(t, getLineFor(t, output, bootstrapEmail), "| active | bootstrap administrator")
		assert.NotContains(t, getLineFor(t, output, ordinaryEmail), "bootstrap administrator")
		assert.Contains(t, getLineFor(t, output, ordinaryEmail), "| active")
		assert.Contains(t, getLineFor(t, output, deactivatedEmail), "| inactive")
		assert.Nil(t, testApp.backgroundGroup)
	})

	t.Run("lists no administrator on an instance without users", func(t *testing.T) {
		testApp := newTestApp(t)

		output, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{Kind: ConsoleCommandListAdmins})

		require.NoError(t, err)
		assert.Equal(t, "This instance has no administrator: no account has been created on it yet.", output)
	})
}

func createConsoleAdministrator(t *testing.T, testApp *App) string {
	t.Helper()

	email := newConsoleEmail()

	_, err := createConsoleUser(t, testApp, email, consolePassword, "admin")
	require.NoError(t, err)

	return email
}

func createConsoleUser(t *testing.T, testApp *App, email, password, role string) (string, error) {
	t.Helper()

	return testApp.RunConsoleCommand(t.Context(), ConsoleCommand{
		Kind: ConsoleCommandCreateUser, Email: email, Password: password, Role: role,
	})
}

func createConsoleWorkspaceWithInvitation(t *testing.T, adminClient *apiclient.ClientWithResponses) uuid.UUID {
	t.Helper()

	workspaceResponse, err := adminClient.CreateWorkspaceWithResponse(t.Context(),
		apiclient.WorkspaceCreate{Name: "Invited"})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, workspaceResponse.StatusCode(), string(workspaceResponse.Body))

	invitationResponse, err := adminClient.CreateWorkspaceInvitationWithResponse(t.Context(),
		apiclient.WorkspaceInvitationCreation{
			WorkspaceId:   workspaceResponse.JSON201.Id,
			Role:          apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			TemporaryName: "Guest",
			Email:         nil,
		})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, invitationResponse.StatusCode(), string(invitationResponse.Body))

	return workspaceResponse.JSON201.Id
}

func newConsoleEmail() string {
	return "console-" + strings.ReplaceAll(uuid.NewString(), "-", "") + "@databasus.local"
}

// newConsoleTestClient serves the application's handler, so a test signs in the way a user does.
func newConsoleTestClient(t *testing.T, testApp *App) *apiclient.ClientWithResponses {
	t.Helper()

	return apiclient.New(t, newConsoleTestServer(t, testApp))
}

func newConsoleTestServer(t *testing.T, testApp *App) string {
	t.Helper()

	handler, err := testApp.NewHandler()
	require.NoError(t, err)

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server.URL
}

type consoleSession struct {
	client *apiclient.ClientWithResponses
	userID uuid.UUID
}

func signInConsoleSession(t *testing.T, serverURL, email string) consoleSession {
	t.Helper()

	password := consolePassword

	return signInWithCredentials(t, serverURL, apiclient.SignInRequest{
		Email: email, Password: &password, CloudflareTurnstileToken: nil,
	})
}

func signInWithCredentials(t *testing.T, serverURL string, credentials apiclient.SignInRequest) consoleSession {
	t.Helper()

	signedIn, err := apiclient.New(t, serverURL).SignInWithResponse(t.Context(), credentials)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, signedIn.StatusCode(), string(signedIn.Body))
	completed, err := signedIn.JSON200.AsSignInCompleted()
	require.NoError(t, err)

	return consoleSession{
		client: apiclient.New(
			t,
			serverURL,
			apiclient.WithSessionCookie(apiclient.GetSessionToken(t, signedIn.HTTPResponse)),
		),
		userID: completed.UserId,
	}
}

func requireConsoleSessionEnded(t *testing.T, session consoleSession) {
	t.Helper()

	readUser, err := session.client.GetUserWithResponse(t.Context(), session.userID)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, readUser.StatusCode(), string(readUser.Body))
}

func connectConsoleAuthenticatorApp(t *testing.T, serverURL, email string) consoleSession {
	t.Helper()

	session := signInConsoleSession(t, serverURL, email)
	client := session.client

	startedSetup, err := client.StartAuthenticatorAppSetupWithResponse(t.Context(), session.userID,
		apiclient.SecondFactorProof{Code: nil})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, startedSetup.StatusCode(), string(startedSetup.Body))
	code, err := totp.ComputeCode(startedSetup.JSON201.Secret, totp.GetStep(time.Now()))
	require.NoError(t, err)

	confirmedSetup, err := client.ConfirmAuthenticatorAppSetupWithResponse(t.Context(), session.userID,
		startedSetup.JSON201.AuthenticatorAppSetupId, apiclient.AuthenticatorAppCode{Code: &code})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, confirmedSetup.StatusCode(), string(confirmedSetup.Body))

	return session
}

func getSignInOutcome(t *testing.T, client *apiclient.ClientWithResponses, email string) string {
	t.Helper()

	password := consolePassword
	response, err := client.SignInWithResponse(t.Context(), apiclient.SignInRequest{
		Email: email, Password: &password, CloudflareTurnstileToken: nil,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	outcome, err := response.JSON200.Discriminator()
	require.NoError(t, err)

	return outcome
}

// signIn returns an error unless the password sign-in issues a session.
func signIn(t *testing.T, client *apiclient.ClientWithResponses, email, password string) error {
	t.Helper()

	response, err := client.SignInWithResponse(t.Context(), apiclient.SignInRequest{
		Email:                    email,
		Password:                 &password,
		CloudflareTurnstileToken: nil,
	})
	require.NoError(t, err)

	if response.StatusCode() != http.StatusOK {
		return errors.New(string(response.Body))
	}

	return nil
}

// requestSignUp asserts nothing, so a goroutine other than the test's may call it.
func requestSignUp(
	ctx context.Context,
	client *apiclient.ClientWithResponses,
	email string,
) (*apiclient.SignUpResponse, error) {
	password := consolePassword

	return client.SignUpWithResponse(ctx, apiclient.SignUpRequest{
		Email:                    openapi_types.Email(email),
		Password:                 &password,
		Name:                     "Signed Up",
		CloudflareTurnstileToken: nil,
	})
}

func signUp(t *testing.T, client *apiclient.ClientWithResponses, email string) {
	t.Helper()

	response, err := requestSignUp(t.Context(), client, email)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
}

func getAdminLine(t *testing.T, testApp *App, email string) string {
	t.Helper()

	listing, err := testApp.RunConsoleCommand(t.Context(), ConsoleCommand{Kind: ConsoleCommandListAdmins})
	require.NoError(t, err)

	return getLineFor(t, listing, email)
}

func getLineFor(t *testing.T, listing, email string) string {
	t.Helper()

	for line := range strings.SplitSeq(listing, "\n") {
		if strings.HasPrefix(line, email+" |") {
			return line
		}
	}

	t.Fatalf("no line for %s in the listing:\n%s", email, listing)

	return ""
}

type storedUserState struct {
	Role           string
	Status         string
	HashedPassword string
}

func readStoredState(t *testing.T, testApp *App, email string) storedUserState {
	t.Helper()

	var state storedUserState
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		"SELECT role, status, COALESCE(hashed_password, '') AS hashed_password FROM users WHERE email = ?", email,
	).Scan(&state).Error)

	return state
}

type SQLExecutionSpec struct {
	App       *App
	Statement string
	Values    []any
}

func executeSQL(t *testing.T, spec SQLExecutionSpec) {
	t.Helper()

	require.NoError(t, spec.App.db.WithContext(t.Context()).Exec(spec.Statement, spec.Values...).Error)
}

func countUsers(t *testing.T, testApp *App) int {
	t.Helper()

	var userCount int
	require.NoError(
		t,
		testApp.db.WithContext(t.Context()).Raw("SELECT COUNT(*) FROM users").Scan(&userCount).Error,
	)

	return userCount
}

func countBootstrapAdministrators(t *testing.T, testApp *App) int {
	t.Helper()

	var bootstrapAdminCount int
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		"SELECT COUNT(*) FROM users WHERE is_root_admin",
	).Scan(&bootstrapAdminCount).Error)

	return bootstrapAdminCount
}

func countAuditRecords(t *testing.T, testApp *App) int {
	t.Helper()

	var recordCount int
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		"SELECT COUNT(*) FROM lib_audit_events",
	).Scan(&recordCount).Error)

	return recordCount
}

func getTwoFactorRequirement(t *testing.T, testApp *App) string {
	t.Helper()

	var requirement string
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		"SELECT two_factor_requirement FROM users_settings",
	).Scan(&requirement).Error)

	return requirement
}

func hasAuthorlessAuditRecord(t *testing.T, testApp *App, message string) bool {
	t.Helper()

	var isPresent bool
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		"SELECT EXISTS (SELECT 1 FROM lib_audit_events WHERE message = ? AND author_user_id IS NULL)", message,
	).Scan(&isPresent).Error)

	return isPresent
}

func hasAuditRecordContaining(t *testing.T, testApp *App, messagePart string) bool {
	t.Helper()

	var isPresent bool
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		"SELECT EXISTS (SELECT 1 FROM lib_audit_events WHERE strpos(message, ?) > 0)", messagePart,
	).Scan(&isPresent).Error)

	return isPresent
}

func countPasswordChangeRecords(t *testing.T, testApp *App, email string) int64 {
	t.Helper()

	var recordCount int64
	require.NoError(t, testApp.db.WithContext(t.Context()).Raw(
		`SELECT COUNT(*) FROM lib_audit_events
		 WHERE message = 'Password changed' AND author_email = ?`,
		email,
	).Scan(&recordCount).Error)

	return recordCount
}
