package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type interception struct {
	Command string
	Match   []string
	Marker  string
	Failure string
}

func main() {
	executable, err := os.Executable()
	if err != nil {
		panic(err)
	}
	config, err := os.ReadFile(filepath.Join(filepath.Dir(executable), "command.json"))
	if err != nil {
		panic(err)
	}
	var rule interception
	if err = json.Unmarshal(config, &rule); err != nil {
		panic(err)
	}
	arguments := os.Args[1:]
	if rule.Command == "mise" {
		if strings.Join(arguments, " ") != "run e2e:lifecycle" {
			fmt.Fprintln(os.Stderr, "deliberate recovery failure")
			os.Exit(1)
		}
		rule.Command = os.Getenv("FAILED_LIFECYCLE_PYTHON")
		arguments = []string{os.Getenv("FAILED_LIFECYCLE_SUPERVISOR")}
	} else if matches(arguments, rule.Match) {
		if rule.Marker != "" {
			var contents string
			if rule.Match[0] == "pg_isready" {
				contents = fmt.Sprintf("%s %d", arguments[1], os.Getppid())
			}
			if err = os.WriteFile(rule.Marker, []byte(contents), 0600); err != nil {
				panic(err)
			}
		}
		if rule.Failure != "" {
			fmt.Fprintln(os.Stderr, rule.Failure)
			os.Exit(1)
		}
	}
	// The lifecycle fixture selects the intercepted tool or its own Python supervisor.
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	child := exec.Command(rule.Command, arguments...)
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err = child.Run(); err != nil {
		if child.ProcessState == nil {
			panic(err)
		}
		os.Exit(child.ProcessState.ExitCode())
	}
}

func matches(arguments, patterns []string) bool {
	remainder := " " + strings.Join(arguments, " ") + " "
	for _, pattern := range patterns {
		_, tail, found := strings.Cut(remainder, " "+pattern+" ")
		if !found {
			return false
		}
		remainder = " " + tail
	}
	return true
}
