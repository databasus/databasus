package backuping

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

var errCopyQueryFailed = errors.New("connection reset by peer")

func TestIsParentChainBroken(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name          string
		resolveErr    error
		isChainBroken bool
	}{
		{"breaks the chain when the parent backup is missing", errParentBackupMissing, true},
		{"breaks the chain when no stored copy of the parent holds a manifest", errParentManifestNotStored, true},
		{
			"keeps the chain when the copy lookup of the parent fails",
			fmt.Errorf("look up the copies of the parent backup: %w", errCopyQueryFailed),
			false,
		},
		{
			"keeps the chain when the parent lookup fails",
			fmt.Errorf("look up parent backup: %w", errCopyQueryFailed),
			false,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, testCase.isChainBroken, isParentChainBroken(testCase.resolveErr))
		})
	}
}
