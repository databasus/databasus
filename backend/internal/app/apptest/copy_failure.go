package apptest

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testwait"
)

type CopyFailure struct {
	Operation, ID string
	LastError     string
	Response      []byte
	ReadLogs      func() string
}

func CheckCopyFailure(t *testing.T, failure CopyFailure) {
	t.Helper()

	hasRefusal := strings.Contains(failure.LastError, "Access Denied")
	require.True(t, hasRefusal)

	testwait.Until(t, "the copy failure is logged", func(context.Context) error {
		for line := range strings.SplitSeq(failure.ReadLogs(), "\n") {
			if strings.Contains(line, failure.Operation) && strings.Contains(line, failure.ID) &&
				strings.Contains(line, "Access Denied") {
				return nil
			}
		}

		return errCopyFailureNotLogged
	})

	diagnostics := string(failure.Response) + "\n" + failure.LastError + "\n" + failure.ReadLogs()
	for _, marker := range []string{copySignature, copyAccessKey, "bucket.example.com"} {
		hasMarker := strings.Contains(diagnostics, marker)
		require.False(t, hasMarker, "S3 diagnostic exposed sensitive provider text")
	}
}
