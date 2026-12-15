package clock

import (
	"context"
	"sync"
	"time"
)

// Manual stands still until the test moves it.
type Manual struct {
	mutex     sync.Mutex
	now       time.Time
	deadlines map[*deadline]struct{}
}

func NewManual(start time.Time) *Manual {
	return &Manual{mutex: sync.Mutex{}, now: start.UTC(), deadlines: make(map[*deadline]struct{})}
}

func (m *Manual) Now() time.Time {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	return m.now
}

func (m *Manual) Advance(duration time.Duration) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.set(m.now.Add(duration))
}

func (m *Manual) Set(now time.Time) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.set(now.UTC())
}

type deadline struct {
	at     time.Time
	cancel context.CancelFunc
}

// A stalled manual clock must not leave a test waiting indefinitely.
func (m *Manual) WithTimeout(ctx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(ctx, duration)
	m.mutex.Lock()
	timer := &deadline{at: m.now.Add(duration), cancel: cancel}
	m.deadlines[timer] = struct{}{}
	m.mutex.Unlock()
	return ctx, func() {
		cancel()
		m.mutex.Lock()
		delete(m.deadlines, timer)
		m.mutex.Unlock()
	}
}

func (m *Manual) set(now time.Time) {
	m.now = now
	for timer := range m.deadlines {
		if !now.Before(timer.at) {
			timer.cancel()
			delete(m.deadlines, timer)
		}
	}
}
