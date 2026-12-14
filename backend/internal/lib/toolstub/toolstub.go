// Package toolstub records invocations of replacement database clients.
package toolstub

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

const InvocationSeparator = "--- toolstub invocation ---"

// Stub is a written stub tool and the files it records into.
type Stub struct {
	argsPath  string
	stdinPath string
}

// Write writes the stub as an executable at path, creating its directories, so a test can place it
// where the code looks for the real tool.
func Write(t *testing.T, path string, spec Spec) *Stub {
	t.Helper()
	return new(Installation).Write(t, path, spec)
}

// Installation shares one immutable executable between client names. Each path
// keeps its own invocation settings and recording files.
type Installation struct {
	executable string
}

func (installation *Installation) Write(t *testing.T, path string, spec Spec) *Stub {
	t.Helper()

	if runtime.GOOS == "windows" && !strings.HasSuffix(path, ".exe") {
		path += ".exe"
	}
	recordDir := t.TempDir()
	stub := &Stub{
		argsPath:  filepath.Join(recordDir, "args"),
		stdinPath: filepath.Join(recordDir, "stdin"),
	}

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	if spec.Script == "" {
		payload, err := json.Marshal(Invocation{Spec: spec, ArgsPath: stub.argsPath, StdinPath: stub.stdinPath})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path+".json", payload, 0o600))
		if installation.executable == "" {
			binary, err := getClient(t)
			require.NoError(t, err)
			require.NoError(t, WriteExecutable(path, string(binary)))
			installation.executable = path
		} else {
			require.NoError(t, os.Link(installation.executable, path))
		}
		return stub
	}
	script := "#!/bin/sh\n" +
		"echo '" + InvocationSeparator + "' >> '" + stub.argsPath + "'\n" +
		"for arg in \"$@\"; do printf '%s\\n' \"$arg\" >> '" + stub.argsPath + "'; done\n"

	if spec.IsReadingStdin {
		script += "cat >> '" + stub.stdinPath + "'\n"
	}

	script += spec.Script + "\n"

	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, WriteExecutable(path, script))

	return stub
}

// WriteExecutable holds syscall.ForkLock while the file is open for writing. A process another
// test forks meanwhile would inherit the open descriptor until its exec, and starting the stub in
// that window fails with "text file busy".
func WriteExecutable(path, script string) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()

	return os.WriteFile(path, []byte(script), 0o700)
}

// GetInvocations returns the arguments of every start of the stub, in the order of the starts.
func (s *Stub) GetInvocations(t *testing.T) [][]string {
	t.Helper()

	recordedArgs, err := os.ReadFile(s.argsPath)
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)

	var invocations [][]string

	for line := range strings.SplitSeq(strings.TrimSuffix(string(recordedArgs), "\n"), "\n") {
		if line == InvocationSeparator {
			invocations = append(invocations, []string{})

			continue
		}

		invocations[len(invocations)-1] = append(invocations[len(invocations)-1], line)
	}

	return invocations
}

// GetLastArgs returns the arguments of the last start, and fails the test when the stub never ran.
func (s *Stub) GetLastArgs(t *testing.T) []string {
	t.Helper()

	invocations := s.GetInvocations(t)
	require.NotEmpty(t, invocations, "the stub tool never ran")

	return invocations[len(invocations)-1]
}

// GetStdin returns everything the stub read from its standard input over all starts.
func (s *Stub) GetStdin(t *testing.T) []byte {
	t.Helper()

	stdin, err := os.ReadFile(s.stdinPath)
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)

	return stdin
}

//nolint:gochecknoglobals // All stubs in one test binary use identical immutable executable bytes.
var clientBuild struct {
	sync.Once
	binary []byte
	err    error
}

func getClient(t *testing.T) ([]byte, error) {
	t.Helper()
	clientBuild.Do(func() {
		path := filepath.Join(t.TempDir(), "tool.exe")
		//nolint:forbidigo // The process package itself uses these fixtures. Importing it creates a test cycle.
		command := exec.CommandContext(
			t.Context(),
			"go",
			"build",
			"-o",
			path,
			"databasus-backend/internal/lib/toolstub/testdata",
		)
		command.Stderr = os.Stderr
		if clientBuild.err = command.Run(); clientBuild.err == nil {
			clientBuild.binary, clientBuild.err = os.ReadFile(path)
		}
	})
	return clientBuild.binary, clientBuild.err
}
