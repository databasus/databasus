package apptest

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"databasus-backend/internal/lib/testwait"
)

const (
	BeforeCreation     = "creating local storage file"
	BeforeRegistration = "registering local storage file"
	AfterRegistration  = "writing local storage file"
)

type storageWriteObserver struct {
	slog.Handler
	active atomic.Pointer[StorageWriteBarrier]
}

func WithStorageWriteBarriers() Option {
	return func(applied *settings) { applied.storageWrites = &storageWriteObserver{Handler: slog.DiscardHandler} }
}

type StorageWriteBarrier struct {
	stage      string
	pattern    string
	arrivals   chan string
	released   chan struct{}
	release    sync.Once
	registered sync.Map
}

func (a *App) HoldLocalWrites(t *testing.T, stage, pattern string) *StorageWriteBarrier {
	t.Helper()
	barrier := &StorageWriteBarrier{
		stage:    stage,
		pattern:  pattern,
		arrivals: make(chan string, 16),
		released: make(chan struct{}),
	}
	a.storageWrites.active.Store(barrier)
	t.Cleanup(barrier.Release)
	return barrier
}

func (o *storageWriteObserver) Handle(ctx context.Context, record slog.Record) error {
	barrier := o.active.Load()
	if barrier != nil && record.Message == AfterRegistration {
		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key == "file_name" {
				barrier.registered.Store(attr.Value.String(), true)
			}
			return true
		})
	}
	if barrier == nil || record.Message != barrier.stage {
		return nil
	}
	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key != "file_name" || !strings.Contains(attr.Value.String(), barrier.pattern) {
			return true
		}
		select {
		case <-barrier.released:
			return false
		case <-ctx.Done():
			return false
		case barrier.arrivals <- attr.Value.String():
		}
		select {
		case <-barrier.released:
		case <-ctx.Done():
		}
		return false
	})
	return nil
}

func (b *StorageWriteBarrier) Wait(t *testing.T) string {
	t.Helper()
	var name string
	testwait.Until(t, b.stage, func(context.Context) error {
		select {
		case name = <-b.arrivals:
			return nil
		default:
			return fmt.Errorf("waiting for %s", b.pattern)
		}
	})
	return name
}

func (b *StorageWriteBarrier) Release() { b.release.Do(func() { close(b.released) }) }

func (b *StorageWriteBarrier) HasRegistered(name string) bool {
	_, ok := b.registered.Load(name)
	return ok
}
