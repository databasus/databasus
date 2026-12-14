package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"databasus-backend/internal/lib/privatefiles"
	"databasus-backend/internal/lib/toolstub"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func appendTo(path string, reader io.Reader) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	check(err)
	_, err = io.Copy(file, reader)
	check(err)
	check(file.Close())
}

func copyFile(source, target string) {
	data, err := os.ReadFile(source)
	check(err)
	check(os.WriteFile(target, data, 0o600))
}

func recordPID(path string) {
	check(os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o600))
}

func main() {
	path, err := os.Executable()
	check(err)
	data, err := os.ReadFile(path + ".json")
	check(err)
	var invocation toolstub.Invocation
	check(json.Unmarshal(data, &invocation))
	spec := invocation.Spec
	if spec.DesktopMarkers != "" {
		checkDesktopClient(invocation)
	}
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "--stub-worker" {
		if spec.IsDelayed {
			_, err = io.Copy(io.Discard, os.Stdin)
			check(err)
			fmt.Fprint(os.Stderr, spec.Diagnostic)
			return
		}
		recordPID(spec.WorkerFile)
		time.Sleep(5 * time.Minute)
		return
	}
	appendTo(
		invocation.ArgsPath,
		strings.NewReader(
			toolstub.InvocationSeparator+"\n"+strings.Join(args, "\n")+strings.Repeat("\n", min(1, len(args))),
		),
	)
	if spec.IsReadingStdin {
		appendTo(invocation.StdinPath, os.Stdin)
	}
	if spec.CountFile != "" {
		appendTo(spec.CountFile, strings.NewReader(spec.CountRecord))
	}
	if spec.IsRejectingZstd && !slices.Contains(args, "--compression-algorithms=zstd") {
		return
	}
	if spec.IsSchemaProbeIgnored && slices.Contains(args, "--no-data") {
		return
	}
	if spec.DefaultsCopy != "" {
		copyFile(strings.TrimPrefix(args[0], "--defaults-file="), spec.DefaultsCopy)
	}
	if spec.ArchiveCopy != "" {
		copyFile(args[len(args)-1], spec.ArchiveCopy)
	}
	if spec.ContentsCopy != "" {
		if args[0] == "-l" {
			fmt.Print(spec.Contents)
			return
		}
		index := slices.Index(args, "-L")
		if index < 0 {
			panic("missing list file")
		}
		copyFile(args[index+1], spec.ContentsCopy)
	}
	if spec.CredentialsRoot != "" {
		for _, key := range []string{"PGPASSFILE", "PGSSLCERT", "PGSSLKEY", "PGSSLROOTCERT"} {
			file := os.Getenv(key)
			info, err := os.Stat(file)
			check(err)
			if info.Size() == 0 || filepath.Dir(filepath.Dir(file)) != spec.CredentialsRoot ||
				runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
				os.Exit(4)
			}
			if runtime.GOOS == "windows" {
				_, err = privatefiles.Read(file)
				check(err)
			}
		}
	}
	if spec.Forward != "" {
		_, err := os.Stat(spec.LeaderFile)
		if spec.LeaderFile == "" || err == nil || slices.Contains(args, "--version") {
			if spec.IsCheckingEnvironment {
				for _, key := range []string{"PGHOSTADDR", "PGSERVICE", "PGSERVICEFILE"} {
					if _, exists := os.LookupEnv(key); exists == spec.IsDesktop {
						os.Exit(3)
					}
					check(os.Unsetenv(key))
				}
			}
			// Only the test fixture supplies the real client executable. Arguments bypass the shell.
			// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
			command := exec.CommandContext(context.Background(), spec.Forward, args...)
			command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := command.Run(); err != nil {
				fmt.Fprint(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	if spec.WorkerFile != "" || spec.IsDelayed {
		// The worker reexecutes this test binary using the path from os.Executable.
		// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
		child := exec.CommandContext(context.Background(), path, "--stub-worker")
		if spec.IsDelayed {
			// The kernel closes the last writer when the parent exits.
			reader, writer, pipeErr := os.Pipe()
			check(pipeErr)
			defer runtime.KeepAlive(writer)
			child.Stdin = reader
		} else {
			child.Stdout = os.Stdout
		}
		child.Stderr = os.Stderr
		check(child.Start())
	}
	if spec.LeaderFile != "" {
		recordPID(spec.LeaderFile)
	}
	if spec.IsWaiting {
		time.Sleep(5 * time.Minute)
	}
	_, err = io.CopyN(os.Stdout, rand.Reader, int64(spec.RandomPrefix))
	check(err)
	for spec.Gate != "" {
		if _, err := os.Stat(spec.Gate); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	_, err = io.CopyN(os.Stdout, rand.Reader, int64(spec.RandomSuffix))
	check(err)
	if spec.Padding > 0 {
		_, err = os.Stdout.Write(make([]byte, spec.Padding))
		check(err)
	}
	fmt.Print(spec.Output)
	if !spec.IsDelayed {
		fmt.Fprint(os.Stderr, spec.Diagnostic)
	}
	os.Exit(spec.ExitCode)
}
