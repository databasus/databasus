package main

import (
	"os/exec"
	"syscall"
)

func prepareDesktopProcess(_ *exec.Cmd) {}

func stopDesktopProcess(command *exec.Cmd) error {
	return command.Process.Signal(syscall.SIGTERM)
}
