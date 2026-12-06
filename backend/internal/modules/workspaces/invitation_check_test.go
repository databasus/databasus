package workspaces_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestCheckWorkspaceInvitation(t *testing.T) {
	t.Parallel()

	t.Run("answers the workspace name and the temporary name of a live invitation", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		created := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Ivan",
		)

		response := checkInvitation(t, tm.app, created.Token)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, tm.workspace.Name, response.JSON200.WorkspaceName)
		assert.Equal(t, "Ivan", response.JSON200.TemporaryName)
	})

	deadLinkCases := []struct {
		name     string
		killLink func(t *testing.T, tm team, created apiclient.CreatedWorkspaceInvitation) string
	}{
		{
			name: "expired",
			killLink: func(t *testing.T, tm team, created apiclient.CreatedWorkspaceInvitation) string {
				t.Helper()
				tm.app.Clock.Advance(72*time.Hour + time.Second)

				return created.Token
			},
		},
		{
			name: "used",
			killLink: func(t *testing.T, tm team, created apiclient.CreatedWorkspaceInvitation) string {
				t.Helper()
				requireSignUpByInvitation(t, tm.app, apptest.NewTestEmail("invited"), created.Token)

				return created.Token
			},
		},
		{
			name: "revoked",
			killLink: func(t *testing.T, tm team, created apiclient.CreatedWorkspaceInvitation) string {
				t.Helper()
				require.Equal(t, http.StatusNoContent, revokeInvitation(t, tm.owner, created.Id).StatusCode())

				return created.Token
			},
		},
		{
			name: "of a deleted workspace",
			killLink: func(t *testing.T, tm team, created apiclient.CreatedWorkspaceInvitation) string {
				t.Helper()
				require.Equal(t, http.StatusNoContent, deleteWorkspace(t, tm.owner, tm.workspace.Id).StatusCode())

				return created.Token
			},
		},
		{
			name: "made up",
			killLink: func(t *testing.T, _ team, _ apiclient.CreatedWorkspaceInvitation) string {
				t.Helper()

				return "made-up-token"
			},
		},
	}
	for _, deadLinkCase := range deadLinkCases {
		t.Run("answers 404 invitation_not_found for a link that is "+deadLinkCase.name, func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			created := requireInvitation(t, tm.owner, tm.workspace.Id,
				apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Ivan")
			token := deadLinkCase.killLink(t, tm, created)

			response := checkInvitation(t, tm.app, token)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound,
				apiclient.ProblemCodeInvitationNotFound)
		})
	}
}
