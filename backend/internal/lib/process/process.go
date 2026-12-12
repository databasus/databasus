package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
)

type Spec struct {
	Path string
	Args []string
	// Env is added to the environment the backend runs with; a variable set in both takes the
	// value from Env.
	UnsetEnv []string
	Env      []string
	Dir      string
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	// On Linux StopSignal is sent to the process group when ctx ends; nil sends SIGKILL at once.
	StopSignal os.Signal
	// KillAfter is how long the group may take to exit after StopSignal before SIGKILL. It also
	// bounds how long Wait waits for more output from pipes that a child keeps open after the tool
	// exited. The time Stdout takes to accept output does not count against it.
	KillAfter time.Duration
}

type Running struct {
	ctx    context.Context
	cmd    *exec.Cmd
	group  processGroup
	drains []*outputDrain
}

func Start(ctx context.Context, spec Spec) (*Running, error) {
	return start(ctx, spec, &Running{})
}

func start(ctx context.Context, spec Spec, r *Running) (*Running, error) {
	// Callers select an executable and separate arguments; no shell interprets the command.
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	cmd := exec.CommandContext(ctx, spec.Path, spec.Args...)
	if len(spec.Env) > 0 || len(spec.UnsetEnv) > 0 {
		environment := slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
			name, _, _ := strings.Cut(entry, "=")
			return slices.ContainsFunc(spec.UnsetEnv, func(key string) bool {
				if runtime.GOOS == "windows" {
					return strings.EqualFold(name, key)
				}
				return name == key
			})
		})
		environment = append(environment, spec.Env...)
		cmd.Env = environment
	}
	cmd.Dir = spec.Dir
	cmd.Stdin = spec.Stdin
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr

	r.ctx = ctx
	r.cmd = cmd
	cmd.WaitDelay = spec.KillAfter
	if err := r.attachOutput(spec, os.Pipe); err != nil {
		return nil, err
	}
	if err := r.group.launch(ctx, cmd, spec); err != nil {
		for _, drain := range r.drains {
			drain.closeBothEnds()
		}
		return nil, fmt.Errorf("start %s: %w", spec.Path, errors.Join(ctx.Err(), err))
	}
	for _, drain := range r.drains {
		drain.start(ctx)
	}
	return r, nil
}

func (r *Running) Wait() error {
	observeErr := r.group.observe(r.cmd)
	if observeErr != nil {
		r.group.force()
	}
	exitedAt := time.Now()
	for _, drain := range r.drains {
		drain.limitReads(exitedAt)
	}
	var copyErr error
	for _, drain := range r.drains {
		<-drain.done
		if copyErr == nil {
			copyErr = drain.copyErr
		}
	}
	cleanupErr := r.group.finish()
	waitErr := r.cmd.Wait()
	if waitErr == nil {
		waitErr = copyErr
	}
	if ctxErr := r.ctx.Err(); ctxErr != nil {
		exitErr, hasExitErr := errors.AsType[*exec.ExitError](waitErr)
		waitErr = ctxErr
		if hasExitErr {
			waitErr = fmt.Errorf("%w: %w", ctxErr, exitErr)
		}
	}
	if err := errors.Join(waitErr, observeErr, cleanupErr); err != nil {
		return fmt.Errorf("run %s: %w", r.cmd.Path, err)
	}
	return nil
}

func Run(ctx context.Context, spec Spec) error {
	running, err := Start(ctx, spec)
	if err != nil {
		return err
	}

	return running.Wait()
}

// CombinedOutput runs the tool and returns what it wrote to stdout and stderr together; it ignores
// Stdout and Stderr of spec.
func CombinedOutput(ctx context.Context, spec Spec) ([]byte, error) {
	var output bytes.Buffer
	spec.Stdout = &output
	spec.Stderr = &output

	err := Run(ctx, spec)

	return output.Bytes(), err
}
