package process

import (
	"errors"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func processAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
}

// Leave the leader unreaped until the final group signal so its ID cannot be reused.
func (g *processGroup) observe(cmd *exec.Cmd) error {
	for {
		err := unix.Waitid(unix.P_PID, cmd.Process.Pid, &unix.Siginfo{}, unix.WEXITED|unix.WNOWAIT, nil)
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}

// WaitForGroup keeps a replacement WAL receiver from overlapping the previous one.
func (r *Running) WaitForGroup(report func(error)) error {
	pid := r.cmd.Process.Pid
	return r.waitForGroup(func() error { return unix.Kill(-pid, 0) }, report)
}

func (r *Running) waitForGroup(probe func() error, report func(error)) error {
	waitErr := r.Wait()
	var lastReport time.Time
	delay := time.Millisecond
	for {
		err := probe()
		if errors.Is(err, unix.ESRCH) {
			return waitErr
		}
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil && time.Since(lastReport) >= time.Minute {
			report(err)
			lastReport = time.Now()
		}
		<-time.After(delay)
		delay = min(delay*2, time.Second)
	}
}
