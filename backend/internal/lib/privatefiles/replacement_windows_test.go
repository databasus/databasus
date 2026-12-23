package privatefiles

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func blockRename(t *testing.T, destination string) {
	t.Helper()

	// The reader permits writes but denies delete sharing, which the rename requires.
	reader, err := os.Open(destination)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
}
