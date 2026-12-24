package apptest

import (
	"context"
	"io"
	"path/filepath"
	"sync"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

type ReadDelay struct {
	once      sync.Once
	blockOnce sync.Once
	mu        sync.Mutex
	name      string
	prefix    int
	blocked   chan struct{}
	released  chan struct{}
}

func NewReadDelay() *ReadDelay {
	return &ReadDelay{
		blocked:  make(chan struct{}),
		released: make(chan struct{}),
	}
}

func (d *ReadDelay) GetBlocked() <-chan struct{} { return d.blocked }

func (d *ReadDelay) Option() Option {
	return func(settings *settings) { settings.readDelay = d }
}

func (d *ReadDelay) Hold(name string, prefix int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.name = filepath.Base(name)
	d.prefix = prefix
}

func (d *ReadDelay) Release() { d.once.Do(func() { close(d.released) }) }

func (d *ReadDelay) Wrap(storage storages.Module) storages.Module {
	return delayedStorage{Module: storage, delay: d}
}

type delayedStorage struct {
	storages.Module
	delay *ReadDelay
}

func (s delayedStorage) GetStorageReader(ctx context.Context, id uuid.UUID) (storages.StorageReader, error) {
	reader, err := s.Module.GetStorageReader(ctx, id)
	if err != nil {
		return nil, err
	}
	return delayedReader{StorageReader: reader, delay: s.delay}, nil
}

type delayedReader struct {
	storages.StorageReader
	delay *ReadDelay
}

func (r delayedReader) OpenFile(ctx context.Context, name string) (io.ReadCloser, error) {
	file, err := r.StorageReader.OpenFile(ctx, name)
	if err != nil {
		return nil, err
	}
	r.delay.mu.Lock()
	defer r.delay.mu.Unlock()
	if filepath.Base(name) != r.delay.name {
		return file, nil
	}
	return &delayedFile{
		ReadCloser: file,
		remaining:  r.delay.prefix,
		onBlock:    func() { r.delay.blockOnce.Do(func() { close(r.delay.blocked) }) },
		released:   r.delay.released,
	}, nil
}

type delayedFile struct {
	io.ReadCloser
	remaining int
	onBlock   func()
	released  <-chan struct{}
}

// A blocked filesystem read can outlive cancellation and exhaust the shutdown budget.
func (f *delayedFile) Read(buffer []byte) (int, error) {
	if f.remaining == 0 {
		f.onBlock()
		<-f.released
		return f.ReadCloser.Read(buffer)
	}
	count, err := f.ReadCloser.Read(buffer[:min(len(buffer), f.remaining)])
	f.remaining -= count
	return count, err
}
