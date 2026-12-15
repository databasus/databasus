package logical

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/iox"
	"databasus-backend/internal/lib/toolstub"
)

const publicSchemaClashStderr = `pg_restore: error: could not execute query: ERROR:  schema "public" already exists
Command was: CREATE SCHEMA public;


pg_restore: warning: errors ignored on restore: 1
`

const pgRestoreStubError = `pg_restore: error: could not execute query: ERROR:  relation "orders" already exists`

type failedFinalRead struct{ *bytes.Buffer }

func (r failedFinalRead) Read(p []byte) (int, error) {
	n, err := r.Buffer.Read(p)
	if r.Len() == 0 {
		return n, errors.New("transfer reset")
	}
	return n, err
}

type abortedTransfer struct{ io.Reader }

func (abortedTransfer) Close() error { return errors.New("426 transfer aborted") }

func TestRestore(t *testing.T) {
	t.Parallel()
	for _, short := range []bool{false, true} {
		name := "rejects a failed FTP closing reply after a complete encrypted chunk"
		if short {
			name = "rejects an encrypted chunk exceeding the declared size"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tools := pgshared.ClientTools{Root: t.TempDir()}
			spec := newStubRestoreSpec(t, tools)
			spec.ParallelJobs = 2
			restore := writeStubTool(t, tools, spec.Version, pgshared.ExecutablePgRestore, toolstub.Spec{})
			key, err := crypto.OpenOrCreateMasterKey(filepath.Join(t.TempDir(), "master.key"))
			require.NoError(t, err)
			id := uuid.New()
			var archive bytes.Buffer
			writer, header, err := crypto.NewEncryptingWriter(&archive, key, id)
			require.NoError(t, err)
			_, err = writer.Write([]byte("PGDMP-encrypted"))
			require.NoError(t, err)
			require.NoError(t, writer.Close())
			size := int64(archive.Len())
			if short {
				size--
			}
			source := iox.NewResumingReader(iox.ResumingReaderSpec{
				StreamCtx: t.Context(), TotalBytes: size,
				OpenAtOffset: func(context.Context, int64) (io.ReadCloser, error) {
					return abortedTransfer{&archive}, nil
				},
			})
			plaintext, err := crypto.NewDecryptingReader(source, key, id, header)
			require.NoError(t, err)
			err = newStubSource("orders_restored").Restore(t.Context(), spec, plaintext)
			if short {
				require.ErrorIs(t, err, iox.ErrRangeNotHonoured)
			} else {
				require.ErrorContains(t, err, "426 transfer aborted")
			}
			require.Empty(t, restore.GetInvocations(t))
			require.Empty(t, readDirNames(t, spec.TempDir))
		})
	}
	const payload = "PGDMP-partial"
	for name, size := range map[string]int64{"unknown size": iox.UnknownTotalBytes, "known size": int64(len(payload)), "final read failure": int64(len(payload))} {
		t.Run("rejects a failed FTP closing reply before starting pg_restore with "+name, func(t *testing.T) {
			t.Parallel()
			tools := pgshared.ClientTools{Root: t.TempDir()}
			spec := newStubRestoreSpec(t, tools)
			spec.ParallelJobs = 2
			restore := writeStubTool(t, tools, spec.Version, pgshared.ExecutablePgRestore, toolstub.Spec{})
			source := iox.NewResumingReader(
				iox.ResumingReaderSpec{
					StreamCtx:  t.Context(),
					TotalBytes: size,
					OpenAtOffset: func(context.Context, int64) (io.ReadCloser, error) {
						body := bytes.NewBufferString(payload)
						if name == "final read failure" {
							return abortedTransfer{failedFinalRead{body}}, nil
						}
						return abortedTransfer{body}, nil
					},
				},
			)
			err := newStubSource("orders_restored").Restore(t.Context(), spec, source)
			if name == "final read failure" {
				require.ErrorContains(t, err, "transfer reset")
			} else {
				require.ErrorContains(t, err, "426 transfer aborted")
			}
			require.Empty(t, restore.GetInvocations(t))
			require.Empty(t, readDirNames(t, spec.TempDir))
		})
	}

	for _, version := range []pgshared.Version{pgshared.Version12, pgshared.Version13, pgshared.Version14} {
		t.Run("uses the input supported by target pg_restore "+string(version), func(t *testing.T) {
			t.Parallel()
			clientTools := pgshared.ClientTools{Root: t.TempDir()}
			spec := newStubRestoreSpec(t, clientTools)
			spec.Version = version
			spec.TempDir = filepath.Join(t.TempDir(), "profile \u6f22")
			require.NoError(t, os.Mkdir(spec.TempDir, 0o700))
			needsFile := runtime.GOOS == "windows" && version != pgshared.Version14
			stub := toolstub.Spec{IsReadingStdin: !needsFile}
			if needsFile {
				stub.ArchiveCopy = filepath.Join(t.TempDir(), "received")
			}
			restore := writeStubTool(t, clientTools, version, pgshared.ExecutablePgRestore, stub)
			archive := []byte("PGDMP\r\n\x1a\x00")
			require.NoError(t, newStubSource("orders_restored").Restore(t.Context(), spec, bytes.NewReader(archive)))
			require.Len(t, restore.GetInvocations(t), 1)
			if needsFile {
				args := restore.GetLastArgs(t)
				require.NotContains(t, args[len(args)-1], "\u6f22")
				data, err := os.ReadFile(stub.ArchiveCopy)
				require.NoError(t, err)
				require.Equal(t, archive, data)
				require.Empty(t, readDirNames(t, spec.TempDir))
			} else {
				require.Equal(t, archive, restore.GetStdin(t))
			}
		})
	}
	t.Run("streams the archive into pg_restore with a single job", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		pgRestore := writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: true,
		})
		spec := newStubRestoreSpec(t, clientTools)

		err := newStubSource("orders_restored").Restore(t.Context(), spec, bytes.NewReader([]byte("PGDMP-archive")))

		require.NoError(t, err)
		assert.Equal(t, "PGDMP-archive", string(pgRestore.GetStdin(t)))
		assert.Equal(t, []string{
			"-Fc", "--no-password",
			"-h", "db.example.com", "-p", "5432", "-U", "backup_user",
			"-d", "orders_restored",
			"--verbose",
			"--clean", "--if-exists",
			"--no-owner", "--no-acl",
		}, pgRestore.GetLastArgs(t))
	})

	t.Run("restores from a file with parallel jobs capped at 8 and removes the file", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		restoredArchivePath := filepath.Join(t.TempDir(), "restored-archive")
		pgRestore := writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: false,
			ArchiveCopy:    restoredArchivePath,
		})
		spec := newStubRestoreSpec(t, clientTools)
		spec.ParallelJobs = 16
		spec.IsRestoreOwnership = true
		spec.IsRestorePrivileges = true

		err := newStubSource("orders_restored").Restore(t.Context(), spec, bytes.NewReader([]byte("PGDMP-archive")))

		require.NoError(t, err)
		restoredArchive, err := os.ReadFile(restoredArchivePath)
		require.NoError(t, err)
		assert.Equal(t, "PGDMP-archive", string(restoredArchive))
		restoreArgs := pgRestore.GetLastArgs(t)
		assert.Equal(t, []string{
			"-Fc", "-j", "8", "--no-password",
			"-h", "db.example.com", "-p", "5432", "-U", "backup_user",
			"-d", "orders_restored",
			"--verbose",
			"--clean", "--if-exists",
		}, restoreArgs[:len(restoreArgs)-1])
		assert.Empty(t, readDirNames(t, spec.TempDir))
	})

	t.Run("restores a filtered table of contents when user mappings are skipped", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		restoredTocPath := filepath.Join(t.TempDir(), "restored-toc")
		pgRestore := writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: false,
			ContentsCopy:   restoredTocPath,
			Contents:       "3420; 0 0 EXTENSION - uuid-ossp\n18239; 0 0 USER MAPPING - platform SERVER oracle_tb_server\n215; 1259 16390 TABLE public orders\n",
		})
		spec := newStubRestoreSpec(t, clientTools)
		spec.IsSkipUserMappings = true

		err := newStubSource("orders_restored").Restore(t.Context(), spec, bytes.NewReader([]byte("PGDMP-archive")))

		require.NoError(t, err)
		invocations := pgRestore.GetInvocations(t)
		require.Len(t, invocations, 2)
		assert.Equal(t, "-l", invocations[0][0])
		assert.Contains(t, invocations[1], "-L")
		restoredToc, err := os.ReadFile(restoredTocPath)
		require.NoError(t, err)
		assert.Equal(t,
			"3420; 0 0 EXTENSION - uuid-ossp\n215; 1259 16390 TABLE public orders",
			string(restoredToc),
		)
	})

	t.Run("succeeds when the only error is the existing public schema", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: true,
			Diagnostic:     publicSchemaClashStderr, ExitCode: 1,
		})

		err := newStubSource("orders_restored").Restore(
			t.Context(), newStubRestoreSpec(t, clientTools), bytes.NewReader([]byte("PGDMP")),
		)

		require.NoError(t, err)
	})

	t.Run("fails when the target cannot create an extension", func(t *testing.T) {
		t.Parallel()
		// Verification may lack source extensions, but a real restore must not lose their data.
		stderr := `pg_restore: error: could not execute query: ERROR: extension "postgis" is not available
Command was: CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA public;
pg_restore: error: could not execute query: ERROR: extension "postgis" does not exist
Command was: COMMENT ON EXTENSION postgis IS NULL;
pg_restore: warning: errors ignored on restore: 2
`
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: true,
			Diagnostic:     stderr, ExitCode: 1,
		})

		err := newStubSource("orders_restored").Restore(
			t.Context(), newStubRestoreSpec(t, clientTools), bytes.NewReader([]byte("PGDMP")),
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), `extension "postgis" is not available`)
	})

	t.Run("reports the pg_restore error written after pg_restore exited", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: true,
			Diagnostic:     pgRestoreStubError, ExitCode: 1, IsDelayed: true,
		})

		err := newStubSource("orders_restored").Restore(
			t.Context(), newStubRestoreSpec(t, clientTools), bytes.NewReader([]byte("PGDMP")),
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), `relation "orders" already exists`)
	})

	t.Run("reports the pg_restore error when pg_restore exits before reading the archive", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: false,
			Diagnostic:     pgRestoreStubError, ExitCode: 1,
		})
		largerThanPipeBuffer := bytes.Repeat([]byte("PGDMP"), 4*1024*1024)

		err := newStubSource("orders_restored").Restore(
			t.Context(), newStubRestoreSpec(t, clientTools), bytes.NewReader(largerThanPipeBuffer),
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), `relation "orders" already exists`)
	})

	t.Run("names both databases when the target database does not exist", func(t *testing.T) {
		t.Parallel()
		clientTools := pgshared.ClientTools{Root: t.TempDir()}
		writeStubTool(t, clientTools, pgshared.Version16, pgshared.ExecutablePgRestore, toolstub.Spec{
			IsReadingStdin: true,
			Diagnostic:     "FATAL:  database \"orders_restored\" does not exist", ExitCode: 1,
		})
		spec := newStubRestoreSpec(t, clientTools)
		spec.SourceDatabaseName = "orders"

		err := newStubSource("orders_restored").Restore(t.Context(), spec, bytes.NewReader([]byte("PGDMP")))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "Target database does not exist (backup db orders, not found orders_restored)")
	})

	t.Run("refuses a target without a database name", func(t *testing.T) {
		t.Parallel()

		err := newStubSource("").Restore(
			t.Context(),
			newStubRestoreSpec(t, pgshared.ClientTools{Root: t.TempDir()}),
			bytes.NewReader([]byte("PGDMP")),
		)

		require.ErrorIs(t, err, ErrRestoreDatabaseNameRequired)
	})
}

func newStubRestoreSpec(t *testing.T, clientTools pgshared.ClientTools) RestoreSpec {
	t.Helper()

	return RestoreSpec{
		NewCleanupContext:   nil,
		ClientTools:         clientTools,
		Version:             pgshared.Version16,
		SourceDatabaseName:  "",
		ParallelJobs:        1,
		IsTimescaleDB:       false,
		IsRestoreOwnership:  false,
		IsRestorePrivileges: false,
		IsExcludeExtensions: false,
		IsSkipUserMappings:  false,
		TempDir:             t.TempDir(),
		Logger:              slog.New(slog.DiscardHandler),
	}
}

func readDirNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}
