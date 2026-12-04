package verification_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func (catalog physicalCatalog) requireStartRefused(
	t *testing.T,
	input apiclient.StartVerificationInput,
	expectedStatus int,
	expectedCode apiclient.ProblemCode,
) apiclient.Problem {
	t.Helper()
	verificationsBefore := catalog.list(t)

	response, err := catalog.Owner.Client.StartVerificationWithResponse(t.Context(), input)
	require.NoError(t, err)
	requireProblem(t, response.StatusCode(), response.Body, expectedStatus, expectedCode)

	var problem apiclient.Problem
	require.NoError(t, json.Unmarshal(response.Body, &problem))
	assert.Equal(t, verificationsBefore, catalog.list(t))

	return problem
}

func TestStartVerificationOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("returns a pending verification of the chosen backup when a full or an incremental is completed",
		func(t *testing.T) {
			t.Parallel()

			for _, kind := range []string{"FULL", "INCREMENTAL"} {
				catalog := newPhysicalCatalog(t)
				full := catalog.seedFull(t, catalog.at(0))
				incremental := catalog.seedIncremental(
					t,
					physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
				)
				chosenBackupID := full.ID
				if kind == "INCREMENTAL" {
					chosenBackupID = incremental.ID
				}

				verification := catalog.startBackupVerification(t, chosenBackupID)

				assert.Equal(t, apiclient.VerificationStatusPENDING, verification.Status, kind)
				assert.Equal(t, apiclient.VerificationTriggerMANUAL, verification.Trigger, kind)
				assert.Equal(t, apiclient.VerificationMethodPHYSICAL, verification.Method, kind)
				assert.Equal(t, &chosenBackupID, verification.BackupId, kind)

				readVerification := catalog.read(t, verification.Id)
				assert.Equal(t, apiclient.VerificationMethodPHYSICAL, readVerification.Method, kind)
				assert.Equal(t, &chosenBackupID, readVerification.BackupId, kind)
			}
		})

	t.Run("returns backup_not_completed without a verification when the backup is still running", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		incremental := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET status = 'IN_PROGRESS', completed_at = NULL WHERE id = ?",
			incremental.ID,
		)

		catalog.requireStartRefused(
			t,
			apiclient.StartVerificationInput{BackupId: &incremental.ID, WalSegmentId: nil},
			http.StatusConflict,
			apiclient.ProblemCodeBackupNotCompleted,
		)
	})

	t.Run("returns already_running when a manual verification of another backup of the database is pending",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			full := catalog.seedFull(t, catalog.at(0))
			incremental := catalog.seedIncremental(
				t,
				physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
			)
			catalog.startBackupVerification(t, full.ID)

			catalog.requireStartRefused(
				t,
				apiclient.StartVerificationInput{BackupId: &incremental.ID, WalSegmentId: nil},
				http.StatusConflict,
				apiclient.ProblemCodeAlreadyRunning,
			)
		})

	t.Run("returns not_found when the backup is unknown", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)

		catalog.requireStartRefused(
			t,
			apiclient.StartVerificationInput{BackupId: new(uuid.New()), WalSegmentId: nil},
			http.StatusNotFound,
			apiclient.ProblemCodeNotFound,
		)
	})

	t.Run("returns a pending verification without a backup and with the fixed moment when a WAL range is chosen",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedFull(t, catalog.at(0))
			catalog.seedWal(
				t,
				physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
			)
			lastSegment := catalog.seedWal(
				t,
				physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
			)
			restoredToAt := catalog.at(8).Add(-time.Microsecond)

			verification := catalog.startWalVerification(t, lastSegment.ID)

			assert.Equal(t, apiclient.VerificationStatusPENDING, verification.Status)
			assert.Equal(t, apiclient.VerificationMethodPHYSICAL, verification.Method)
			assert.Nil(t, verification.BackupId)
			require.NotNil(t, verification.Physical)
			require.NotNil(t, verification.Physical.RestoredToAt)
			assert.True(t, restoredToAt.Equal(*verification.Physical.RestoredToAt))

			readVerification := catalog.read(t, verification.Id)
			assert.Nil(t, readVerification.BackupId)
			require.NotNil(t, readVerification.Physical)
			require.NotNil(t, readVerification.Physical.RestoredToAt)
			assert.True(t, restoredToAt.Equal(*readVerification.Physical.RestoredToAt))
		})

	t.Run("returns no_restorable_backup without a verification when the WAL range follows a gap", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		afterGap := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 3, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
		)

		catalog.requireStartRefused(
			t,
			apiclient.StartVerificationInput{BackupId: nil, WalSegmentId: &afterGap.ID},
			http.StatusConflict,
			apiclient.ProblemCodeNoRestorableBackup,
		)
	})

	t.Run("returns already_running when a verification of a full of the database is pending", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		segment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		catalog.startBackupVerification(t, full.ID)

		catalog.requireStartRefused(
			t,
			apiclient.StartVerificationInput{BackupId: nil, WalSegmentId: &segment.ID},
			http.StatusConflict,
			apiclient.ProblemCodeAlreadyRunning,
		)
	})

	t.Run("returns not_found when the WAL segment is unknown or belongs to a database the member cannot manage",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			stranger := catalog.App.SignUp(t, apptest.NewTestEmail("stranger"))
			strangerWorkspace := apptest.CreateWorkspace(t, stranger, "Stranger workspace")
			strangerDatabaseID := catalog.App.InsertPhysicalDatabase(t, strangerWorkspace.Id)
			strangerSegment := catalog.App.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
				DatabaseID:  strangerDatabaseID,
				StorageID:   catalog.StorageID,
				TimelineID:  1,
				FileName:    new(uuid.NewString() + ".zst"),
				WalFilename: "000000010000000000000001",
				StartLSN:    lsnAt(1),
				EndLSN:      lsnAt(2),
				ReceivedAt:  catalog.at(5),
			})

			for _, walSegmentID := range []uuid.UUID{uuid.New(), strangerSegment.ID} {
				catalog.requireStartRefused(
					t,
					apiclient.StartVerificationInput{BackupId: nil, WalSegmentId: &walSegmentID},
					http.StatusNotFound,
					apiclient.ProblemCodeNotFound,
				)
			}
		})

	t.Run("returns invalid_request naming both fields when both or neither target is set", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		segment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)

		for _, input := range []apiclient.StartVerificationInput{
			{BackupId: &full.ID, WalSegmentId: &segment.ID},
			{BackupId: nil, WalSegmentId: nil},
		} {
			problem := catalog.requireStartRefused(
				t,
				input,
				http.StatusBadRequest,
				apiclient.ProblemCodeInvalidRequest,
			)

			fields := []string{}
			if problem.Errors != nil {
				for _, fieldError := range *problem.Errors {
					fields = append(fields, fieldError.Field)
				}
			}
			assert.ElementsMatch(t, []string{"backupId", "walSegmentId"}, fields)
		}
	})
}
