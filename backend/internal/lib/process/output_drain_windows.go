package process

import (
	"sync"
	"time"
)

// Anonymous Windows pipes cannot interrupt a pending read with SetReadDeadline.
// Terminating the job closes the last inherited write handles.
type readGuard struct {
	mu        sync.Mutex
	hasExited bool
	isReading bool
	isExpired bool
	timer     *time.Timer
	joined    chan struct{}
}

func (d *outputDrain) limitReads(at time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.hasExited = true
	if d.isReading {
		d.arm(at)
	}
}

func (d *outputDrain) arm(at time.Time) {
	if d.readLimit <= 0 || d.isExpired {
		return
	}
	joined := make(chan struct{})
	d.joined = joined
	d.timer = time.AfterFunc(time.Until(at.Add(d.readLimit)), func() {
		defer close(joined)
		d.mu.Lock()
		if !d.isReading || d.joined != joined {
			d.mu.Unlock()
			return
		}
		d.isExpired = true
		d.mu.Unlock()
		d.group.force()
	})
}

func (d *outputDrain) Read(buffer []byte) (int, error) {
	d.mu.Lock()
	d.isReading = true
	if d.hasExited {
		d.arm(time.Now())
	}
	d.mu.Unlock()

	n, err := d.reader.Read(buffer)

	d.mu.Lock()
	d.isReading = false
	timer, joined := d.timer, d.joined
	d.timer, d.joined = nil, nil
	d.mu.Unlock()
	if timer != nil && !timer.Stop() {
		<-joined
	}

	return n, err
}

func (d *outputDrain) hasExpired() bool { return d.isExpired }
