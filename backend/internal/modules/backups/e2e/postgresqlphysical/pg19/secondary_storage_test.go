package pg19_test

import (
	"testing"

	"databasus-backend/internal/app/apptest/physicaltest"
)

func TestRestorePhysicalBackupFromSecondaryStorage(t *testing.T) {
	t.Parallel()

	t.Run(
		"recovers rows up to the target from the secondary storage when the primary storage is unavailable",
		func(t *testing.T) {
			t.Parallel()
			physicaltest.RunSecondaryStorageRestore(t, "postgres:19")
		},
	)
}
