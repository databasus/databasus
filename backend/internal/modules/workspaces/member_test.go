package workspaces_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestAddWorkspaceMember(t *testing.T) {
	t.Parallel()

	t.Run("adds an existing user with the requested role", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
		user := tm.app.SignUp(t, apptest.NewTestEmail("user"))

		response := addMember(
			t,
			workspaceAdmin,
			tm.workspace.Id,
			user.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
		)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		addedMember := findMemberOfUser(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), user.UserID)
		assert.Equal(t, apiclient.WorkspaceRoleWORKSPACEMEMBER, addedMember.Role)
		assert.Equal(t, response.JSON201.Id, addedMember.Id)
	})

	t.Run("returns 409 and keeps the role when the user is already a member", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		viewer, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)

		response := addMember(
			t,
			tm.owner,
			tm.workspace.Id,
			viewer.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeAlreadyMember)
		viewerMember := findMemberOfUser(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), viewer.UserID)
		assert.Equal(t, apiclient.WorkspaceRoleWORKSPACEVIEWER, viewerMember.Role)
	})

	t.Run("returns 404 user_not_found and creates no user when the address has no account", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
		unknownEmail := apptest.NewTestEmail("unknown")

		response := addMember(
			t,
			workspaceAdmin,
			tm.workspace.Id,
			unknownEmail,
			apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound,
			apiclient.ProblemCodeUserNotFound)
		assert.Equal(t, 0, countUsersWithEmail(t, tm.app, unknownEmail))
		assert.Len(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), 2)
		assert.Empty(t, tm.app.Mail.GetMessagesTo(unknownEmail))
	})

	t.Run("returns 403 to a viewer for an address without an account, as for one with an account",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			viewer, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
			unknownEmail := apptest.NewTestEmail("unknown")

			response := addMember(
				t,
				viewer,
				tm.workspace.Id,
				unknownEmail,
				apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
			)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
				apiclient.ProblemCodePermissionDenied)
		})

	t.Run("adds an existing user when the instance does not allow member invitations", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		closeMemberInvitations(t, tm.admin)
		user := tm.app.SignUp(t, apptest.NewTestEmail("user"))

		response := addMember(
			t,
			tm.owner,
			tm.workspace.Id,
			user.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
		)

		require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))
		addedMember := findMemberOfUser(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), user.UserID)
		assert.Equal(t, apiclient.WorkspaceRoleWORKSPACEMEMBER, addedMember.Role)
	})

	t.Run("returns 400 and adds nobody when the role is the owner role", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		user := tm.app.SignUp(t, apptest.NewTestEmail("user"))

		response := addMember(
			t,
			tm.owner,
			tm.workspace.Id,
			user.Email,
			apiclient.AssignableWorkspaceRole("WORKSPACE_OWNER"),
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		assert.Len(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), 1)
	})

	roleCases := []struct {
		name string
		role apiclient.AssignableWorkspaceRole
	}{
		{
			name: "returns 403 and adds nobody when a member adds a member",
			role: apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
		},
		{
			name: "returns 403 and adds nobody when a viewer adds a member",
			role: apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
		},
	}
	for _, roleCase := range roleCases {
		t.Run(roleCase.name, func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			lowRoleUser, _ := tm.addMember(t, roleCase.role)
			user := tm.app.SignUp(t, apptest.NewTestEmail("user"))

			response := addMember(
				t,
				lowRoleUser,
				tm.workspace.Id,
				user.Email,
				apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
			)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
				apiclient.ProblemCodePermissionDenied)
			assert.Len(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), 2)
		})
	}

	t.Run("returns 403 when an admin adds a user as an admin", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
		user := tm.app.SignUp(t, apptest.NewTestEmail("user"))

		response := addMember(
			t,
			workspaceAdmin,
			tm.workspace.Id,
			user.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEADMIN,
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
	})

	t.Run("returns 404 when the user is not a member of the workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		stranger := tm.app.CreateNonAdminUser(t, tm.admin)

		response := addMember(
			t,
			stranger,
			tm.workspace.Id,
			stranger.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER,
		)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})

	t.Run("returns 400 and adds nobody when the address is not an email address", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		status, body := sendRawRequest(t, tm.app, tm.owner, http.MethodPost, "/workspace-members",
			`{"workspaceId":"`+tm.workspace.Id.String()+`","email":"not-an-address","role":"WORKSPACE_MEMBER"}`)

		requireProblem(t, status, body, http.StatusBadRequest, apiclient.ProblemCodeInvalidRequest)
		assert.Len(t, listAllMembers(t, tm.owner.Client, tm.workspace.Id), 1)
	})
}

func TestListWorkspaceMembers(t *testing.T) {
	t.Parallel()

	t.Run("lists the address, name and role of each member in the order they joined", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		workspaceAdmin, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
		viewer, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)

		listedMembers := listAllMembers(t, workspaceAdmin.Client, tm.workspace.Id)

		require.Len(t, listedMembers, 3)
		assert.Equal(t, tm.owner.UserID, listedMembers[0].UserId)
		assert.Equal(t, workspaceAdmin.UserID, listedMembers[1].UserId)
		assert.Equal(t, viewer.Email, listedMembers[2].Email)
		assert.Equal(t, "Test User", listedMembers[2].Name)
		assert.Equal(t, apiclient.WorkspaceRoleWORKSPACEVIEWER, listedMembers[2].Role)
	})

	t.Run("lists no entry for a live invitation", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		membersBefore := listAllMembers(t, tm.owner.Client, tm.workspace.Id)
		requireInvitation(t, tm.owner, tm.workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Guest")

		membersAfter := listAllMembers(t, tm.owner.Client, tm.workspace.Id)

		assert.Equal(t, membersBefore, membersAfter)
		for _, member := range membersAfter {
			assert.NotEqual(t, "Guest", member.Name)
		}
	})

	t.Run("lists every member once in the order they joined when following the cursor", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		joinedUserIDs := []uuid.UUID{tm.owner.UserID}
		for range 4 {
			addedUser, _ := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
			joinedUserIDs = append(joinedUserIDs, addedUser.UserID)
		}

		var listedUserIDs []uuid.UUID

		var after *string

		for {
			response, err := tm.owner.Client.ListWorkspaceMembersWithResponse(t.Context(),
				&apiclient.ListWorkspaceMembersParams{WorkspaceId: tm.workspace.Id, Limit: new(2), After: after})
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
			require.LessOrEqual(t, len(response.JSON200.Items), 2)

			for _, listedMember := range response.JSON200.Items {
				listedUserIDs = append(listedUserIDs, listedMember.UserId)
			}

			if response.JSON200.NextCursor == nil {
				break
			}

			after = response.JSON200.NextCursor
		}

		assert.Equal(t, joinedUserIDs, listedUserIDs)
	})

	t.Run("returns 400 when the cursor is not one of this list", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		response, err := tm.owner.Client.ListWorkspaceMembersWithResponse(t.Context(),
			&apiclient.ListWorkspaceMembersParams{WorkspaceId: tm.workspace.Id, Limit: nil, After: new("not-a-cursor")})

		require.NoError(t, err)
		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
	})

	t.Run("returns 404 when the user is not a member of the workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		stranger := tm.app.CreateNonAdminUser(t, tm.admin)

		response, err := stranger.Client.ListWorkspaceMembersWithResponse(t.Context(),
			&apiclient.ListWorkspaceMembersParams{WorkspaceId: tm.workspace.Id, Limit: nil, After: nil})

		require.NoError(t, err)
		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})
}

func addMember(
	t *testing.T,
	actor apptest.Session,
	workspaceID uuid.UUID,
	email string,
	role apiclient.AssignableWorkspaceRole,
) *apiclient.AddWorkspaceMemberResponse {
	t.Helper()

	response, err := actor.Client.AddWorkspaceMemberWithResponse(t.Context(), apiclient.WorkspaceMemberAddition{
		WorkspaceId: workspaceID,
		Email:       openapi_types.Email(email),
		Role:        role,
	})
	require.NoError(t, err)

	return response
}

func closeMemberInvitations(t *testing.T, admin apptest.Session) {
	t.Helper()

	response, err := admin.Client.UpdateInstanceSettingsWithResponse(t.Context(), apiclient.InstanceSettingsUpdate{
		IsAllowExternalRegistrations:      true,
		IsAllowMemberInvitations:          false,
		IsMemberAllowedToCreateWorkspaces: true,
		TwoFactorRequirement:              apiclient.TwoFactorRequirementOFF,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

// countUsersWithEmail reads the users table, because no operation finds a user by address.
func countUsersWithEmail(t *testing.T, app *apptest.App, email string) int {
	t.Helper()

	var userCount int
	app.QuerySQL(t, &userCount, "SELECT COUNT(*) FROM users WHERE email = ?", email)

	return userCount
}
