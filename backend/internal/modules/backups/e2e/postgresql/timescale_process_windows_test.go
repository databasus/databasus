package postgresql

import (
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func prepareServerProcess(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}

func stopServerProcess(command *exec.Cmd) error {
	return windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(command.Process.Pid))
}

func (p *timescaleServerProcess) HasDescendant(t *testing.T, commandName string) bool {
	t.Helper()
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	require.NoError(t, err)
	defer windows.CloseHandle(snapshot)
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	parents := map[uint32]uint32{}
	var matches []uint32
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		parents[entry.ProcessID] = entry.ParentProcessID
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), commandName+".exe") {
			matches = append(matches, entry.ProcessID)
		}
	}
	require.True(t, errors.Is(err, windows.ERROR_NO_MORE_FILES), "%v", err)
	for _, pid := range matches {
		for depth := 0; pid != 0 && depth < len(parents); depth++ {
			pid = parents[pid]
			if int(pid) == p.command.Process.Pid {
				return true
			}
		}
	}
	return false
}
