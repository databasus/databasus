package workspaces_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestCreateWorkspaceInvitation(t *testing.T) {
	t.Parallel()

	t.Run("creates an invitation with a token while registration is closed", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t, apptest.WithDefaultInstanceSettings())
		admin := app.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "Invitations")

		response := createInvitation(t, admin, workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Ivan")

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		assert.NotEmpty(t, response.JSON201.Token)
		assert.Nil(t, response.JSON201.EmailDelivery)
		listedInvitations := listAllInvitations(t, admin, workspace.Id)
		require.Len(t, listedInvitations, 1)
		assert.Equal(t, "Ivan", listedInvitations[0].TemporaryName)
		assert.Equal(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, listedInvitations[0].Role)
		assert.True(t, listedInvitations[0].ExpiresAt.Equal(listedInvitations[0].CreatedAt.Add(72*time.Hour)))
	})

	t.Run("stores only the SHA-256 of the token", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)

		var storedRows []string
		tm.app.QuerySQL(t, &storedRows, "SELECT row_to_json(i)::text FROM workspaces_invitations i")
		require.Len(t, storedRows, 1)
		assert.NotContains(t, storedRows[0], created.Token)
		assert.Equal(t, 1, countRows(t, tm.app,
			"SELECT COUNT(*) FROM workspaces_invitations WHERE token_hash = ?", hashInvitationToken(created.Token)))
	})

	t.Run("records the creation in the audit log without the token", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
			"Ivan",
		)

		auditMessages := listWorkspaceAuditMessages(t, tm.owner, tm.workspace.Id)
		assert.NotContains(t, strings.Join(auditMessages, "\n"), created.Token)
		page := listAuditEventPage(t, tm.owner, apiclient.ListAuditEventsParams{
			WorkspaceId: &tm.workspace.Id, AuthorUserId: nil, Limit: new(100), After: nil,
		})
		creation := findEventWithMessage(t, page.Items, "Invitation created: Ivan as WORKSPACE_VIEWER")
		require.NotNil(t, creation.Author)
		assert.Equal(t, tm.owner.UserID, creation.Author.UserId)
	})

	t.Run("returns 403 when a workspace admin invites an admin", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)

		response := createInvitation(t, workspaceAdmin, tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEADMIN, "Ivan")

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		assert.Empty(t, listAllInvitations(t, tm.owner, tm.workspace.Id))
	})

	t.Run("returns 403 when a member below admin invites", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		member, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)

		response := createInvitation(
			t,
			member,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
			"Ivan",
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		assert.Empty(t, listAllInvitations(t, tm.owner, tm.workspace.Id))
	})

	t.Run("returns 403 to a user who is not an instance admin when member invitations are off",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			closeMemberInvitations(t, tm.admin)

			response := createInvitation(t, tm.owner, tm.workspace.Id,
				apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Ivan")

			requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
				apiclient.ProblemCodePermissionDenied)
			assert.Empty(t, listAllInvitations(t, tm.owner, tm.workspace.Id))
		})

	t.Run("lets an instance admin invite when member invitations are off", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		closeMemberInvitations(t, tm.admin)

		response := createInvitation(
			t,
			tm.admin,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
	})

	invalidCases := []struct {
		name          string
		role          string
		temporaryName string
	}{
		{name: "returns 400 for the owner role", role: "WORKSPACE_OWNER", temporaryName: "Ivan"},
		{name: "returns 400 for a temporary name of spaces", role: "WORKSPACE_MEMBER", temporaryName: "   "},
	}
	for _, invalidCase := range invalidCases {
		t.Run(invalidCase.name, func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)

			response := createInvitation(t, tm.owner, tm.workspace.Id,
				apiclient.AssignableWorkspaceRole(invalidCase.role), invalidCase.temporaryName)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
				apiclient.ProblemCodeInvalidRequest)
			assert.Empty(t, listAllInvitations(t, tm.owner, tm.workspace.Id))
		})
	}

	t.Run("returns 404 to a user who is not a member of the workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		stranger := tm.app.SignUp(t, apptest.NewTestEmail("stranger"))

		response := createInvitation(
			t,
			stranger,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		response, err := tm.app.NewClient(t).CreateWorkspaceInvitationWithResponse(t.Context(),
			apiclient.WorkspaceInvitationCreation{
				WorkspaceId:   tm.workspace.Id,
				Role:          apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
				TemporaryName: "Ivan",
				Email:         nil,
			})
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})
}

func TestListWorkspaceInvitations(t *testing.T) {
	t.Parallel()

	t.Run("lists no token or link", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)

		response, err := tm.owner.Client.ListWorkspaceInvitationsWithResponse(t.Context(),
			&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: tm.workspace.Id, Limit: nil, After: nil})
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.NotContains(t, string(response.Body), created.Token)
		assert.NotContains(t, string(response.Body), "token")
	})

	t.Run("hides an invitation three days after creation before any cleanup", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		requireInvitation(t, tm.owner, tm.workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Ivan")

		tm.app.Clock.Advance(72*time.Hour + time.Second)

		assert.Empty(t, listAllInvitations(t, tm.owner, tm.workspace.Id))
		assert.Equal(t, 1, countRows(t, tm.app, "SELECT COUNT(*) FROM workspaces_invitations"))
	})

	t.Run("keeps an invitation a minute before it expires", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		requireInvitation(t, tm.owner, tm.workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Ivan")

		tm.app.Clock.Advance(72*time.Hour - time.Minute)

		assert.Len(t, listAllInvitations(t, tm.owner, tm.workspace.Id), 1)
	})

	t.Run("lists every invitation once in creation order when following the cursor", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		createdIDs := make([]uuid.UUID, 0, 5)
		for range 5 {
			tm.app.Clock.Advance(time.Second)
			created := requireInvitation(t, tm.owner, tm.workspace.Id,
				apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER, "Guest")
			createdIDs = append(createdIDs, created.Id)
		}

		var listedIDs []uuid.UUID

		var after *string

		for {
			response, err := tm.owner.Client.ListWorkspaceInvitationsWithResponse(t.Context(),
				&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: tm.workspace.Id, Limit: new(2), After: after})
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

			for _, invitation := range response.JSON200.Items {
				listedIDs = append(listedIDs, invitation.Id)
			}

			if response.JSON200.NextCursor == nil {
				break
			}

			after = response.JSON200.NextCursor
		}

		assert.Equal(t, createdIDs, listedIDs)
	})

	t.Run("returns 403 to a viewer", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		viewer, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)

		response, err := viewer.Client.ListWorkspaceInvitationsWithResponse(t.Context(),
			&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: tm.workspace.Id, Limit: nil, After: nil})
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
	})

	t.Run("returns 404 to a user who is not a member of the workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		stranger := tm.app.SignUp(t, apptest.NewTestEmail("stranger"))

		response, err := stranger.Client.ListWorkspaceInvitationsWithResponse(t.Context(),
			&apiclient.ListWorkspaceInvitationsParams{WorkspaceId: tm.workspace.Id, Limit: nil, After: nil})
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})
}

func TestRevokeWorkspaceInvitation(t *testing.T) {
	t.Parallel()

	t.Run("revokes the invitation, so it is neither listed nor checkable, and records it", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)

		response := revokeInvitation(t, workspaceAdmin, created.Id)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Empty(t, listAllInvitations(t, tm.owner, tm.workspace.Id))
		checkResponse := checkInvitation(t, tm.app, created.Token)
		requireProblem(t, checkResponse.StatusCode(), checkResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeInvitationNotFound)
		page := listAuditEventPage(t, tm.owner, apiclient.ListAuditEventsParams{
			WorkspaceId: &tm.workspace.Id, AuthorUserId: nil, Limit: new(100), After: nil,
		})
		revocation := findEventWithMessage(t, page.Items, "Invitation revoked: Ivan as WORKSPACE_MEMBER")
		require.NotNil(t, revocation.Author)
		assert.Equal(t, workspaceAdmin.UserID, revocation.Author.UserId)
	})

	t.Run("returns 403 and keeps the invitation when a workspace admin revokes an admin invitation",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
			created := requireInvitation(t, tm.owner, tm.workspace.Id,
				apiclient.AssignableWorkspaceRoleWORKSPACEADMIN, "Ivan")

			response := revokeInvitation(t, workspaceAdmin, created.Id)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
				apiclient.ProblemCodePermissionDenied)
			assert.Len(t, listAllInvitations(t, tm.owner, tm.workspace.Id), 1)
		})

	t.Run("returns 404 for an invitation that was already revoked", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)
		require.Equal(t, http.StatusNoContent, revokeInvitation(t, tm.owner, created.Id).StatusCode())

		response := revokeInvitation(t, tm.owner, created.Id)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})

	t.Run("returns 404 for an invitation that expired", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)
		tm.app.Clock.Advance(72*time.Hour + time.Second)

		response := revokeInvitation(t, tm.owner, created.Id)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})

	t.Run("returns 404 to a user who is not a member of the workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)
		stranger := tm.app.SignUp(t, apptest.NewTestEmail("stranger"))

		response := revokeInvitation(t, stranger, created.Id)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
		assert.Len(t, listAllInvitations(t, tm.owner, tm.workspace.Id), 1)
	})
}
