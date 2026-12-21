package recoveryscript_test

import (
	"io"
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

		source := startFullSource(t)

		output, exitCode := restoreManualChain(t, source, false)

		require.Equal(t, 0, exitCode, "%s", output)
		assert.Contains(t, output, "Verifying backups against their manifests")

		runBundleScript(t, source, `
test -f /tmp/restore/data/PG_VERSION
sha256sum -c /tmp/original
`)
	})

	t.Run("releases verified inputs before the next stage needs space", func(t *testing.T) {
		t.Parallel()

		source := startFullSource(t)
		addIncremental(t, source, false)

		runBundleScript(t, source, `
gzip full/base.tar
mkdir wal
echo history >wal/00000002.history
sha256sum */* >MANIFEST.sha256

tar cf - * | extract

cat >/tmp/check-inputs <<'EOF'
#!/bin/sh
set -eu
tool=${0##*/}
for arg do
    case "$tool:$arg" in
        "tar:$bundle/incr-1/base.tar")
            test ! -e "$bundle/full/base.tar.gz"
            echo unpack >>/tmp/checkpoints
            ;;
        "pg_combinebackup:$bundle/recon/incr-1")
            test ! -e "$bundle/incr-1/base.tar"
            echo assemble >>/tmp/checkpoints
            ;;
        "cp:$bundle/wal/00000002.history")
            test ! -e "$bundle/recon"
            echo wal >>/tmp/checkpoints
            ;;
    esac
done

if [ "$tool" = pg_combinebackup ]; then exec /usr/lib/postgresql/17/bin/pg_combinebackup "$@"; fi
exec "/usr/bin/$tool" "$@"
EOF
chmod +x /tmp/check-inputs
for tool in tar pg_combinebackup cp; do ln -s check-inputs "/tmp/$tool"; done

PATH=/tmp:$PATH sh "$script" --agent-restore

test "$(cat /tmp/checkpoints)" = "$(printf 'unpack\nassemble\nwal')"
test ! -e /var/lib/postgresql/databasus-download
test -f /var/lib/postgresql/databasus-restore/data/databasus_wal_restore/00000002.history
`)
	})

	t.Run("promotes the verified full without copying it and recovers the same rows", func(t *testing.T) {
		t.Parallel()

		source := startFullSource(t)

		runBundleScript(t, source, `
mkdir /tmp/later
cp "$PGDATA"/pg_wal/0* /tmp/later/

cat >/tmp/pg_combinebackup <<'EOF'
#!/bin/sh
stat -c %i "$bundle/recon/full" >/tmp/inode
exec /usr/lib/postgresql/17/bin/pg_combinebackup "$@"
EOF
chmod +x /tmp/pg_combinebackup

for rows in 1 2; do
    if [ "$rows" = 2 ]; then mv /tmp/later wal; fi
    sha256sum */* >MANIFEST.sha256
    tar cf /tmp/restore.tar */* MANIFEST.sha256

    sh "$script" --verify-backups /tmp/restore.tar "/tmp/manual$rows"
    extract </tmp/restore.tar
    PATH=/tmp:$PATH sh "$script" --agent-restore

    test "$(cat /tmp/inode)" = "$(stat -c %i /var/lib/postgresql/databasus-restore/data)"

    for dir in "/tmp/manual$rows/data" /var/lib/postgresql/databasus-restore/data; do
        pg_ctl -D "$dir" -l /tmp/start.log -o "-p 5500" -w start
        psql -p 5500 -U `+containers.PostgresUsername+` -d `+containers.PostgresDatabase+` -Atc 'select count(*), pg_last_wal_replay_lsn() from marker' >"$dir/outcome"
        grep "^$rows|" "$dir/outcome"
        pg_ctl -D "$dir" -w stop
    done

    cmp "/tmp/manual$rows/data/outcome" /var/lib/postgresql/databasus-restore/data/outcome

    rm -rf /var/lib/postgresql/databasus-restore
done
`)
	})

	t.Run("a damaged incremental file fails with the backup's name", func(t *testing.T) {
		t.Parallel()

		source := startFullSource(t)

		output, exitCode := restoreManualChain(t, source, true)

		require.NotEqual(t, 0, exitCode, "%s", output)
		assert.Contains(t, output, "backup 'incr-1' does not match its manifest")
		assert.Contains(t, output, "PG_VERSION")
	})

	t.Run("rejects links and traversal without writing outside staging", func(t *testing.T) {
		t.Parallel()

		runTransferCase(t, `
ln -s /tmp outside
echo safe >/tmp/sentinel
echo altered >sentinel

if tar cf - --transform=s,^sentinel$,outside/sentinel, outside sentinel MANIFEST.sha256 | extract; then exit 1; fi

test "$(cat /tmp/sentinel)" = safe

if tar cf - --transform=s,full,../escape, full MANIFEST.sha256 | extract; then exit 1; fi

test ! -e /var/lib/postgresql/databasus-download/escape
`)
	})

	t.Run("rejects extraction when the checksum list is missing or the TAR is incomplete", func(t *testing.T) {
		t.Parallel()

		runTransferCase(t, `
if tar cf - full | extract; then exit 1; fi

if tar cf - MANIFEST.sha256 full | head -c 8192 | extract; then exit 1; fi

for bytes in 512 1024; do
    if tar -b1 -cf - full MANIFEST.sha256 | head -c "-$bytes" | extract; then exit 1; fi
done
`)
	})

	t.Run("reports local errors when transfer checksums cannot be generated or compared", func(t *testing.T) {
		t.Parallel()

		runTransferCase(t, `
tar cf - full MANIFEST.sha256 | extract
chmod 000 "$bundle/full/backup_manifest"

expect_restore_exit 75

chmod 600 "$bundle/full/backup_manifest"
rm "$bundle/MANIFEST.sha256"

expect_restore_exit 75
`)
	})

	t.Run("rejects omitted or damaged files before unpacking", func(t *testing.T) {
		t.Parallel()

		runTransferCase(t, `
mkdir wal
echo history >wal/00000002.history

for failure in omitted damaged; do
    if [ "$failure" = damaged ]; then
        sha256sum wal/* >>MANIFEST.sha256
        echo damage >>full/base.tar
    fi

    tar cf - full wal MANIFEST.sha256 | extract

    expect_restore_exit 1

    grep 'checksum verification failed' /tmp/output
    test ! -e "$bundle/recon"
done
`)
	})

	t.Run("rejects truncated gzip before copying the manifest", func(t *testing.T) {
		t.Parallel()

		runTransferCase(t, `
gzip full/base.tar
truncate -s -6 full/base.tar.gz
sha256sum full/* >MANIFEST.sha256
tar cf - full MANIFEST.sha256 | extract

sh "$script" --agent-restore >/tmp/output 2>&1 && exit 1
code=$?

test "$code" != 75
grep 'gzip:' /tmp/output
test ! -e "$bundle/recon/full/backup_manifest"
`)
	})

	t.Run("reports a backup failure when the required manifest is absent", func(t *testing.T) {
		t.Parallel()

		runTransferCase(t, `
rm full/backup_manifest
sha256sum full/* >MANIFEST.sha256
tar cf - full MANIFEST.sha256 | extract

expect_restore_exit 1
`)
	})

	t.Run("reports a local error when a verified archive cannot be removed", func(t *testing.T) {
		t.Parallel()

		source := startFullSource(t)

		runBundleScript(t, source, `
sha256sum full/* >MANIFEST.sha256
tar cf - full MANIFEST.sha256 | extract
chmod 500 "$bundle/full"

expect_restore_exit 75

test -f "$bundle/full/base.tar"
test -f "$bundle/recon/full/backup_manifest"
`)
	})

	for _, file := range []string{"full/backup_manifest", "wal/00000002.history"} {
		t.Run("reports a local error when copying an unreadable "+file, func(t *testing.T) {
			t.Parallel()

			commands := `
mkdir wal
echo history >wal/00000002.history
sha256sum */* >MANIFEST.sha256
tar cf - * | extract

export blocked="$bundle/` + file + `"
cat >/tmp/cp <<'EOF'
#!/bin/sh
for arg do
    if [ "$arg" = "$blocked" ]; then chmod 000 "$arg"; fi
done
exec /usr/bin/cp "$@"
EOF
chmod +x /tmp/cp

PATH=/tmp:$PATH expect_restore_exit 75

test ! -r "$blocked"
`

			if file == "full/backup_manifest" {
				runTransferCase(t, commands)
			} else {
				runBundleScript(t, startFullSource(t), commands)
			}
		})
	}

	t.Run("rejects an invalid base before startup with either restore strategy", func(t *testing.T) {
		t.Parallel()

		source := startFullSource(t)
		addIncremental(t, source, false)

		for _, scenario := range []struct{ change, diagnostic string }{
			{`sed -i -E 's/("System-Identifier": *)[0-9]+/\11/' full/backup_manifest
sed -i '$d' full/backup_manifest
printf '"Manifest-Checksum": "%s"}\n' "$(sha256sum full/backup_manifest | cut -d' ' -f1)" >>full/backup_manifest`, "system identifier"},
			{"mv full old; mv incr-1 full", "incremental"},
		} {
			runBundleScript(t, source, scenario.change+`
sha256sum full/* >MANIFEST.sha256
tar cf /tmp/restore.tar full MANIFEST.sha256

extract </tmp/restore.tar`)

			for _, args := range [][]string{{"--verify-backups", stagedBundle, "/tmp/" + scenario.diagnostic}, {"--agent-restore"}} {
				output, code := runScript(t, source, args...)

				require.NotZero(t, code, output)
				assert.Contains(t, output, scenario.diagnostic)
			}
		}
	})
}

func startScriptContainer(t *testing.T) containers.ContainerHandle {
	t.Helper()

	source := containers.StartPhysicalPostgresContainer(t, "postgres:17")
	script := []byte(recoveryscript.GetRecoveryScript())
	require.NoError(t, source.Container.CopyToContainer(t.Context(), script, stagedScript, 0o755))

	return source
}

func runTransferCase(t *testing.T, commands string) {
	t.Helper()

	source := startScriptContainer(t)

	runBundleScript(t, source, `
mkdir full
dd if=/dev/zero of=/tmp/data bs=1024 count=12
tar cf full/base.tar -C /tmp data
echo sidecar >full/backup_manifest
sha256sum full/* >MANIFEST.sha256

`+commands)
}

func startFullSource(t *testing.T) containers.ContainerHandle {
	t.Helper()

	source := startScriptContainer(t)

	runAsPostgres(t, source, "sh", "-ec", `
export PGHOST=/var/run/postgresql PGUSER="$1" PGDATABASE="$2"
psql -v ON_ERROR_STOP=1 -c 'CREATE TABLE marker (id int); INSERT INTO marker VALUES (1);'

pg_basebackup -D /tmp/full -c fast

psql -v ON_ERROR_STOP=1 -c 'INSERT INTO marker VALUES (2)' -c 'SELECT pg_switch_wal()'

mkdir -p /tmp/bundle/full
tar -cf /tmp/bundle/full/base.tar -C /tmp/full .
cp /tmp/full/backup_manifest /tmp/bundle/full/backup_manifest`, "sh", containers.PostgresUsername, containers.PostgresDatabase)

	return source
}

func addIncremental(t *testing.T, source containers.ContainerHandle, shouldDamage bool) {
	t.Helper()

	runAsPostgres(t, source, "pg_basebackup", "-h", "/var/run/postgresql", "-U", containers.PostgresUsername,
		"-D", "/tmp/incr", "-c", "fast", "--incremental=/tmp/full/backup_manifest")

	if shouldDamage {
		runAsPostgres(t, source, "sh", "-c", "printf '99\n' > /tmp/incr/PG_VERSION")
	}

	runAsPostgres(t, source, "sh", "-ec", `
mkdir /tmp/bundle/incr-1
tar -cf /tmp/bundle/incr-1/base.tar -C /tmp/incr .
cp /tmp/incr/backup_manifest /tmp/bundle/incr-1/backup_manifest`)
}

func restoreManualChain(t *testing.T, source containers.ContainerHandle, shouldDamage bool) (string, int) {
	t.Helper()

	addIncremental(t, source, shouldDamage)

	runAsPostgres(t, source, "sh", "-ec", `
tar -cf `+stagedBundle+` -C /tmp/bundle .
sha256sum `+stagedBundle+` >/tmp/original`)

	return runScript(t, source, "--verify-backups", stagedBundle, "/tmp/restore")
}

func runBundleScript(t *testing.T, source containers.ContainerHandle, commands string) {
	t.Helper()

	runAsPostgres(t, source, "sh", "-ec", `
mkdir -p /tmp/bundle
cd /tmp/bundle
script=`+stagedScript+`
export bundle=/var/lib/postgresql/databasus-download/bundle

extract() {
    sh "$script" --agent-prepare </dev/null || exit 1
    sh "$script" --agent-extract
}

expect_restore_exit() {
    sh "$script" --agent-restore >/tmp/output 2>&1 && exit 1
    code=$?

    test "$code" = "$1" || { cat /tmp/output; exit 1; }
}

`+commands)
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
