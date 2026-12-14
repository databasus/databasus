package pipeline

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/chacha20"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/config"
	"databasus-backend/internal/lib/diskusage"
	"databasus-backend/internal/lib/toolstub"
	"databasus-backend/internal/modules/storages"
)

const dumpBytes = 8 << 20

func getDumpBytes(t *testing.T) []byte {
	t.Helper()
	stream, err := chacha20.NewUnauthenticatedCipher(make([]byte, 32), make([]byte, 12))
	require.NoError(t, err)
	data := make([]byte, dumpBytes)
	stream.XORKeyStream(data, data)
	return data
}

type DiskTarget struct {
	DSN  string
	ID   uuid.UUID
	Path string
}

func streamOnSmallVolume(t *testing.T, open func(string) storages.Module) {
	t.Helper()
	var target DiskTarget
	require.NoError(t, json.NewDecoder(os.Stdin).Decode(&target))
	pipeline := &Pipeline{storages: open(target.DSN)}
	spec := newTestBackupSpec()
	spec.StorageID = target.ID
	spec.FileName = filepath.Base(target.Path)
	disk, err := diskusage.Get(os.TempDir())
	require.NoError(t, err)
	require.Positive(t, disk.FreeBytes)
	require.LessOrEqual(t, disk.FreeBytes, int64(1<<20))
	_, err = pipeline.streamDumpToStorage(t.Context(), backupStream{
		spec:        spec,
		dumpSource:  openPreparedDumpSource(t, pgshared.ClientTools{Root: "/tools"}),
		compression: newZstdStoredCompression(3),
	})
	require.NoError(t, err)
	after, err := diskusage.Get(os.TempDir())
	require.NoError(t, err)
	require.Equal(t, disk.FreeBytes, after.FreeBytes)
}

func CheckDiskBudget(t *testing.T, prepare func() DiskTarget, open func(string) storages.Module) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("platform exclusion: the read-only container runs a Linux test binary")
	}
	if slices.Contains(os.Args, "--small-volume") {
		streamOnSmallVolume(t, open)
		return
	}
	path, err := os.Executable()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	variables, _, err := config.ReadVariables(config.LoadSpec{})
	require.NoError(t, err)
	if marker := variables["DATABASUS_TEST_DOCKER_MARKER"]; marker != "" {
		require.NoError(t, os.WriteFile(marker, nil, 0o600))
	}
	target := prepare()
	tools := pgshared.ClientTools{Root: t.TempDir()}
	data := getDumpBytes(t)
	require.NoError(t, os.WriteFile(filepath.Join(tools.Root, "first"), data[:dumpBytes/2], 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(tools.Root, "last"), data[dumpBytes/2:], 0o600))
	dump := tools.GetExecutable(pgshared.Version16, pgshared.ExecutablePgDump)
	require.NoError(t, os.MkdirAll(filepath.Dir(dump), 0o700))
	require.NoError(t, toolstub.WriteExecutable(dump, `#!/bin/sh
set -eu
cat /tools/first
while [ ! -f /tools/ack ]; do sleep 0.02; done
cat /tools/last
`))
	command := exec.CommandContext(
		ctx,
		"docker",
		"run",
		"--rm",
		"-i",
		"--network=host",
		"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		"--read-only",
		"--tmpfs",
		"/tmp:size=1m,rw",
		"--label",
		"databasus.test-run="+variables["DATABASUS_TEST_RUN_ID"],
		"-v",
		filepath.Clean(path)+":/test:ro", "-v", tools.Root+":/tools:ro",
		"-v", filepath.Dir(target.Path)+":/destination",
		"ubuntu:24.04@sha256:261d8cb462e9e7dba34577fd5e443220b1d9cc650157958bbab4523a5c5124e2",
		"/test",
		"-test.run=^TestStreamBeyondDiskCapacity$",
		"-test.timeout=90s",
		"--",
		"--small-volume",
	)
	var diagnostics bytes.Buffer
	command.Stderr = &diagnostics
	command.Stdout = &diagnostics
	ack, err := command.StdinPipe()
	require.NoError(t, err)
	require.NoError(t, command.Start())
	require.NoError(t, json.NewEncoder(ack).Encode(target))
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	path = target.Path
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			t.Fatalf("receiver exited before the first byte: %v: %s", err, diagnostics.String())
		case <-ticker.C:
		}
		if file, err := os.Stat(path); err == nil && file.Size() > 0 {
			break
		}
	}
	require.NoError(t, os.WriteFile(filepath.Join(tools.Root, "ack"), nil, 0o600))
	require.NoError(t, ack.Close())
	require.NoError(t, <-done, diagnostics.String())
	compressed, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Greater(t, len(compressed), 1<<20)
	checksum := sha256.New()
	size, err := io.Copy(checksum, decodeZstd(t, bytes.NewReader(compressed)))
	require.NoError(t, err)
	require.Equal(t, int64(dumpBytes), size)
	digest := sha256.Sum256(getDumpBytes(t))
	require.Equal(t, digest[:], checksum.Sum(nil))
}
