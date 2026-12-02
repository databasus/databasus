package physical

import (
	"io"
	"sync/atomic"
	"time"

	"databasus-backend/internal/lib/clock"
)

// byteCounter tells the stall watcher which side the stream waits for: a write in progress is time
// spent in the output, and the time after a write ends is time spent waiting for pg_basebackup.
type byteCounter struct {
	writer io.Writer
	clock  clock.Source
	bytes  atomic.Int64
	// Both hold Unix nanoseconds, and zero means unset.
	writeStartedAt   atomic.Int64
	lastWriteEndedAt atomic.Int64
}

func newByteCounter(writer io.Writer, source clock.Source) *byteCounter {
	return &byteCounter{writer: writer, clock: source}
}

func (b *byteCounter) Write(p []byte) (int, error) {
	var written int

	err := b.runOutputWrite(func() error {
		var err error
		written, err = b.writer.Write(p)

		return err
	})
	if written > 0 {
		b.bytes.Add(int64(written))
	}

	return written, err
}

func (b *byteCounter) GetBytesWritten() int64 { return b.bytes.Load() }

// runOutputWrite marks write as time spent in the output, so the watcher measures it against the
// output's limit rather than pg_basebackup's.
func (b *byteCounter) runOutputWrite(write func() error) error {
	b.writeStartedAt.Store(b.clock.Now().UnixNano())
	defer func() {
		b.lastWriteEndedAt.Store(b.clock.Now().UnixNano())
		b.writeStartedAt.Store(0)
	}()

	return write()
}

func (b *byteCounter) getWriteStartedAt() (time.Time, bool) {
	return getStoredTime(&b.writeStartedAt)
}

func (b *byteCounter) getLastWriteEndedAt() (time.Time, bool) {
	return getStoredTime(&b.lastWriteEndedAt)
}

func getStoredTime(stored *atomic.Int64) (time.Time, bool) {
	unixNano := stored.Load()
	if unixNano == 0 {
		return time.Time{}, false
	}

	return time.Unix(0, unixNano).UTC(), true
}
