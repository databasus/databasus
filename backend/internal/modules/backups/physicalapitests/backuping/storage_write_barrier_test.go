package backuping_test

import (
	"testing"

	"databasus-backend/internal/app/apptest"
)

func holdStorageWrites(t *testing.T, team *backupTeam) func() {
	t.Helper()
	return team.App.HoldLocalWrites(t, apptest.AfterRegistration, "").Release
}
