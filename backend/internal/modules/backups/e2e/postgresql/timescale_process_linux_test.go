package postgresql

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func prepareServerProcess(_ *exec.Cmd)          {}
func stopServerProcess(command *exec.Cmd) error { return command.Process.Signal(syscall.SIGTERM) }

// HasDescendant reads /proc, because the server starts the client tools as its own children and
// reports nothing about them.
func (p *timescaleServerProcess) HasDescendant(t *testing.T, commandName string) bool {
	t.Helper()

	statPaths, err := filepath.Glob("/proc/[0-9]*/stat")
	require.NoError(t, err)

	childrenByParent := map[int][]int{}
	commandNameByID := map[int]string{}

	for _, statPath := range statPaths {
		stat, err := os.ReadFile(statPath)
		if err != nil {
			continue
		}

		processID, parentID, name, isParsed := parseProcessStat(string(stat))
		if !isParsed {
			continue
		}

		childrenByParent[parentID] = append(childrenByParent[parentID], processID)
		commandNameByID[processID] = name
	}

	pendingIDs := []int{p.command.Process.Pid}
	for len(pendingIDs) > 0 {
		processID := pendingIDs[0]
		pendingIDs = pendingIDs[1:]

		for _, childID := range childrenByParent[processID] {
			if commandNameByID[childID] == commandName {
				return true
			}

			pendingIDs = append(pendingIDs, childID)
		}
	}

	return false
}

// parseProcessStat reads "pid (comm) state ppid ...", where comm may itself hold spaces and
// parentheses.
func parseProcessStat(stat string) (int, int, string, bool) {
	nameStart := strings.Index(stat, "(")
	nameEnd := strings.LastIndex(stat, ")")
	if nameStart < 0 || nameEnd < nameStart {
		return 0, 0, "", false
	}

	processID, err := strconv.Atoi(strings.TrimSpace(stat[:nameStart]))
	if err != nil {
		return 0, 0, "", false
	}

	fields := strings.Fields(stat[nameEnd+1:])
	if len(fields) < 2 {
		return 0, 0, "", false
	}

	parentID, err := strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, "", false
	}

	return processID, parentID, stat[nameStart+1 : nameEnd], true
}
