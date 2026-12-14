package physicaltest

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const (
	postgres17Image = "postgres:17"
	postgres18Image = "postgres:18"
)

// RunBackupAcrossPgUpgrade backs up a PostgreSQL 17 cluster that pg_upgrade turns into a PostgreSQL 18
// cluster on the same address. Databasus adopts the 18 cluster as a new source cluster, so a target
// before the upgrade restores on PostgreSQL 17 and the latest state restores on PostgreSQL 18.
func RunBackupAcrossPgUpgrade(t *testing.T) {
	t.Helper()

	team := newTeam(t)
	source := containers.StartUpgradablePostgres(t)
	team.addReplicationOnlyDatabase(t, source.Endpoint, apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM)

	targetTime, phasesAtTarget := team.seedChainAndStreamPastTarget(t, source.Connect(t))

	source.UpgradeToPostgres18(t)
	upgradedConn := source.Connect(t)
	team.waitForDatabaseVersion(t, apiclient.PostgresqlVersionN18)
	insertMarker(t, upgradedConn, markerRow{Phase: "after-upgrade", Payload: "row-before-the-18-full"})
	upgradedFull := team.waitForCompletedFullCount(t, 2)
	insertMarker(t, upgradedConn, markerRow{Phase: "after-upgrade-full", Payload: "row-in-the-18-wal"})
	afterUpgradeFullLSN := currentLSN(t, upgradedConn)
	generateWalActivity(t, upgradedConn, 64*1024*1024)
	team.waitForReplayableThroughLSN(t, []backupRow{upgradedFull}, afterUpgradeFullLSN)

	team.requireRestoreTokenVersion(t, &targetTime, apiclient.PostgresqlVersionN17)
	beforeUpgradeTarget := prepareRestoreTarget(t, postgres17Image)
	beforeUpgradeBundle := team.downloadRestoreBundle(t, &targetTime)
	reconstructCluster(t, beforeUpgradeTarget, restoreSpec{
		App: team.App, Image: postgres17Image, BundlePath: beforeUpgradeBundle, TargetTime: &targetTime,
	})
	startRestoredCluster(t, beforeUpgradeTarget, postgres17Image)
	require.ElementsMatch(t, phasesAtTarget, queryRestoredMarkerRows(t, beforeUpgradeTarget))

	team.requireRestoreTokenVersion(t, nil, apiclient.PostgresqlVersionN18)
	latestTarget := prepareRestoreTarget(t, postgres18Image)
	latestBundle := team.downloadRestoreBundle(t, nil)
	reconstructCluster(t, latestTarget, restoreSpec{
		App: team.App, Image: postgres18Image, BundlePath: latestBundle, TargetTime: nil,
	})
	startRestoredCluster(t, latestTarget, postgres18Image)
	latestPhases := slices.Concat(phasesAtTarget, []string{"after-target", "after-upgrade", "after-upgrade-full"})
	require.ElementsMatch(t, latestPhases, queryRestoredMarkerRows(t, latestTarget))
}

func (team Team) waitForDatabaseVersion(t *testing.T, version apiclient.PostgresqlVersion) {
	t.Helper()

	testwait.Until(t, "the database shows the adopted major", func(context.Context) error {
		settings, err := team.GetDatabase(t, team.Database.Id).Settings.AsPostgresqlPhysicalSettings()
		if err != nil {
			return err
		}
		if settings.Version == nil || *settings.Version != version {
			return fmt.Errorf("database shows version %v, expected %s", settings.Version, version)
		}
		return nil
	})
}

// waitForCompletedFullCount returns the newest completed FULL once the database holds count of them.
func (team Team) waitForCompletedFullCount(t *testing.T, count int) backupRow {
	t.Helper()

	var completedFulls []backupRow
	testwait.Until(t, "the full backups complete", func(context.Context) error {
		fulls := team.listBackups(t, "FULL")
		completedFulls = slices.DeleteFunc(fulls, func(full backupRow) bool { return full.Status != "COMPLETED" })
		if len(completedFulls) < count {
			return fmt.Errorf("%d of %d full backups completed: %+v", len(completedFulls), count, fulls)
		}
		return nil
	})

	return slices.MaxFunc(completedFulls, func(first, second backupRow) int {
		return first.CreatedAt.Compare(second.CreatedAt)
	})
}

func (team Team) requireRestoreTokenVersion(
	t *testing.T,
	targetTime *time.Time,
	version apiclient.PostgresqlVersion,
) {
	t.Helper()

	var token apiclient.PhysicalRestoreToken
	team.call(
		t,
		physicalResponseSpec{Call: team.restoreTokenCall(targetTime), Status: http.StatusCreated, Destination: &token},
	)
	require.Equal(t, version, token.PostgresqlVersion)
}
