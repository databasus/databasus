package walstreaming_test

import (
	"testing"

	containers "databasus-backend/internal/lib/testcontainers"
)

func TestWalStreamWithoutSlotWalLimit(t *testing.T) {
	t.Parallel()

	t.Run("keeps receiving WAL when the source lost its slot WAL limit after the save", func(t *testing.T) {
		t.Parallel()

		team := newWalTeam(t, walTeamSpec{})
		team.enable(t)
		team.waitForReceiver(t)
		team.waitForWal(t, 1)

		containers.SetSlotWalKeepSize(t, team.Source, "-1")
		source := team.openSource(t)
		committedSegmentsCount := countCommittedWalSegments(team.listBackups(t))

		rotateWal(t, source)
		rotateWal(t, source)

		team.waitForWal(t, committedSegmentsCount+2)
	})
}
