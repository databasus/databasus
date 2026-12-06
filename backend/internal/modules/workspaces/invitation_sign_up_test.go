package workspaces_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestSignUpByWorkspaceInvitation(t *testing.T) {
	t.Parallel()

	t.Run("makes the new user a member with the invited role while registration is closed", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithDefaultInstanceSettings())
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Invited")
		created := requireInvitation(t, admin, workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER, "Guest")

		session := requireSignUpByInvitation(t, app, apptest.NewTestEmail("invited"), created.Token)

		invitedClient := app.NewSessionClient(t, session.Token)
		listedWorkspaces := listAllWorkspaces(t, invitedClient, 20)
		require.Len(t, listedWorkspaces, 1)
		assert.Equal(t, workspace.Id, listedWorkspaces[0].Id)
		require.NotNil(t, listedWorkspaces[0].CurrentUserRole)
		assert.Equal(t, apiclient.WorkspaceRoleWORKSPACEVIEWER, *listedWorkspaces[0].CurrentUserRole)
		invitedMember := findMemberOfUser(t, listAllMembers(t, admin.Client, workspace.Id), session.UserID)
		assert.Equal(t, "Ivan Petrov", invitedMember.Name)
		assert.Empty(t, listAllInvitations(t, admin, workspace.Id))
	})

	t.Run("records the joining with the new user as the author", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
			"Guest",
		)
		invitedEmail := apptest.NewTestEmail("invited")

		session := requireSignUpByInvitation(t, tm.app, invitedEmail, created.Token)

		page := listAuditEventPage(t, tm.owner, apiclient.ListAuditEventsParams{
			WorkspaceId: &tm.workspace.Id, AuthorUserId: nil, Limit: new(100), After: nil,
		})
		joining := findEventWithMessage(t, page.Items,
			"User joined by invitation: "+invitedEmail+" as WORKSPACE_VIEWER")
		require.NotNil(t, joining.Author)
		assert.Equal(t, session.UserID, joining.Author.UserId)
	})

	t.Run("accepts the link a minute before it expires", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Guest",
		)
		tm.app.Clock.Advance(72*time.Hour - time.Minute)

		response := signUpByInvitation(t, tm.app, apptest.NewTestEmail("invited"), created.Token)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
	})

	t.Run("returns 409 email_taken and keeps the invitation live", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Guest",
		)

		response := signUpByInvitation(t, tm.app, tm.owner.Email, created.Token)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeEmailTaken)
		assert.Len(t, listAllInvitations(t, tm.owner, tm.workspace.Id), 1)
	})

	t.Run("refuses a second sign-up with a used link and creates no account", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Guest",
		)
		requireSignUpByInvitation(t, tm.app, apptest.NewTestEmail("first"), created.Token)
		secondEmail := apptest.NewTestEmail("second")

		response := signUpByInvitation(t, tm.app, secondEmail, created.Token)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound,
			apiclient.ProblemCodeInvitationNotFound)
		assert.Equal(t, 0, countUsersWithEmail(t, tm.app, secondEmail))
	})

	t.Run("lets one of two simultaneous sign-ups with one link through", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Guest",
		)
		emails := []string{apptest.NewTestEmail("first"), apptest.NewTestEmail("second")}
		statuses := make([]int, len(emails))

		var start, done sync.WaitGroup

		start.Add(1)

		for index, email := range emails {
			done.Go(func() {
				start.Wait()
				statuses[index] = signUpByInvitation(t, tm.app, email, created.Token).StatusCode()
			})
		}

		start.Done()
		done.Wait()

		assert.ElementsMatch(t, []int{http.StatusCreated, http.StatusNotFound}, statuses)
		assert.Equal(t, 1, countUsersWithEmail(t, tm.app, emails[0])+countUsersWithEmail(t, tm.app, emails[1]))
		assert.Len(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), 2)
	})

	t.Run("refuses an expired link while registration is closed", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithDefaultInstanceSettings())
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Invited")
		created := requireInvitation(t, admin, workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Guest")
		app.Clock.Advance(72*time.Hour + time.Second)
		invitedEmail := apptest.NewTestEmail("invited")

		response := signUpByInvitation(t, app, invitedEmail, created.Token)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound,
			apiclient.ProblemCodeInvitationNotFound)
		assert.Equal(t, 0, countUsersWithEmail(t, app, invitedEmail))
	})

	t.Run("refuses a revoked link even while registration is open", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Guest",
		)
		require.Equal(t, http.StatusNoContent, revokeInvitation(t, tm.owner, created.Id).StatusCode())
		invitedEmail := apptest.NewTestEmail("invited")

		response := signUpByInvitation(t, tm.app, invitedEmail, created.Token)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound,
			apiclient.ProblemCodeInvitationNotFound)
		assert.Equal(t, 0, countUsersWithEmail(t, tm.app, invitedEmail))
	})

	t.Run("returns 404 when the inviter revokes a used invitation", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Guest",
		)
		requireSignUpByInvitation(t, tm.app, apptest.NewTestEmail("invited"), created.Token)

		response := revokeInvitation(t, tm.owner, created.Id)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})

	t.Run("refuses a password sign-in with an address that has no account while an invitation is live",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			requireInvitation(t, tm.owner, tm.workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Guest")

			response, err := tm.app.NewClient(t).SignInWithResponse(t.Context(), apiclient.SignInRequest{
				Email:                    apptest.NewTestEmail("unknown"),
				Password:                 new(apptest.TestPassword),
				CloudflareTurnstileToken: nil,
			})

			require.NoError(t, err)
			requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
				apiclient.ProblemCodeEmailNotFound)
		})

	t.Run("keeps the token out of the server log through creation, check and sign-up", func(t *testing.T) {
		t.Parallel()

		logs := newRecordedLogs()
		app := apptest.New(t, apptest.WithLogSink(logs))
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Invited")
		created := requireInvitation(t, admin, workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Guest")

		require.Equal(t, http.StatusOK, checkInvitation(t, app, created.Token).StatusCode())
		requireSignUpByInvitation(t, app, apptest.NewTestEmail("invited"), created.Token)

		assert.NotEmpty(t, logs.getText())
		assert.NotContains(t, logs.getText(), created.Token)
	})
}
