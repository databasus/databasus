package clienttools_test

import (
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/engines/mysqlfamily"
	pglogical "databasus-backend/internal/engines/postgresql/logical"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

func installNativeClient(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	command := exec.CommandContext(t.Context(), "go", "build", "-o", path, "./testdata/client_windows.go")
	output, err := command.CombinedOutput()
	require.NoError(t, err, "%s", output)
}

func TestNativeClient(t *testing.T) {
	t.Parallel()
	t.Run("checks the packaged executable with a Unicode directory", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "工具 test")
		path := filepath.Join(dir, "pg_restore.exe")
		require.Equal(t, path, clienttools.GetExecutablePath(dir, "pg_restore.exe"))
		bundle := clienttools.Bundle{
			BinDir:           dir,
			RequiredCommands: []string{"pg_restore"},
			ReleaseLine:      "17",
			ParseVersion: func(version string) (string, error) {
				return strings.TrimSpace(strings.TrimPrefix(version, "pg_restore (PostgreSQL) ")), nil
			},
		}
		check := func() error { return clienttools.NewChecker([]clienttools.Bundle{bundle}).GetHealthError(t.Context()) }
		require.NoError(t, os.MkdirAll(dir, 0o700))
		require.ErrorContains(t, check(), "pg_restore (")
		require.NoError(t, os.Mkdir(path, 0o700))
		require.ErrorContains(t, check(), "pg_restore (")
		require.NoError(t, os.Remove(path))
		require.NoError(t, os.WriteFile(path, []byte("invalid"), 0o700))
		require.ErrorContains(t, check(), "pg_restore (")
		require.NoError(t, os.Remove(path))
		installNativeClient(t, path)
		bundle.ReleaseLine = "16"
		require.ErrorContains(t, check(), "pg_restore (")
		bundle.ReleaseLine = "17"
		require.NoError(t, check())
	})
	for _, command := range []string{"mysql", "mariadb"} {
		t.Run("protects the defaults file with "+command, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			profile := filepath.Join(root, "profile")
			require.NoError(t, os.Mkdir(profile, 0o700))
			path := clienttools.GetExecutablePath(root, command)
			installNativeClient(t, path)
			err := mysqlfamily.Restore(
				t.Context(),
				mysqlfamily.RestoreRun{
					Product:        command,
					ClientToolPath: path,
					Connection: mysqlfamily.ClientConnection{
						PrivateTempDir: profile,
						Username:       "user",
						Password:       "pass",
					},
					Logger: slog.New(slog.DiscardHandler),
				},
				strings.NewReader("input"),
			)
			require.ErrorContains(t, err, "native restore sentinel")
			require.FileExists(t, path+".input")
			entries, err := os.ReadDir(profile)
			require.NoError(t, err)
			require.Empty(t, entries)
		})
	}
}

func TestNativeRestore(t *testing.T) {
	t.Parallel()
	t.Run("preserves stdin and the logical command name with pg_restore.exe", func(t *testing.T) {
		t.Parallel()
		tools := pgshared.ClientTools{Root: filepath.Join(t.TempDir(), "工具 test")}
		path := tools.GetExecutable(pgshared.Version17, pgshared.ExecutablePgRestore)
		require.Equal(t, "pg_restore.exe", filepath.Base(path))
		installNativeClient(t, path)
		profile := filepath.Join(tools.Root, "profile")
		require.NoError(t, os.Mkdir(profile, 0o700))
		source := pglogical.NewSource(
			pglogical.Settings{
				Database:       "restore",
				Host:           "localhost",
				Port:           5432,
				Username:       "user",
				Password:       "pass",
				PrivateTempDir: profile,
			},
		)
		err := source.Restore(
			t.Context(),
			pglogical.RestoreSpec{
				ClientTools:  tools,
				Version:      pgshared.Version17,
				ParallelJobs: 1,
				Logger:       slog.New(slog.DiscardHandler),
			},
			strings.NewReader("archive"),
		)
		require.ErrorContains(t, err, "native restore sentinel")
		require.ErrorContains(t, err, "pg_restore failed")
		content, err := os.ReadFile(path + ".input")
		require.NoError(t, err)
		require.Equal(t, "archive", string(content))
		entries, err := os.ReadDir(profile)
		require.NoError(t, err)
		require.Empty(t, entries)
	})
}

func TestClientDirectory(t *testing.T) {
	t.Parallel()
	t.Run("exposes a Unicode path only for the lifetime of the client", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "工具 test")
		require.NoError(t, os.Mkdir(dir, 0o700))
		file := filepath.Join(dir, "client.cnf")
		require.NoError(t, os.WriteFile(file, []byte("port=34567"), 0o600))
		alias, closeDir, err := clienttools.OpenClientDirectory(dir)
		require.NoError(t, err)
		clientFile := filepath.Join(alias, filepath.Base(file))
		content, readErr := os.ReadFile(clientFile)
		require.NoError(t, closeDir())
		require.NoError(t, readErr)
		require.NotContains(t, alias, "工具")
		require.Equal(t, []byte("port=34567"), content)
		require.NoFileExists(t, clientFile)
		require.FileExists(t, file)
	})
}
