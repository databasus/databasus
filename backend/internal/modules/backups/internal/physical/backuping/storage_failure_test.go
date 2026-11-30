package backuping

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/storages"
)

var errStorageUnavailable = errors.New("storage unavailable")

func TestIsStoredFileMissingEverywhere(t *testing.T) {
	t.Parallel()

	missingInA := fmt.Errorf("open parent.manifest in the storage A: %w", storages.ErrStoredFileNotFound)
	missingInB := fmt.Errorf("open parent.manifest in the storage B: %w", storages.ErrStoredFileNotFound)
	unavailableB := fmt.Errorf("open the storage B of parent.manifest: %w", errStorageUnavailable)

	for _, testCase := range []struct {
		name              string
		openErr           error
		isMissingExpected bool
	}{
		{
			"returns true when every storage reports the file missing",
			fmt.Errorf("open a stored file: %w", errors.Join(missingInA, missingInB)), true,
		},
		{
			"returns false when one storage fails to open",
			fmt.Errorf("open a stored file: %w", errors.Join(missingInA, unavailableB)), false,
		},
		{"returns true when there is no stored copy to open", storages.ErrNoStoredFileReference, true},
		{"returns false when the only storage is unavailable", unavailableB, false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, testCase.isMissingExpected, isStoredFileMissingEverywhere(testCase.openErr))
		})
	}
}
