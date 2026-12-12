package process

import (
	"errors"
	"os"
	"sync"
	"time"
)

type readGuard struct {
	mu          sync.Mutex
	hasExited   bool
	deadlineErr error
	isExpired   bool
}

func (d *outputDrain) limitReads(at time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	select {
	case <-d.done:
		return
	default:
	}
	d.hasExited = true
	d.setDeadline(at)
}

func (d *outputDrain) setDeadline(at time.Time) {
	if d.readLimit <= 0 {
		return
	}
	if err := d.reader.SetReadDeadline(at.Add(d.readLimit)); err != nil && !errors.Is(err, os.ErrClosed) {
		d.deadlineErr = err
		_ = d.reader.Close()
		d.group.force()
	}
}

func (d *outputDrain) Read(buffer []byte) (int, error) {
	d.mu.Lock()
	if d.hasExited {
		d.setDeadline(time.Now())
	}
	d.mu.Unlock()
	n, err := d.reader.Read(buffer)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.deadlineErr != nil {
		return n, d.deadlineErr
	}
	if errors.Is(err, os.ErrDeadlineExceeded) {
		d.isExpired = true
		d.group.force()
	}
	return n, err
}

func (d *outputDrain) hasExpired() bool { return d.isExpired }
