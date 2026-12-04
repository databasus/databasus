package sshexec

import "sync"

// cappedBuffer keeps the first limit bytes written to it and drops the rest. The SSH library writes
// to it from its own goroutine while the caller may read it.
type cappedBuffer struct {
	limit   int
	mutex   sync.Mutex
	content []byte
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	room := b.limit - len(b.content)
	if room > 0 {
		b.content = append(b.content, p[:min(room, len(p))]...)
	}

	return len(p), nil
}

func (b *cappedBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	return string(b.content)
}
