package physical

import (
	"context"
	"time"
)

type byteStallSpec struct {
	Counter   *byteCounter
	Backup    BaseBackupSpec
	StartedAt time.Time
	OnStall   func(cause error)
}

func watchByteStall(ctx context.Context, spec byteStallSpec) {
	ticker := time.NewTicker(spec.Backup.StallPollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if cause := detectStall(spec, spec.Backup.Clock.Now()); cause != nil {
				spec.OnStall(cause)
				return
			}
		}
	}
}

// detectStall never counts time spent in the output against pg_basebackup: a slow storage holds
// the write in progress, and the source's limit starts again when that write returns.
func detectStall(spec byteStallSpec, now time.Time) error {
	if writeStartedAt, isWriting := spec.Counter.getWriteStartedAt(); isWriting {
		if now.Sub(writeStartedAt) > spec.Backup.OutputStallTimeout {
			return errOutputStall
		}

		return nil
	}

	if lastWriteEndedAt, hasWritten := spec.Counter.getLastWriteEndedAt(); hasWritten {
		if now.Sub(lastWriteEndedAt) > spec.Backup.SourceStallTimeout {
			return errSourceStall
		}

		return nil
	}

	if now.Sub(spec.StartedAt) > spec.Backup.FirstByteTimeout {
		return errSourceStall
	}

	return nil
}
