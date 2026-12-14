package backuping

import (
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

var errTempDirUnavailable = errors.New("no space left on device")

func TestGetParentManifestFailure(t *testing.T) {
	t.Parallel()

	firstStorageID, secondStorageID := uuid.New(), uuid.New()
	spec := backupExecutionSpec{ParentManifest: ParentManifestRef{Files: []storages.StoredFileReference{
		{StorageID: firstStorageID, FileName: "parent.manifest"},
		{StorageID: secondStorageID, FileName: "parent-copy.manifest"},
	}}}
	missingInFirst := fmt.Errorf("open parent.manifest in A: %w", storages.ErrStoredFileNotFound)
	missingInSecond := fmt.Errorf("open parent-copy.manifest in B: %w", storages.ErrStoredFileNotFound)
	unavailableSecond := fmt.Errorf("open the storage B of parent-copy.manifest: %w", errStorageUnavailable)

	for _, testCase := range []struct {
		name                     string
		downloadErr              error
		expectedStatus           catalog.BackupStatus
		expectedReason           catalog.BackupErrorReason
		expectedFailedStorageIDs []uuid.UUID
	}{
		{
			name: "fails with a read failure naming the serving storage when the stream breaks off",
			downloadErr: fmt.Errorf("read parent manifest: %w",
				&parentManifestStreamError{StorageID: secondStorageID, Err: io.ErrUnexpectedEOF}),
			expectedStatus:           catalog.BackupStatusError,
			expectedReason:           catalog.BackupErrorStorageReadFailed,
			expectedFailedStorageIDs: []uuid.UUID{secondStorageID},
		},
		{
			name: "breaks the chain when every storage reports the manifest missing",
			downloadErr: fmt.Errorf("fetch parent manifest: %w",
				&parentManifestOpenError{Err: errors.Join(missingInFirst, missingInSecond)}),
			expectedStatus:           catalog.BackupStatusChainBroken,
			expectedReason:           catalog.BackupErrorParentManifestMissing,
			expectedFailedStorageIDs: nil,
		},
		{
			name: "breaks the chain when the encrypted manifest does not decrypt",
			downloadErr: fmt.Errorf("decrypt parent manifest: %w",
				&parentManifestUnreadableError{Err: errors.New("authentication failed")}),
			expectedStatus:           catalog.BackupStatusChainBroken,
			expectedReason:           catalog.BackupErrorParentManifestMissing,
			expectedFailedStorageIDs: nil,
		},
		{
			name: "fails with a read failure naming every copy's storage when one storage does not open",
			downloadErr: fmt.Errorf("fetch parent manifest: %w",
				&parentManifestOpenError{Err: errors.Join(missingInFirst, unavailableSecond)}),
			expectedStatus:           catalog.BackupStatusError,
			expectedReason:           catalog.BackupErrorStorageReadFailed,
			expectedFailedStorageIDs: []uuid.UUID{firstStorageID, secondStorageID},
		},
		{
			name:                     "fails as an ordinary error without a storage when the temp dir is unavailable",
			downloadErr:              fmt.Errorf("create temp dir: %w", errTempDirUnavailable),
			expectedStatus:           catalog.BackupStatusError,
			expectedReason:           catalog.BackupErrorPgBasebackupFailed,
			expectedFailedStorageIDs: nil,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			failure := getParentManifestFailure(spec, testCase.downloadErr)

			assert.Equal(t, testCase.expectedStatus, failure.Status)
			if assert.NotNil(t, failure.ErrorReason) {
				assert.Equal(t, testCase.expectedReason, *failure.ErrorReason)
			}
			if testCase.expectedFailedStorageIDs == nil {
				assert.Nil(t, failure.StorageFailure)
			} else if assert.NotNil(t, failure.StorageFailure) {
				assert.Equal(t, testCase.expectedFailedStorageIDs, failure.StorageFailure.StorageIDs)
			}
		})
	}
}
