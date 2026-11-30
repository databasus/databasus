package storagewriteincidents

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/notifiers"
)

func TestBuildIncidentNotification(t *testing.T) {
	t.Parallel()

	names := incidentNames{DatabaseName: "orders", WorkspaceName: "Production", StorageName: "Offsite S3"}
	firstFailedAt := time.Date(2026, 11, 28, 9, 30, 15, 0, time.FixedZone("UTC+3", 3*60*60))

	t.Run("names the database, workspace, storage, first failure and failed writes", func(t *testing.T) {
		t.Parallel()

		notification := buildIncidentNotification(Incident{
			FirstFailedAt: firstFailedAt,
			FailedWrites:  []WriteKind{WriteKindWalSegment, WriteKindTimelineHistory},
		}, names)

		assert.Equal(t, notifiers.CategoryBackupFailed, notification.Category)
		assert.Contains(t, notification.Heading, `"Offsite S3"`)
		assert.Contains(t, notification.Heading, `"orders"`)
		assert.Contains(t, notification.Heading, `"Production"`)
		assert.Contains(t, notification.Message, "WAL, timeline history")
		assert.Contains(t, notification.Message, "2026-11-28 06:30:15 UTC")
	})

	t.Run("names backup copies when the failed writes are copies", func(t *testing.T) {
		t.Parallel()

		notification := buildIncidentNotification(Incident{
			FirstFailedAt: firstFailedAt,
			FailedWrites:  []WriteKind{WriteKindBackupCopy},
		}, names)

		assert.Contains(t, notification.Message, "failed to write backup copies of database")
	})

	t.Run("returns a success notification with the first failure when the storage recovers", func(t *testing.T) {
		t.Parallel()

		notification := buildRecoveryNotification(Incident{FirstFailedAt: firstFailedAt}, names)

		assert.Equal(t, notifiers.CategoryBackupSuccess, notification.Category)
		assert.Contains(t, notification.Heading, `"Offsite S3"`)
		assert.Contains(t, notification.Heading, "again")
		assert.Contains(t, notification.Message, "2026-11-28 06:30:15 UTC")
	})
}
