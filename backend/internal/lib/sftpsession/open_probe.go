package sftpsession

import (
	"context"
	"sync"

	"databasus-backend/internal/lib/background"
)

// OpenProbe opens files and closes them at once without reading, with several opens in flight, so a
// tree of many small files does not wait for one round trip per file in turn.
type OpenProbe struct {
	session   *Session
	slots     chan struct{}
	onResult  func(path string, err error)
	waitGroup sync.WaitGroup
}

// NewOpenProbe keeps at most limit opens in flight. onResult runs on the probe's goroutines, once per
// submitted path, with the error of the open; the caller synchronizes what it touches.
func (s *Session) NewOpenProbe(limit int, onResult func(path string, err error)) *OpenProbe {
	return &OpenProbe{
		session:   s,
		slots:     make(chan struct{}, limit),
		onResult:  onResult,
		waitGroup: sync.WaitGroup{},
	}
}

// Submit waits for a free slot and starts the open of path. It returns at once after the session
// closed, and the open then fails like any call on a closed session.
func (p *OpenProbe) Submit(path string) {
	select {
	case p.slots <- struct{}{}:
	case <-p.session.done:
		p.onResult(path, p.session.ExplainFailure(ErrSessionClosed))

		return
	}

	p.waitGroup.Go(func() {
		defer func() { <-p.slots }()

		err := background.RunRecovering(p.session.ctx, func(_ context.Context) error {
			file, err := p.session.sftpClient.Open(path)
			if err != nil {
				return err
			}

			_ = file.Close()

			return nil
		})

		p.onResult(path, err)
	})
}

func (p *OpenProbe) Wait() {
	p.waitGroup.Wait()
}
