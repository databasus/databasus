package reader

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/background"
)

func TestServeCopy(t *testing.T) {
	t.Parallel()

	t.Run("copies every committed row while an application inserts rows in WAL mode", func(t *testing.T) {
		t.Parallel()
		databasePath := createDatabase(t, "WAL")
		application := openApplication(t, databasePath)
		application.insertNumberedRows(t, 2000)
		rowCountBefore := application.countRows(t)

		inserter := application.startInsertingRows(t)
		copiedDatabase := copyDatabaseThroughReader(t, databasePath)
		inserter.stop(t)

		rowCountAfter := application.countRows(t)
		require.Greater(t, rowCountAfter, rowCountBefore, "the application must write while the copy runs")
		copiedRowCount := requireIntactNumberedRows(t, copiedDatabase)
		assert.GreaterOrEqual(t, copiedRowCount, rowCountBefore)
		assert.LessOrEqual(t, copiedRowCount, rowCountAfter)
	})

	t.Run("copies changes that live only in the WAL file", func(t *testing.T) {
		t.Parallel()
		databasePath := createDatabase(t, "WAL")
		application := openApplication(t, databasePath)
		_, err := application.db.ExecContext(t.Context(), "PRAGMA wal_autocheckpoint = 0")
		require.NoError(t, err)
		application.insertNumberedRows(t, 500)

		walInfo, err := os.Stat(databasePath + walFileSuffix)
		require.NoError(t, err)
		require.Positive(t, walInfo.Size(), "the rows must still be in the WAL file")

		copiedDatabase := copyDatabaseThroughReader(t, databasePath)

		assert.Equal(t, int64(500), requireIntactNumberedRows(t, copiedDatabase))
	})

	t.Run("copies a database in rollback journal mode", func(t *testing.T) {
		t.Parallel()
		databasePath := createDatabase(t, "DELETE")
		application := openApplication(t, databasePath)
		application.insertNumberedRows(t, 300)

		copiedDatabase := copyDatabaseThroughReader(t, databasePath)

		assert.Equal(t, int64(300), requireIntactNumberedRows(t, copiedDatabase))
	})

	t.Run("keeps the user version application id page size rowids and full text index", func(t *testing.T) {
		t.Parallel()
		databasePath := filepath.Join(t.TempDir(), "app.db")
		sourceDatabase := openDatabase(t, databasePath)
		execStatements(t, sourceDatabase,
			"PRAGMA page_size = 8192",
			"PRAGMA journal_mode = WAL",
			"PRAGMA user_version = 42",
			"PRAGMA application_id = 1234",
			"CREATE TABLE notes(body TEXT)",
			"INSERT INTO notes(body) VALUES ('first'), ('second'), ('third'), ('fourth')",
			"DELETE FROM notes WHERE body IN ('first', 'third')",
			"CREATE VIRTUAL TABLE note_search USING fts5(body)",
			"INSERT INTO note_search(body) VALUES ('backup the vault'), ('restore the budget')",
		)
		sourceRowids := queryStrings(t, sourceDatabase, "SELECT rowid || ':' || body FROM notes ORDER BY rowid")

		copiedDatabase := openDatabase(t, copyDatabaseThroughReader(t, databasePath))

		assert.Equal(t, "42", queryStrings(t, copiedDatabase, "PRAGMA user_version")[0])
		assert.Equal(t, "1234", queryStrings(t, copiedDatabase, "PRAGMA application_id")[0])
		assert.Equal(t, "8192", queryStrings(t, copiedDatabase, "PRAGMA page_size")[0])
		assert.Equal(
			t,
			sourceRowids,
			queryStrings(t, copiedDatabase, "SELECT rowid || ':' || body FROM notes ORDER BY rowid"),
		)
		assert.Equal(t, []string{"backup the vault"},
			queryStrings(t, copiedDatabase, "SELECT body FROM note_search WHERE note_search MATCH 'vault'"))
	})

	t.Run("copies a database written by SQLite 3.7.17 in schema format 1", func(t *testing.T) {
		t.Parallel()
		databasePath := filepath.Join(t.TempDir(), "legacy.db")
		fixture, err := os.ReadFile(filepath.Join("testdata", "sqlite-3.7.17-schema-format-1.db"))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(databasePath, fixture, 0o600))

		copiedDatabase := copyDatabaseThroughReader(t, databasePath)

		copiedBytes, err := os.ReadFile(copiedDatabase)
		require.NoError(t, err)
		assert.Equal(t, fixture, copiedBytes)
		requireIntegrity(t, openDatabase(t, copiedDatabase))
	})

	t.Run("creates no WAL or shared memory file for a database in WAL mode at rest", func(t *testing.T) {
		t.Parallel()
		databasePath := createDatabase(t, "WAL")
		application := openApplication(t, databasePath)
		application.insertNumberedRows(t, 100)
		require.NoError(t, application.db.Close())
		require.NoFileExists(t, databasePath+walFileSuffix)

		copiedDatabase := copyDatabaseThroughReader(t, databasePath)

		assert.Equal(t, int64(100), requireIntactNumberedRows(t, copiedDatabase))
		assert.NoFileExists(t, databasePath+walFileSuffix)
		assert.NoFileExists(t, databasePath+shmFileSuffix)
	})
}

func TestServeCheck(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		prepare       func(t *testing.T, databasePath string)
		expectedClass readerprotocol.FailureClass
		messagePart   string
	}{
		{
			name:          "reports a missing file with its path",
			prepare:       func(*testing.T, string) {},
			expectedClass: readerprotocol.FailureClassFileNotFound,
			messagePart:   "no such file",
		},
		{
			name: "reports a text file as no SQLite database",
			prepare: func(t *testing.T, databasePath string) {
				t.Helper()
				require.NoError(t, os.WriteFile(databasePath, []byte(strings.Repeat("plain text\n", 20)), 0o600))
			},
			expectedClass: readerprotocol.FailureClassNotSqliteDatabase,
			messagePart:   "is not an SQLite 3 database",
		},
		{
			name: "reports an SQLite 2 file as no SQLite 3 database",
			prepare: func(t *testing.T, databasePath string) {
				t.Helper()
				sqlite2Header := "** This file contains an SQLite 2.1 database **"
				content := append([]byte(sqlite2Header), make([]byte, 1024)...)
				require.NoError(t, os.WriteFile(databasePath, content, 0o600))
			},
			expectedClass: readerprotocol.FailureClassNotSqliteDatabase,
			messagePart:   "is not an SQLite 3 database",
		},
		{
			name: "reports a WAL file without its shared memory file",
			prepare: func(t *testing.T, databasePath string) {
				t.Helper()
				source := filepath.Join(t.TempDir(), "source.db")
				application := openApplication(t, createDatabaseAt(t, source, "WAL"))
				_, err := application.db.ExecContext(t.Context(), "PRAGMA wal_autocheckpoint = 0")
				require.NoError(t, err)
				application.insertNumberedRows(t, 10)
				for _, suffix := range []string{"", walFileSuffix} {
					data, err := os.ReadFile(source + suffix)
					require.NoError(t, err)
					require.NoError(t, os.WriteFile(databasePath+suffix, data, 0o600))
				}
			},
			expectedClass: readerprotocol.FailureClassWalShmNotAccessible,
			messagePart:   shmFileSuffix,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			databasePath := filepath.Join(t.TempDir(), "my app's data.db")
			testCase.prepare(t, databasePath)

			err := serve(
				t,
				readerprotocol.Request{Operation: readerprotocol.OperationCheck, Path: databasePath},
				io.Discard,
			)

			classifiedErr, isClassified := errors.AsType[*readerprotocol.ClassifiedError](err)
			require.True(t, isClassified, "the error %v must name the failed step", err)
			assert.Equal(t, testCase.expectedClass, classifiedErr.Class)
			assert.Contains(t, classifiedErr.Message, databasePath)
			assert.Contains(t, classifiedErr.Message, testCase.messagePart)
		})
	}

	t.Run("passes for a database whose path has spaces quotes and shell characters", func(t *testing.T) {
		t.Parallel()
		fileName := `'data' $HOME; #?%.db`
		if runtime.GOOS == "windows" {
			fileName = strings.ReplaceAll(fileName, "?", "&")
		}
		databasePath := createDatabaseAt(t, filepath.Join(t.TempDir(), "my app", fileName), "WAL")

		err := serve(
			t,
			readerprotocol.Request{Operation: readerprotocol.OperationCheck, Path: databasePath},
			io.Discard,
		)

		require.NoError(t, err)
	})
}

func TestServeInput(t *testing.T) {
	t.Parallel()

	t.Run("ends the read transaction when the input closes in the middle of a copy", func(t *testing.T) {
		t.Parallel()
		databasePath := createDatabase(t, "DELETE")
		application := openApplication(t, databasePath)
		application.insertNumberedRows(t, 20000)

		requestLine, err := readerprotocol.EncodeRequestLine(
			readerprotocol.Request{Operation: readerprotocol.OperationCopy, Path: databasePath},
		)
		require.NoError(t, err)

		inputReader, inputWriter := io.Pipe()
		output := newStallingWriter()
		serveResult := make(chan error, 1)
		inputClosed := make(chan struct{})
		goroutines := background.New(background.Deps{Logger: slog.New(slog.DiscardHandler)})
		goroutines.Go(t.Context(), "serve", func(ctx context.Context) error {
			serveResult <- Serve(ctx, ServeSpec{
				Input:         inputReader,
				Output:        output,
				Goroutines:    goroutines,
				OnInputClosed: func() { close(inputClosed) },
			})

			return nil
		})

		_, err = inputWriter.Write(requestLine)
		require.NoError(t, err)
		output.waitUntilStalled()

		require.NoError(t, inputWriter.Close())
		<-inputClosed
		output.release()

		require.ErrorIs(t, <-serveResult, ErrInputClosed)
		application.insertNumberedRows(t, 1)
	})

	t.Run("refuses an input that ends before the request", func(t *testing.T) {
		t.Parallel()

		err := Serve(t.Context(), ServeSpec{
			Input:         strings.NewReader(""),
			Output:        io.Discard,
			Goroutines:    background.New(background.Deps{Logger: slog.New(slog.DiscardHandler)}),
			OnInputClosed: func() {},
		})

		require.ErrorIs(t, err, ErrRequestMissing)
	})
}

func TestCopyFrame(t *testing.T) {
	t.Parallel()

	t.Run("fails to decode when the frame is cut short", func(t *testing.T) {
		t.Parallel()
		frame := copyFrame(t, createPopulatedDatabase(t))

		_, err := decodeFrame(frame[:len(frame)/2])

		require.Error(t, err)
	})

	t.Run("fails to decode when a byte of the frame changed", func(t *testing.T) {
		t.Parallel()
		frame := copyFrame(t, createPopulatedDatabase(t))
		frame[len(frame)-2] ^= 0xff

		_, err := decodeFrame(frame)

		require.Error(t, err)
	})
}

func createPopulatedDatabase(t *testing.T) string {
	t.Helper()

	databasePath := createDatabase(t, "DELETE")
	openApplication(t, databasePath).insertNumberedRows(t, 300)

	return databasePath
}

func createDatabase(t *testing.T, journalMode string) string {
	t.Helper()

	return createDatabaseAt(t, filepath.Join(t.TempDir(), "app.db"), journalMode)
}

func createDatabaseAt(t *testing.T, databasePath, journalMode string) string {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(databasePath), 0o700))

	createdDatabase := openDatabase(t, databasePath)
	execStatements(t, createdDatabase,
		"PRAGMA journal_mode = "+journalMode,
		"CREATE TABLE numbers(value INTEGER PRIMARY KEY, padding BLOB NOT NULL)",
	)
	require.NoError(t, createdDatabase.Close())

	return databasePath
}

func openDatabase(t *testing.T, databasePath string) *sql.DB {
	t.Helper()

	openedDatabase, err := sql.Open("sqlite", "file:"+encodeURIPath(databasePath))
	require.NoError(t, err)

	openedDatabase.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = openedDatabase.Close() })

	return openedDatabase
}

func execStatements(t *testing.T, database *sql.DB, statements ...string) {
	t.Helper()

	for _, statement := range statements {
		_, err := database.ExecContext(t.Context(), statement)
		require.NoError(t, err, statement)
	}
}

func queryStrings(t *testing.T, database *sql.DB, query string) []string {
	t.Helper()

	rows, err := database.QueryContext(t.Context(), query)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	var values []string

	for rows.Next() {
		var value string
		require.NoError(t, rows.Scan(&value))
		values = append(values, value)
	}

	require.NoError(t, rows.Err())

	return values
}

// application writes to the database the way the user's application does, through its own
// connection.
type application struct {
	db *sql.DB
}

func openApplication(t *testing.T, databasePath string) *application {
	t.Helper()

	return &application{db: openDatabase(t, databasePath)}
}

func (a *application) insertNumberedRows(t *testing.T, count int) {
	t.Helper()

	transaction, err := a.db.BeginTx(t.Context(), nil)
	require.NoError(t, err)

	for range count {
		_, err := transaction.ExecContext(t.Context(),
			"INSERT INTO numbers(padding) VALUES (randomblob(200))")
		require.NoError(t, err)
	}

	require.NoError(t, transaction.Commit())
}

func (a *application) countRows(t *testing.T) int64 {
	t.Helper()

	var rowCount int64
	require.NoError(t, a.db.QueryRowContext(t.Context(), "SELECT count(*) FROM numbers").Scan(&rowCount))

	return rowCount
}

type rowInserter struct {
	cancel context.CancelFunc
	result chan error
}

// startInsertingRows commits one row per transaction until stopped, so every moment of the copy
// has a different set of committed rows.
func (a *application) startInsertingRows(t *testing.T) *rowInserter {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	inserter := &rowInserter{cancel: cancel, result: make(chan error, 1)}
	goroutines := background.New(background.Deps{Logger: slog.New(slog.DiscardHandler)})

	goroutines.Go(ctx, "row inserter", func(ctx context.Context) error {
		for ctx.Err() == nil {
			_, err := a.db.ExecContext(ctx, "INSERT INTO numbers(padding) VALUES (randomblob(200))")
			if err != nil && ctx.Err() == nil {
				inserter.result <- err

				return nil
			}
		}

		inserter.result <- nil

		return nil
	})

	return inserter
}

func (i *rowInserter) stop(t *testing.T) {
	t.Helper()

	i.cancel()
	require.NoError(t, <-i.result)
}

// requireIntactNumberedRows checks that the copy holds a gap-free prefix of the numbers an
// application committed one at a time, and returns how many it holds.
func requireIntactNumberedRows(t *testing.T, copiedDatabasePath string) int64 {
	t.Helper()

	copiedDatabase := openDatabase(t, copiedDatabasePath)
	requireIntegrity(t, copiedDatabase)

	var (
		rowCount    int64
		largestRow  sql.NullInt64
		smallestRow sql.NullInt64
	)

	require.NoError(t, copiedDatabase.QueryRowContext(t.Context(),
		"SELECT count(*), min(value), max(value) FROM numbers").Scan(&rowCount, &smallestRow, &largestRow))

	if rowCount > 0 {
		assert.Equal(t, int64(1), smallestRow.Int64)
		assert.Equal(t, rowCount, largestRow.Int64)
	}

	return rowCount
}

func requireIntegrity(t *testing.T, database *sql.DB) {
	t.Helper()

	assert.Equal(t, []string{"ok"}, queryStrings(t, database, "PRAGMA integrity_check"))
}

func copyDatabaseThroughReader(t *testing.T, databasePath string) string {
	t.Helper()

	copiedBytes, err := decodeFrame(copyFrame(t, databasePath))
	require.NoError(t, err)

	copiedDatabasePath := filepath.Join(t.TempDir(), "copy.db")
	require.NoError(t, os.WriteFile(copiedDatabasePath, copiedBytes, 0o600))

	return copiedDatabasePath
}

func copyFrame(t *testing.T, databasePath string) []byte {
	t.Helper()

	var output bytes.Buffer

	err := serve(t, readerprotocol.Request{Operation: readerprotocol.OperationCopy, Path: databasePath}, &output)
	require.NoError(t, err)

	readyLine, frame, isSeparated := bytes.Cut(output.Bytes(), []byte("\n"))
	require.True(t, isSeparated)
	require.Equal(t, readerprotocol.ReadyLine, string(readyLine))

	return frame
}

func decodeFrame(frame []byte) ([]byte, error) {
	decoder, err := zstd.NewReader(bytes.NewReader(frame))
	if err != nil {
		return nil, fmt.Errorf("create the zstd decoder: %w", err)
	}
	defer decoder.Close()

	return io.ReadAll(decoder)
}

// serve answers one request with an input that stays open until the answer is complete, the way
// Databasus keeps stdin open.
func serve(t *testing.T, request readerprotocol.Request, output io.Writer) error {
	t.Helper()

	requestLine, err := readerprotocol.EncodeRequestLine(request)
	require.NoError(t, err)

	inputReader, inputWriter := io.Pipe()
	t.Cleanup(func() { _ = inputWriter.Close() })

	return Serve(t.Context(), ServeSpec{
		Input:         io.MultiReader(bytes.NewReader(requestLine), inputReader),
		Output:        output,
		Goroutines:    background.New(background.Deps{Logger: slog.New(slog.DiscardHandler)}),
		OnInputClosed: func() {},
	})
}

// stallingWriter blocks the first write the way a slow storage blocks the copy through
// backpressure, and fails every write once released.
type stallingWriter struct {
	stalled  chan struct{}
	released chan struct{}
	once     sync.Once
}

func newStallingWriter() *stallingWriter {
	return &stallingWriter{stalled: make(chan struct{}), released: make(chan struct{}), once: sync.Once{}}
}

func (w *stallingWriter) Write(p []byte) (int, error) {
	if bytes.HasPrefix(p, []byte(readerprotocol.ReadyLine)) {
		return len(p), nil
	}

	w.once.Do(func() { close(w.stalled) })
	<-w.released

	return 0, io.ErrClosedPipe
}

func (w *stallingWriter) waitUntilStalled() {
	<-w.stalled
}

func (w *stallingWriter) release() {
	close(w.released)
}
