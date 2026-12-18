package clienttools

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// CheckBinDir reports a missing binDir as a single error, and otherwise every required command
// that is missing or lacks the executable bit.
func CheckBinDir(binDir string, requiredCommands []string) []error {
	if _, err := os.Stat(binDir); errors.Is(err, fs.ErrNotExist) {
		return []error{fmt.Errorf("client tools bin directory not found: %s", binDir)}
	}

	var commandErrors []error
	record := func(command string, err error) {
		commandErrors = append(commandErrors, &fs.PathError{Op: "check", Path: command, Err: err})
	}

	for _, command := range requiredCommands {
		commandPath := GetExecutablePath(binDir, command)

		info, err := os.Stat(commandPath)
		if errors.Is(err, fs.ErrNotExist) {
			record(command, fmt.Errorf("client command not found: %s (%s)", command, commandPath))

			continue
		}

		if err != nil {
			record(command, fmt.Errorf("cannot stat %s (%s): %w", command, commandPath, err))

			continue
		}

		if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0) {
			record(command,
				fmt.Errorf("client command not executable: %s (%s)", command, commandPath),
			)
		}
	}

	return commandErrors
}

func GetExecutablePath(binDir, command string) string {
	return filepath.Join(binDir, GetFileName(runtime.GOOS, command))
}

func GetFileName(targetOS, command string) string {
	if targetOS == "windows" {
		return strings.TrimSuffix(command, ".exe") + ".exe"
	}

	return command
}

func GetCommandName(path string) string { return strings.TrimSuffix(filepath.Base(path), ".exe") }
