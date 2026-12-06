package workspaces_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestWorkspaceInvitationCleanup(t *testing.T) {
	t.Parallel()

	t.Run("deletes the expired invitation and keeps the live one", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		requireInvitation(t, tm.owner, tm.workspace.Id, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER, "Expired")
		tm.app.Clock.Advance(time.Hour)
		live := requireInvitation(
			t,
			tm.owner,
			tm.workspace.Id,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
			"Live",
		)
		tm.app.Clock.Advance(72*time.Hour - time.Minute)

		tm.app.RunJobPass(t, "workspaces_expired_invitations_cleanup")

		var storedInvitationIDs []string
		tm.app.QuerySQL(t, &storedInvitationIDs,
			"SELECT id::text FROM workspaces_invitations WHERE workspace_id = ?", tm.workspace.Id)
		assert.Equal(t, []string{live.Id.String()}, storedInvitationIDs)
	})
}
