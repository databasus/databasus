package recovery

import (
	"bytes"
	"context"
	"fmt"
	"runtime/pprof"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testwait"
)

func TestJournalStatus(t *testing.T) {
	t.Parallel()

	t.Run("reads the accepted operation when polling during an update", func(t *testing.T) {
		t.Parallel()
		directory := NewDirectory(t.TempDir())
		require.NoError(t, directory.Ensure())
		store := NewJournalStore(directory)
		service := new(Service)
		service.journal = store
		operation := new(Operation)
		operation.ID = uuid.New()
		operation.Phase = PhaseImported
		operation.Origin = OriginUpload
		operation.CreatedAt = time.Now()
		var journal Journal
		journal.Operation = operation
		require.NoError(t, store.Write(journal))

		statuses := make(chan statusRead, 1)
		func() {
			store.mutex.Lock()
			defer store.mutex.Unlock()
			go pollJournalStatus(service, statuses)
			waitForBlockedReader(t, statuses)

			operation.IsApplyAccepted = true
			require.NoError(t, store.Write(journal))
		}()

		read := <-statuses
		require.NoError(t, read.err)
		require.NotNil(t, read.status)
		require.Equal(t, operation.ID, read.status.ID)
		require.Equal(t, StatusApplying, read.status.Status)
		latest, err := service.GetLatestRecovery()
		require.NoError(t, err)
		require.Equal(t, read.status, latest)
	})
}

type statusRead struct {
	status *Recovery
	err    error
}

func pollJournalStatus(service *Service, statuses chan<- statusRead) {
	status, err := service.GetLatestRecovery()
	statuses <- statusRead{status: status, err: err}
}

func waitForBlockedReader(t *testing.T, statuses <-chan statusRead) {
	t.Helper()
	testwait.Until(t, "the status reader to wait for the journal", func(context.Context) error {
		select {
		case read := <-statuses:
			require.NoError(t, read.err)
			require.NotNil(t, read.status)
			t.Fatalf("reader returned %s during the update", read.status.Status)
		default:
		}

		var dump bytes.Buffer
		if err := pprof.Lookup("goroutine").WriteTo(&dump, 2); err != nil {
			return err
		}
		for stack := range bytes.SplitSeq(dump.Bytes(), []byte("\n\n")) {
			if bytes.Contains(stack, []byte(".pollJournalStatus(")) &&
				bytes.Contains(stack, []byte("GetLatestRecovery")) &&
				bytes.Contains(stack, []byte("[sync.Mutex.Lock")) {
				return nil
			}
		}
		return fmt.Errorf("reader has not reached the mutex")
	})
}
