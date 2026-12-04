package pg18_test

import (
	"testing"

	"databasus-backend/internal/app/apptest/physicaltest"
)

func TestPhysicalBackupAcrossPgUpgrade(t *testing.T) {
	t.Parallel()

	t.Run(
		"restores before the upgrade on postgresql 17 and the latest state on postgresql 18 after pg_upgrade",
		func(t *testing.T) {
			t.Parallel()
			physicaltest.RunBackupAcrossPgUpgrade(t)
		},
	)
}
