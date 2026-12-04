package recoveryscript_test

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	tcexec "github.com/testcontainers/testcontainers-go/exec"

	"databasus-backend/internal/engines/postgresql/physical/recoveryscript"
	containers "databasus-backend/internal/lib/testcontainers"
)

const (
	stagedScript = "/tmp/databasus-recovery.sh"
	stagedBundle = "/tmp/restore.tar"
)

func TestRecoveryScriptVerifiesBackups(t *testing.T) {
	t.Parallel()

	t.Run("an intact chain passes the manifest check and is reconstructed", func(t *testing.T) {
		t.Parallel()

		source := startChainSource(t)

		output, exitCode := runScript(t, source, "--verify-backups", stagedBundle, "/tmp/restore")

		require.Equal(t, 0, exitCode, "%s", output)
		assert.Contains(t, output, "Verifying backups against their manifests")
		runAsPostgres(t, source, "test", "-f", "/tmp/restore/data/PG_VERSION")
	})

	t.Run("a damaged incremental file fails with the backup's name", func(t *testing.T) {
		t.Parallel()

		source := startChainSource(t)
		damageIncrementalAndRepack(t, source)

		output, exitCode := runScript(t, source, "--verify-backups", stagedBundle, "/tmp/restore")

		require.NotEqual(t, 0, exitCode, "%s", output)
		assert.Contains(t, output, "backup 'incr-1' does not match its manifest")
		assert.Contains(t, output, "PG_VERSION")
	})
}

// startChainSource boots a PostgreSQL 17 source with WAL summaries, takes a FULL and an
// INCREMENTAL on top of it with pg_basebackup and packs them into a bundle laid out like the
// restore stream: full/ and incr-1/, each with base.tar and backup_manifest.
func startChainSource(t *testing.T) containers.ContainerHandle {
	t.Helper()

	source := containers.StartPhysicalPostgresContainer(t, "postgres:17")

	runPsql(t, source, "CREATE TABLE marker (id int); INSERT INTO marker VALUES (1);")
	runAsPostgres(t, source, "pg_basebackup", "-h", "/var/run/postgresql", "-U", containers.PostgresUsername,
		"-D", "/tmp/full", "-c", "fast")
	runPsql(t, source, "INSERT INTO marker VALUES (2); SELECT pg_switch_wal();")
	runAsPostgres(t, source, "pg_basebackup", "-h", "/var/run/postgresql", "-U", containers.PostgresUsername,
		"-D", "/tmp/incr", "-c", "fast", "--incremental=/tmp/full/backup_manifest")
	packBundle(t, source)

	scriptPath := filepath.Join(t.TempDir(), "databasus-recovery.sh")
	require.NoError(t, os.WriteFile(scriptPath, []byte(recoveryscript.GetRecoveryScript()), 0o600))
	require.NoError(t, source.Container.CopyFileToContainer(t.Context(), scriptPath, stagedScript, 0o755))

	return source
}

func damageIncrementalAndRepack(t *testing.T, source containers.ContainerHandle) {
	t.Helper()

	runAsPostgres(t, source, "sh", "-c", "printf '99\\n' > /tmp/incr/PG_VERSION")
	runAsPostgres(t, source, "rm", "-rf", "/tmp/bundle", stagedBundle)
	packBundle(t, source)
}

func packBundle(t *testing.T, source containers.ContainerHandle) {
	t.Helper()

	runAsPostgres(t, source, "sh", "-c", `set -e
mkdir -p /tmp/bundle/full /tmp/bundle/incr-1
tar -cf /tmp/bundle/full/base.tar -C /tmp/full .
cp /tmp/full/backup_manifest /tmp/bundle/full/backup_manifest
tar -cf /tmp/bundle/incr-1/base.tar -C /tmp/incr .
cp /tmp/incr/backup_manifest /tmp/bundle/incr-1/backup_manifest
tar -cf `+stagedBundle+` -C /tmp/bundle .`)
}

func runPsql(t *testing.T, source containers.ContainerHandle, sql string) {
	t.Helper()

	runAsPostgres(t, source, "psql", "-h", "/var/run/postgresql", "-U", containers.PostgresUsername,
		"-d", containers.PostgresDatabase, "-v", "ON_ERROR_STOP=1", "-c", sql)
}

func runAsPostgres(t *testing.T, source containers.ContainerHandle, args ...string) {
	t.Helper()

	output, exitCode := execAsPostgres(t, source, args)
	require.Equal(t, 0, exitCode, "%v: %s", args, output)
}

func runScript(t *testing.T, source containers.ContainerHandle, args ...string) (string, int) {
	t.Helper()

	return execAsPostgres(t, source, append([]string{"sh", stagedScript}, args...))
}

func execAsPostgres(t *testing.T, source containers.ContainerHandle, args []string) (string, int) {
	t.Helper()

	exitCode, reader, err := source.Container.Exec(t.Context(), args, tcexec.Multiplexed(), tcexec.WithUser("postgres"))
	require.NoError(t, err)

	output, err := io.ReadAll(reader)
	require.NoError(t, err)

	return string(output), exitCode
}
