package process

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"databasus-backend/internal/lib/background"
)

type outputDrain struct {
	reader, toolEnd *os.File
	target          io.Writer
	readLimit       time.Duration
	group           *processGroup
	readGuard
	done    chan struct{}
	copyErr error
}

func (d *outputDrain) start(ctx context.Context) {
	_ = d.toolEnd.Close()

	go func() {
		defer func() {
			d.mu.Lock()
			defer d.mu.Unlock()
			_ = d.reader.Close()
			close(d.done)
		}()

		d.copyErr = background.RunRecovering(ctx, func(context.Context) error {
			_, err := io.Copy(d.target, d)
			if d.hasExpired() {
				return exec.ErrWaitDelay
			}

			return err
		})
	}()
}

func (d *outputDrain) closeBothEnds() {
	_ = d.toolEnd.Close()
	_ = d.reader.Close()
}

func (r *Running) attachOutput(spec Spec, pipe func() (*os.File, *os.File, error)) error {
	for _, stream := range []struct {
		target io.Writer
		dest   *io.Writer
	}{{spec.Stdout, &r.cmd.Stdout}, {spec.Stderr, &r.cmd.Stderr}} {
		if !needsOutputDrain(stream.target) {
			continue
		}
		if len(r.drains) > 0 && isSameWriter(spec.Stdout, spec.Stderr) {
			*stream.dest = r.cmd.Stdout
			continue
		}
		reader, writer, err := pipe()
		if err != nil {
			for _, drain := range r.drains {
				drain.closeBothEnds()
			}
			return fmt.Errorf("create output pipe: %w", err)
		}
		*stream.dest = writer
		r.drains = append(
			r.drains,
			&outputDrain{
				reader:    reader,
				toolEnd:   writer,
				target:    stream.target,
				readLimit: spec.KillAfter,
				group:     &r.group,
				done:      make(chan struct{}),
			},
		)
	}
	return nil
}

func needsOutputDrain(stdout io.Writer) bool {
	if stdout == nil {
		return false
	}

	_, isFile := stdout.(*os.File)

	return !isFile
}

// isSameWriter recovers because comparing two writers of an uncomparable type panics.
func isSameWriter(first, second io.Writer) (isSame bool) {
	defer func() {
		if recover() != nil {
			isSame = false
		}
	}()

	return first == second
}
