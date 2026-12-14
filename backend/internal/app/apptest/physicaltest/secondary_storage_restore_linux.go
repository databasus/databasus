package physicaltest

import (
	"testing"

	"github.com/stretchr/testify/assert"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func RunSecondaryStorageRestore(t *testing.T, image string) {
	t.Helper()

	team := setupReplicationOnlyTeam(
		t,
		physicalSourceSpec{Image: image, BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM},
	)
	primary := team.useTwoStorageList(t)
	target := prepareRestoreTarget(t, image)
	sourceConn := openConnAt(t, team.Settings.Host, team.Settings.Port)

	targetTime, survivingPhases := team.seedChainAndStreamPastTarget(t, sourceConn)
	primary.HoldUploads(t, team.Owner, team.Database.Id.String()+"-")
	team.waitForCopiesInEveryListedStorage(t)
	primary.MakeUnavailable(t, team.Owner)

	bundle := team.downloadRestoreBundle(t, &targetTime)
	reconstructCluster(t, target, restoreSpec{App: team.App, Image: image, BundlePath: bundle, TargetTime: &targetTime})
	startRestoredCluster(t, target, image)

	restoredPhases := queryRestoredMarkerRows(t, target)
	assert.ElementsMatch(t, survivingPhases, restoredPhases,
		"PITR from the secondary storage must replay the chain and the WAL up to the target")
}
