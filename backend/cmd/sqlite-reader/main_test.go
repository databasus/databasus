package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/testplatform"
	"databasus-backend/internal/lib/testwait"
)

func TestSqliteReader(t *testing.T) {
	t.Parallel()

	t.Run("deletes its own file as soon as it starts", func(t *testing.T) {
		t.Parallel()
		testplatform.Require(t, "cmd/sqlite-reader")
		readerPath := buildReader(t)
		databasePath := createDatabase(t, 10)

		session := startReader(t, readerPath)
		session.sendRequest(t, readerprotocol.Request{Operation: readerprotocol.OperationCheck, Path: databasePath})

		require.NoError(t, session.command.Wait())
		assert.NoFileExists(t, readerPath)
	})

	t.Run("exits and releases the database when its input closes while its output is blocked", func(t *testing.T) {
		t.Parallel()
		databasePath := createDatabase(t, 20000)
		application := openDatabase(t, databasePath)

		session := startReader(t, buildReader(t))
		session.sendRequest(t, readerprotocol.Request{Operation: readerprotocol.OperationCopy, Path: databasePath})

		testwait.Until(t, "the reader holds the database while its output is blocked", func(ctx context.Context) error {
			_, err := application.ExecContext(ctx, "INSERT INTO numbers(padding) VALUES (randomblob(10))")
			if err == nil {
				return errors.New("the application could still write")
			}

			return nil
		})

		require.NoError(t, session.stdin.Close())

		var exitErr *exec.ExitError
		require.ErrorAs(t, session.command.Wait(), &exitErr)
		_, err := application.ExecContext(t.Context(), "INSERT INTO numbers(padding) VALUES (randomblob(10))")
		require.NoError(t, err)
	})
}

type readerSession struct {
	command *exec.Cmd
	stdin   interface {
		Write([]byte) (int, error)
		Close() error
	}
	stdout *bufio.Reader
}

func startReader(t *testing.T, readerPath string) *readerSession {
	t.Helper()

	command := exec.CommandContext(t.Context(), readerPath)

	stdin, err := command.StdinPipe()
	require.NoError(t, err)

	stdout, err := command.StdoutPipe()
	require.NoError(t, err)

	require.NoError(t, command.Start())

	session := &readerSession{command: command, stdin: stdin, stdout: bufio.NewReader(stdout)}

	readyLine, err := session.stdout.ReadString('\n')
	require.NoError(t, err)
	require.Equal(t, readerprotocol.ReadyLine+"\n", readyLine)

	return session
}

func (s *readerSession) sendRequest(t *testing.T, request readerprotocol.Request) {
	t.Helper()

	requestLine, err := readerprotocol.EncodeRequestLine(request)
	require.NoError(t, err)

	_, err = s.stdin.Write(requestLine)
	require.NoError(t, err)
}

func buildReader(t *testing.T) string {
	t.Helper()

	readerPath := filepath.Join(t.TempDir(), "sqlite-reader.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", readerPath, ".")
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)

	return readerPath
}

// createDatabase writes rows of random bytes in rollback journal mode, so the copy outgrows a pipe
// buffer and the read transaction blocks writers while it lasts.
func createDatabase(t *testing.T, rowCount int) string {
	t.Helper()

	databasePath := filepath.Join(t.TempDir(), "app.db")
	createdDatabase := openDatabase(t, databasePath)

	_, err := createdDatabase.ExecContext(t.Context(), "CREATE TABLE numbers(value INTEGER PRIMARY KEY, padding BLOB)")
	require.NoError(t, err)

	_, err = createdDatabase.ExecContext(t.Context(),
		"WITH RECURSIVE sequence(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM sequence WHERE n < ?) "+
			"INSERT INTO numbers(padding) SELECT randomblob(500) FROM sequence", rowCount)
	require.NoError(t, err)

	return databasePath
}

func openDatabase(t *testing.T, databasePath string) *sql.DB {
	t.Helper()

	openedDatabase, err := sql.Open("sqlite", databasePath)
	require.NoError(t, err)

	openedDatabase.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = openedDatabase.Close() })

	// Without a busy timeout a write the reader blocks fails at once instead of waiting for it.
	_, err = openedDatabase.ExecContext(t.Context(), "PRAGMA busy_timeout = 0")
	require.NoError(t, err)

	return openedDatabase
}
