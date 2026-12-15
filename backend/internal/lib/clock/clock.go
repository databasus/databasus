// Package clock gives the time that drives behavior, so a test can move it instead of waiting.
package clock

import (
	"context"
	"time"
)

// Source returns the current time in UTC.
type Source interface {
	Now() time.Time
	WithTimeout(context.Context, time.Duration) (context.Context, context.CancelFunc)
}

type system struct{}

func NewSystem() Source {
	return system{}
}

func (system) Now() time.Time {
	return time.Now().UTC()
}

func (system) WithTimeout(ctx context.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, duration)
}
