//go:build unix

package process

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

type processGroup struct {
	cmd        *exec.Cmd
	mu         sync.Mutex
	timer      *time.Timer
	timerDone  chan struct{}
	isFinished bool
	stopErr    error
}

func (g *processGroup) launch(_ context.Context, cmd *exec.Cmd, spec Spec) error {
	g.cmd = cmd
	cmd.SysProcAttr = processAttributes()
	cmd.Cancel = func() error {
		g.mu.Lock()
		defer g.mu.Unlock()
		if g.isFinished {
			return nil
		}
		if spec.StopSignal == nil {
			return g.signal(syscall.SIGKILL)
		}
		g.timerDone = make(chan struct{})
		g.timer = time.AfterFunc(spec.KillAfter, func() { defer close(g.timerDone); g.force() })
		signal, ok := spec.StopSignal.(syscall.Signal)
		if !ok {
			return ErrUnsupportedSignal
		}
		return g.signal(signal)
	}
	return cmd.Start()
}

func (g *processGroup) signal(signal syscall.Signal) error {
	pid := g.cmd.Process.Pid
	if pid <= 0 {
		return syscall.EINVAL
	}
	err := syscall.Kill(-pid, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		g.stopErr = fmt.Errorf("signal process group %d: %w", pid, err)
		return g.stopErr
	}
	return nil
}

func (g *processGroup) force() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.isFinished {
		_ = g.signal(syscall.SIGKILL)
	}
}

func (g *processGroup) finish() error {
	g.mu.Lock()
	g.isFinished = true
	isFiring := g.timer != nil && !g.timer.Stop()
	_ = g.signal(syscall.SIGKILL)
	g.mu.Unlock()
	if isFiring {
		<-g.timerDone
	}
	return g.stopErr
}
