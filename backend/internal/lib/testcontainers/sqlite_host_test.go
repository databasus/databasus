package containers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSqliteHost(t *testing.T) {
	t.Parallel()

	for _, distribution := range []SqliteHostDistribution{SqliteHostDebian, SqliteHostAlpine} {
		t.Run("starts without sqlite3 with the three accounts on "+string(distribution), func(t *testing.T) {
			t.Parallel()

			host := StartSqliteHost(t, SqliteHostSpec{
				Distribution:       distribution,
				IsSqlite3Installed: false,
				ReportedPlatform:   "",
				IsOwnerHomeNoexec:  false,
			})

			_, exitCode := host.RunAs(t, SqliteHostOwner, "command -v sqlite3")
			assert.NotZero(t, exitCode, "the host must not have sqlite3")
			assert.Contains(t, host.RunAsRoot(t, "id owner"), "(app)")
			assert.Contains(t, host.RunAsRoot(t, "id member"), "(app)")
			assert.NotContains(t, host.RunAsRoot(t, "id outsider"), "(app)")
		})
	}

	t.Run("reports the platform it was built to report", func(t *testing.T) {
		t.Parallel()

		host := StartSqliteHost(t, SqliteHostSpec{
			Distribution:       SqliteHostDebian,
			IsSqlite3Installed: false,
			ReportedPlatform:   "FreeBSD amd64",
			IsOwnerHomeNoexec:  false,
		})

		output, exitCode := host.RunAs(t, SqliteHostOwner, "uname -sm")
		require.Zero(t, exitCode)
		assert.Equal(t, "FreeBSD amd64", strings.TrimSpace(output))
	})

	t.Run("has sqlite3 when asked and refuses to run files from a noexec home", func(t *testing.T) {
		t.Parallel()

		host := StartSqliteHost(t, SqliteHostSpec{
			Distribution:       SqliteHostDebian,
			IsSqlite3Installed: true,
			ReportedPlatform:   "",
			IsOwnerHomeNoexec:  true,
		})

		_, exitCode := host.RunAs(t, SqliteHostOwner, "command -v sqlite3")
		assert.Zero(t, exitCode)

		output, exitCode := host.RunAs(
			t,
			SqliteHostOwner,
			`printf '#!/bin/sh\n' > "$HOME/x" && chmod 700 "$HOME/x" && "$HOME/x"`,
		)
		assert.Equal(t, 126, exitCode, output)
	})

	t.Run("serves sftp and bsdtar and makes a socket with the Debian image", func(t *testing.T) {
		t.Parallel()

		host := StartSqliteHost(t, SqliteHostSpec{
			Distribution:       SqliteHostDebian,
			IsSqlite3Installed: false,
			ReportedPlatform:   "",
			IsOwnerHomeNoexec:  false,
		})

		assert.Contains(t, host.RunAsRoot(t, "/usr/sbin/sshd -T"), "subsystem sftp internal-sftp")

		_, exitCode := host.RunAs(t, SqliteHostOwner, "command -v bsdtar")
		assert.Zero(t, exitCode)

		host.MakeSocket(t, "/srv/app/app.sock", SqliteHostOwner)
		_, exitCode = host.RunAs(t, SqliteHostOwner, "test -S /srv/app/app.sock")
		assert.Zero(t, exitCode)
	})

	t.Run("starts without the sftp subsystem when asked", func(t *testing.T) {
		t.Parallel()

		host := StartSqliteHostWithoutSftp(t)

		assert.NotContains(t, host.RunAsRoot(t, "/usr/sbin/sshd -T"), "subsystem sftp")
	})
}
