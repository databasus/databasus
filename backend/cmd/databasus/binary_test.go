package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/clienttools"
	mysqlengine "databasus-backend/internal/engines/mysql"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/testdb"
	"databasus-backend/internal/lib/testplatform"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/lib/toolstub"
	"databasus-backend/migrations"
)

const (
	operatorPassword      = "operator-password-123"
	firstMigration        = "20250605090323_init.sql"
	newerMigrationVersion = 99991231235959
)

//nolint:gochecknoglobals // The binary is built once in TestMain and its path is read-only throughout the test run.
var binaryPath string

func TestMain(m *testing.M) {
	buildDirectory, err := os.MkdirTemp("", "databasus-binary-")
	if err != nil {
		panic(err)
	}

	binaryPath = clienttools.GetExecutablePath(buildDirectory, "databasus")

	buildCommand := exec.CommandContext(context.Background(), "go", "build", "-o", binaryPath, ".")
	//nolint:forbidigo // go build needs the toolchain environment of the test process
	buildCommand.Env = append(os.Environ(), "GOFLAGS=")

	output, err := buildCommand.CombinedOutput()
	if err != nil {
		panic(fmt.Sprintf("build the server binary: %v\n%s", err, output))
	}

	exitCode := m.Run()

	_ = os.RemoveAll(buildDirectory)
	os.Exit(exitCode)
}

//nolint:tparallel // The live server sets process variables. Only isolated binary runs can run in parallel.
func TestBinary(t *testing.T) {
	testplatform.Require(t, "cmd/databasus")
	t.Run("checks every engine before opening the database", checkStartupClients)
	t.Run("rejects an unsupported architecture before probing clients or connecting", checkUnsupportedTarget)

	t.Run("reports the healthcheck outcome without any setting", func(t *testing.T) {
		binaryRun := runBinary(t, newOperatorHost(t), nil, healthcheckSubcommand)

		assert.NotContains(t, binaryRun.output, "panic")

		if binaryRun.exitCode == 0 {
			assert.Contains(t, binaryRun.output, "healthcheck ok")

			return
		}

		assert.Equal(t, 1, binaryRun.exitCode, binaryRun.output)
		assert.Contains(t, binaryRun.output, "healthcheck failed")
	})

	t.Run("names the missing mode without any Docker settings", func(t *testing.T) {
		t.Parallel()
		command := exec.CommandContext(t.Context(), binaryPath)
		command.Dir = newOperatorHost(t).workingDirectory
		command.Env = []string{"DATABASUS_INSTALLATION=docker"}
		output, err := command.CombinedOutput()
		require.Error(t, err)
		assert.Contains(t, string(output), "no .env file found")
		assert.Contains(t, string(output), "ENV_MODE")
	})
	t.Run("stops without an environment file when the connection string is empty", func(t *testing.T) {
		host := newOperatorHost(t)
		environment := map[string]string{"ENV_MODE": "production", "DATABASE_DSN": ""}

		binaryRun := runBinary(t, host, environment)

		assert.NotEqual(t, 0, binaryRun.exitCode, binaryRun.output)
		assert.Contains(t, binaryRun.output, "no .env file found")
		assert.Contains(t, binaryRun.output, "required environment variable is not set: DATABASE_DSN")
		assert.NotContains(t, binaryRun.output, "http server listening")

		refused := runBinary(t, host, environment, "--create-api-token", "--email=owner@databasus.local")

		assert.NotZero(t, refused.exitCode)
		assert.True(t, refused.stdout == "" && strings.Contains(refused.stderr, "DATABASE_DSN"))
	})

	t.Run("probes only the selected directory without Desktop settings", func(t *testing.T) {
		t.Parallel()
		host := newOperatorHost(t)
		root := t.TempDir()
		for _, profile := range []string{filepath.Join(root, "databasus"), t.TempDir()} {
			args := []string{"--test-storage"}
			if filepath.Dir(profile) != root {
				args = append(args, "--desktop-profile", profile)
			}
			require.NoError(t, os.MkdirAll(profile, 0o700))
			for range 2 {
				command := exec.CommandContext(t.Context(), binaryPath, args...)
				command.Dir = host.workingDirectory
				command.Env = []string{"XDG_DATA_HOME=" + root}
				output, err := command.CombinedOutput()
				require.NoError(t, err, string(output))
				require.Contains(t, string(output), "storage test passed")
				require.NoDirExists(t, host.dataDirectory)
				entries, err := os.ReadDir(filepath.Join(profile, "databasus-data", "backups"))
				require.NoError(t, err)
				require.Empty(t, entries)
				require.NoError(t, os.WriteFile(filepath.Join(profile, "desktop.json"), []byte("{"), 0o600))
			}
		}
	})
	t.Run("rejects conflicting installation settings before accessing storage", func(t *testing.T) {
		t.Parallel()
		host := newOperatorHost(t)
		for _, mode := range []string{"docker", "server"} {
			attempt := runBinary(
				t,
				host,
				map[string]string{"DATABASUS_INSTALLATION": mode},
				"--test-storage",
				"--desktop-profile",
				host.workingDirectory,
			)
			require.NotZero(t, attempt.exitCode)
			require.Contains(t, attempt.output, "DATABASUS_INSTALLATION")
			require.NoDirExists(t, host.dataDirectory)
		}
	})
	t.Run("saves and deletes the storage probe without a connection string", func(t *testing.T) {
		host := newOperatorHost(t)

		binaryRun := runBinary(t, host, map[string]string{"ENV_MODE": "production"}, "--test-storage")

		require.Equal(t, 0, binaryRun.exitCode, binaryRun.output)
		assert.Contains(t, binaryRun.output, "storage test passed")

		leftProbes, err := filepath.Glob(filepath.Join(host.dataDirectory, "backups", ".databasus-storage-test-*"))
		require.NoError(t, err)
		assert.Empty(t, leftProbes)
	})

	t.Run("generates a password only when omitted", func(t *testing.T) {
		t.Parallel()

		host := newOperatorHost(t)
		databaseDsn := testdb.Open(t)
		environment := newDatabaseEnvironment(databaseDsn)
		const email = "--email=owner@databasus.local"

		for _, invalid := range []struct {
			flags  []string
			reason string
		}{
			{[]string{"--role=admin", "--password="}, "at least 8 characters"},
			{[]string{"--role="}, "role must be admin or member"},
		} {
			refused := runBinary(t, host, environment, append([]string{"--create-user", email}, invalid.flags...)...)
			require.NotZero(t, refused.exitCode)
			hasReason := strings.Contains(refused.output, invalid.reason)
			assert.True(t, hasReason && !strings.Contains(refused.output, "Password:"))

			accountCount := len(listAccountRows(t, databaseDsn))
			require.Zero(t, accountCount)
		}

		created := runBinary(t, host, environment, "--create-user", email, "--role=admin")
		require.Zero(t, created.exitCode)

		const startup = "environment variables loaded"
		assert.True(t, strings.Contains(created.stdout, startup) && !strings.Contains(created.stderr, startup))

		_, password, hasPassword := strings.Cut(created.stdout, "\nPassword: ")
		password = strings.TrimSpace(password)
		require.True(t, hasPassword && password != "" && strings.Count(created.output, password) == 1)

		logs, err := os.ReadFile(filepath.Join(host.dataDirectory, "databasus.log"))
		require.NoError(t, err)

		assert.False(t, bytes.Contains(logs, []byte(password)))
	})

	t.Run("prints only the token on stdout when issuance succeeds", func(t *testing.T) {
		t.Parallel()

		host := newOperatorHost(t)
		environment := newDatabaseEnvironment(testdb.Open(t))
		const email = "--email=owner@databasus.local"
		created := runBinary(t, host, environment, "--create-user", email, "--role=admin")
		require.Zero(t, created.exitCode)

		issued := runBinary(t, host, environment, "--create-api-token", email)
		require.Zero(t, issued.exitCode)

		require.True(t, regexp.MustCompile(`^dbs_[A-Za-z0-9_-]+\n$`).MatchString(issued.stdout))

		token := strings.TrimSpace(issued.stdout)
		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(token)))

		hasStartupLogs := strings.Contains(issued.stderr, "environment variables loaded")
		assert.True(
			t,
			hasStartupLogs && !strings.Contains(issued.stderr, token) && !strings.Contains(issued.stderr, digest),
		)

		logs, err := os.ReadFile(filepath.Join(host.dataDirectory, "databasus.log"))
		require.NoError(t, err)

		assert.False(t, bytes.Contains(logs, []byte(token)) || bytes.Contains(logs, []byte(digest)))
		assert.True(t, bytes.Contains(logs, []byte("target_user_id")))

		refused := runBinary(t, host, environment, "--create-api-token", "--email=nobody@databasus.local")

		assert.NotZero(t, refused.exitCode)
		assert.True(t, refused.stdout == "" && strings.Contains(refused.stderr, "no user"))
	})

	t.Run("reports committed credentials when stdout is full", func(t *testing.T) {
		t.Parallel()

		host := newOperatorHost(t)
		databaseDsn := testdb.Open(t)
		full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
		require.NoError(t, err)
		t.Cleanup(func() { assert.NoError(t, full.Close()) })

		for _, attempt := range []struct {
			flags    []string
			recovery string
		}{
			{[]string{"--create-user", "--role=admin"}, "--new-password"},
			{[]string{"--create-api-token"}, "delete the token"},
		} {
			command := exec.CommandContext(
				t.Context(),
				binaryPath,
				append(attempt.flags, "--email=owner@databasus.local")...,
			)
			command.Dir = host.workingDirectory
			command.Env = []string{"DATABASUS_INSTALLATION=docker", "HOME=" + host.workingDirectory}
			for name, value := range newDatabaseEnvironment(databaseDsn) {
				command.Env = append(command.Env, name+"="+value)
			}

			var stderr bytes.Buffer
			command.Stdout, command.Stderr = full, &stderr

			err := command.Run()
			require.Error(t, err)

			diagnostic := stderr.String()
			assert.True(t, strings.Contains(diagnostic, "stdout") && strings.Contains(diagnostic, attempt.recovery))
			assert.False(t, strings.Contains(diagnostic, "dbs_") || strings.Contains(diagnostic, "Password:"))
		}
	})

	t.Run("runs every console command on a new database without opening the server port", func(t *testing.T) {
		host := newOperatorHost(t)
		environment := newDatabaseEnvironment(testdb.OpenEmpty(t))
		email := "owner@databasus.local"

		consoleRuns := []struct {
			arguments      []string
			expectedOutput string
		}{
			{
				arguments: []string{
					"--create-user",
					"--email=" + email,
					"--password=" + operatorPassword,
					"--role=admin",
				},
				expectedOutput: email,
			},
			{
				arguments:      []string{"--new-password=rotated-password-456", "--email=" + email},
				expectedOutput: "password reset successfully",
			},
			{arguments: []string{"--disable-2fa"}, expectedOutput: "Two-factor authentication"},
			{arguments: []string{"--reset-2fa", "--email=" + email}, expectedOutput: "Nothing changed"},
			{arguments: []string{"--list-admins"}, expectedOutput: email},
		}

		for _, consoleRun := range consoleRuns {
			binaryRun := runBinary(t, host, environment, consoleRun.arguments...)

			require.Equal(t, 0, binaryRun.exitCode, "%v: %s", consoleRun.arguments, binaryRun.output)
			assert.Contains(t, binaryRun.output, consoleRun.expectedOutput, consoleRun.arguments)
			assert.NotContains(t, binaryRun.output, "http server listening", consoleRun.arguments)
			assert.NoFileExists(t, filepath.Join(host.dataDirectory, "instance-recovery", "journal.json"))
		}
	})

	t.Run("exits non-zero when the password reset names an unknown address", func(t *testing.T) {
		environment := newDatabaseEnvironment(testdb.Open(t))

		binaryRun := runBinary(t, newOperatorHost(t), environment,
			"--new-password=rotated-password-456", "--email=nobody@databasus.local")

		assert.NotEqual(t, 0, binaryRun.exitCode, binaryRun.output)
	})

	t.Run("refuses --create-user with --new-password and changes no account", func(t *testing.T) {
		host := newOperatorHost(t)
		databaseDsn := testdb.Open(t)
		environment := newDatabaseEnvironment(databaseDsn)
		email := "refused@databasus.local"

		createRun := runBinary(t, host, environment,
			"--create-user", "--email="+email, "--password="+operatorPassword, "--role=admin")
		require.Equal(t, 0, createRun.exitCode, createRun.output)

		accountsBeforeRefusal := listAccountRows(t, databaseDsn)

		binaryRun := runBinary(t, host, environment,
			"--create-user", "--email="+email, "--new-password=rotated-password-456")

		assert.NotEqual(t, 0, binaryRun.exitCode, binaryRun.output)
		assert.Contains(t, binaryRun.output, "--password")
		assert.Equal(t, accountsBeforeRefusal, listAccountRows(t, databaseDsn))
	})

	t.Run("refuses --new-password without --email before reading the connection string", func(t *testing.T) {
		binaryRun := runBinary(t, newOperatorHost(t), map[string]string{"ENV_MODE": "production"},
			"--new-password=rotated-password-456")

		assert.NotEqual(t, 0, binaryRun.exitCode, binaryRun.output)
		assert.Contains(t, binaryRun.output, "--email")
		assert.NotContains(t, binaryRun.output, "DATABASE_DSN")
	})

	t.Run("refuses --reset-2fa without --email before reading the connection string", func(t *testing.T) {
		binaryRun := runBinary(t, newOperatorHost(t), map[string]string{"ENV_MODE": "production"}, "--reset-2fa")

		assert.NotEqual(t, 0, binaryRun.exitCode, binaryRun.output)
		assert.Contains(t, binaryRun.output, "--email")
		assert.NotContains(t, binaryRun.output, "DATABASE_DSN")
	})

	t.Run("resets a password with the server running on the same installation", func(t *testing.T) {
		host := newOperatorHost(t)
		databaseDsn := testdb.Open(t)
		environment := newDatabaseEnvironment(databaseDsn)
		email := "running@databasus.local"
		serverAddress := startRebuildingServer(t, host, databaseDsn).address

		createRun := runBinary(t, host, environment,
			"--create-user", "--email="+email, "--password="+operatorPassword, "--role=admin")
		require.Equal(t, 0, createRun.exitCode, createRun.output)

		requireVersionAnswers(t, serverAddress)

		client := apiclient.New(t, "http://"+serverAddress)
		password := operatorPassword
		signedIn, err := client.SignInWithResponse(
			t.Context(),
			apiclient.SignInRequest{Email: email, Password: &password, CloudflareTurnstileToken: nil},
		)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, signedIn.StatusCode(), string(signedIn.Body))
		session, err := signedIn.JSON200.AsSignInCompleted()
		require.NoError(t, err)
		previousClient := apiclient.New(
			t,
			"http://"+serverAddress,
			apiclient.WithSessionCookie(apiclient.GetSessionToken(t, signedIn.HTTPResponse)),
		)

		resetRun := runBinary(t, host, environment, "--new-password=rotated-password-456", "--email="+email)

		require.Equal(t, 0, resetRun.exitCode, resetRun.output)

		refused, err := previousClient.GetUserWithResponse(t.Context(), session.UserId)
		require.NoError(t, err)
		require.Equal(t, http.StatusUnauthorized, refused.StatusCode(), string(refused.Body))

		password = "rotated-password-456"
		freshSignIn, err := client.SignInWithResponse(
			t.Context(),
			apiclient.SignInRequest{Email: email, Password: &password, CloudflareTurnstileToken: nil},
		)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, freshSignIn.StatusCode(), string(freshSignIn.Body))
		freshSession, err := freshSignIn.JSON200.AsSignInCompleted()
		require.NoError(t, err)
		freshClient := apiclient.New(
			t,
			"http://"+serverAddress,
			apiclient.WithSessionCookie(apiclient.GetSessionToken(t, freshSignIn.HTTPResponse)),
		)
		readUser, err := freshClient.GetUserWithResponse(t.Context(), freshSession.UserId)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))

		requireVersionAnswers(t, serverAddress)
	})

	t.Run("stops the server and a console command without changes when the schema is newer", func(t *testing.T) {
		host := newOperatorHost(t)
		writeWorkingClients(t, host)
		databaseDsn := testdb.Open(t)
		environment := newDatabaseEnvironment(databaseDsn)
		email := "rolled-back@databasus.local"

		createRun := runBinary(t, host, environment,
			"--create-user", "--email="+email, "--password="+operatorPassword, "--role=admin")
		require.Equal(t, 0, createRun.exitCode, createRun.output)

		executeStatement(t, databaseDsn, fmt.Sprintf(
			"INSERT INTO goose_db_version (version_id, is_applied) VALUES (%d, TRUE)", newerMigrationVersion,
		))

		accountsBeforeRollback := listAccountRows(t, databaseDsn)
		versionsBeforeRollback := listMigrationVersions(t, databaseDsn)
		brokenPath := filepath.Join(host.getClientToolsRoot(t), "postgresql", "postgresql-17", "bin", "pg_restore")
		require.NoError(t, os.Rename(brokenPath, brokenPath+".absent"))
		brokenRun := runBinary(t, host, environment)
		require.NotZero(t, brokenRun.exitCode)
		require.Contains(t, brokenRun.output, "client command not found: pg_restore")
		require.NotContains(t, brokenRun.output, "after an upgrade is not supported")
		require.NotContains(t, brokenRun.output, strconv.Itoa(newerMigrationVersion))
		require.Equal(t, versionsBeforeRollback, listMigrationVersions(t, databaseDsn))
		require.NoError(t, os.Rename(brokenPath+".absent", brokenPath))

		keyBeforeRollback := readHostFile(t, filepath.Join(host.dataDirectory, "secret.key"))
		localBackupPath := filepath.Join(host.dataDirectory, "backups", "kept-backup.dump")
		require.NoError(t, os.MkdirAll(filepath.Dir(localBackupPath), 0o700))
		require.NoError(t, os.WriteFile(localBackupPath, []byte("local backup"), 0o600))

		binaryRuns := map[string]binaryRun{
			"server":         runBinary(t, host, environment),
			"password reset": runBinary(t, host, environment, "--new-password=rotated-password-456", "--email="+email),
		}

		for runName, binaryRun := range binaryRuns {
			assert.NotEqual(t, 0, binaryRun.exitCode, "%s: %s", runName, binaryRun.output)
			assert.Contains(t, binaryRun.output, strconv.Itoa(newerMigrationVersion), runName)
			assert.Contains(t, binaryRun.output, "after an upgrade is not supported", runName)
			assert.Contains(t, binaryRun.output, "start a fresh installation", runName)
			assert.Contains(t, binaryRun.output, "docker volume rm <data-volume>", runName)
			assert.Contains(t, binaryRun.output, "docker rm -f -v databasus", runName)
			assert.NotContains(t, binaryRun.output, "http server listening", runName)
			assert.NotContains(t, binaryRun.output, "password reset successfully", runName)
		}

		assert.Equal(t, accountsBeforeRollback, listAccountRows(t, databaseDsn))
		assert.Equal(t, versionsBeforeRollback, listMigrationVersions(t, databaseDsn))
		assert.Equal(t, keyBeforeRollback, readHostFile(t, filepath.Join(host.dataDirectory, "secret.key")))
		assert.Equal(t, []byte("local backup"), readHostFile(t, localBackupPath))
	})

	t.Run("stops on a failed migration without opening the port and applies it after the fix", func(t *testing.T) {
		host := newOperatorHost(t)
		writeWorkingClients(t, host)
		databaseDsn := testdb.OpenEmpty(t)
		environment := newDatabaseEnvironment(databaseDsn)
		executeStatement(t, databaseDsn, "CREATE TABLE users (id INT)")

		serverRun := runBinary(t, host, environment)

		assert.NotEqual(t, 0, serverRun.exitCode, serverRun.output)
		assert.Contains(t, serverRun.output, firstMigration)
		assert.NotContains(t, serverRun.output, "http server listening")

		executeStatement(t, databaseDsn, "DROP TABLE users")

		listRun := runBinary(t, host, environment, "--list-admins")

		require.Equal(t, 0, listRun.exitCode, listRun.output)
	})

	t.Run("refuses to start before migrating when a postgresql client is broken", func(t *testing.T) {
		host := newOperatorHost(t)
		writeWorkingClients(t, host)
		broken := filepath.Join(host.getClientToolsRoot(t), "postgresql", "postgresql-17", "bin", "pg_dump")
		require.NoError(t, toolstub.WriteExecutable(broken, "#!/bin/sh\nexit 1\n"))
		databaseDsn := testdb.OpenEmpty(t)
		db, err := database.Open(t.Context(), databaseDsn)
		require.NoError(t, err)
		pool, err := db.DB()
		require.NoError(t, err)
		defer func() { _ = pool.Close() }()
		provider, err := goose.NewProvider(goose.DialectPostgres, pool, migrations.Files)
		require.NoError(t, err)
		sources := provider.ListSources()
		require.Greater(t, len(sources), 1)
		_, err = provider.UpTo(t.Context(), sources[len(sources)-2].Version)
		require.NoError(t, err)
		before := listMigrationVersions(t, databaseDsn)
		require.Equal(t, sources[len(sources)-2].Version, before[len(before)-1])

		serverRun := runBinary(t, host, newDatabaseEnvironment(databaseDsn))

		assert.NotEqual(t, 0, serverRun.exitCode, serverRun.output)
		assert.Contains(t, serverRun.output, "client tools check failed")
		assert.Contains(t, serverRun.output, "pg_dump")
		assert.NotContains(t, serverRun.output, "running database migrations")
		require.Equal(t, before, listMigrationVersions(t, databaseDsn))
	})

	t.Run("refuses to start before migrating when the client tools cannot be found", func(t *testing.T) {
		databaseDsn := testdb.OpenEmpty(t)

		serverRun := runBinary(t, newOperatorHost(t), newDatabaseEnvironment(databaseDsn))

		assert.NotEqual(t, 0, serverRun.exitCode, serverRun.output)
		assert.Contains(t, serverRun.output, "client tools could not be found")
		requireNoMigrationRan(t, databaseDsn, serverRun)
	})

	t.Run("refuses to migrate when only a mysql client is broken", func(t *testing.T) {
		host := newOperatorHost(t)
		writeWorkingClients(t, host)
		writeBrokenClients(t, mysqlengine.GetClientToolBundles(host.getClientToolsRoot(t)))
		databaseDsn := testdb.OpenEmpty(t)
		executeStatement(t, databaseDsn, "CREATE TABLE users (id INT)")

		serverRun := runBinary(t, host, newDatabaseEnvironment(databaseDsn))

		assert.NotEqual(t, 0, serverRun.exitCode, serverRun.output)
		assert.Contains(t, serverRun.output, "client tools check failed")
		assert.Contains(t, serverRun.output, "mysql")
		requireNoMigrationRan(t, databaseDsn, serverRun)
		assert.NotContains(t, serverRun.output, "http server listening")
	})
}

// operatorHost is a working directory whose data volume and .env belong to one test. The binary finds
// its root through the go.mod above its working directory, as in a checkout.
type operatorHost struct {
	workingDirectory string
	dataDirectory    string
}

func newOperatorHost(t *testing.T) operatorHost {
	t.Helper()

	rootDirectory := t.TempDir()
	workingDirectory := filepath.Join(rootDirectory, "backend")
	require.NoError(t, os.MkdirAll(workingDirectory, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(workingDirectory, "go.mod"), []byte("module host\n"), 0o600))

	return operatorHost{
		workingDirectory: workingDirectory,
		dataDirectory:    filepath.Join(rootDirectory, "databasus-data"),
	}
}

// getClientToolsRoot is where the binary finds its client tools from this host's working directory.
func (h operatorHost) getClientToolsRoot(t *testing.T) string {
	t.Helper()

	return filepath.Join(filepath.Dir(h.workingDirectory), "assets", "tools", filepath.Base(getRealClientToolsRoot(t)))
}

func getRealClientToolsRoot(t *testing.T) string {
	t.Helper()

	workingDirectory, err := os.Getwd()
	require.NoError(t, err)

	realClientToolsRoot, err := clienttools.FindBundleRoot(workingDirectory)
	require.NoError(t, err)

	return realClientToolsRoot
}

func writeWorkingClients(t *testing.T, host operatorHost) {
	t.Helper()
	installClients(t, clientInstallation{root: host.getClientToolsRoot(t), isDesktop: false})
}

func writeBrokenClients(t *testing.T, bundles []clienttools.Bundle) {
	t.Helper()

	for _, bundle := range bundles {
		for _, command := range bundle.RequiredCommands {
			toolstub.Write(t, filepath.Join(bundle.BinDir, command), toolstub.Spec{
				IsReadingStdin: false,
				ExitCode:       1,
			})
		}
	}
}

func requireNoMigrationRan(t *testing.T, databaseDsn string, serverRun binaryRun) {
	t.Helper()

	assert.NotContains(t, serverRun.output, "running database migrations")

	db, err := database.Open(t.Context(), databaseDsn)
	require.NoError(t, err)

	defer func() {
		sqlDB, sqlErr := db.DB()
		if sqlErr == nil {
			_ = sqlDB.Close()
		}
	}()

	var isMigrationTablePresent bool
	require.NoError(t, db.WithContext(t.Context()).
		Raw("SELECT to_regclass('goose_db_version') IS NOT NULL").
		Scan(&isMigrationTablePresent).Error)
	assert.False(t, isMigrationTablePresent, serverRun.output)
}

type binaryRun struct {
	exitCode int
	output   string
	stdout   string
	stderr   string
}

// runBinary starts the binary with only the given variables, so nothing from the test process or the
// checkout's .env leaks into it.
func runBinary(t *testing.T, host operatorHost, variables map[string]string, arguments ...string) binaryRun {
	t.Helper()

	runCtx, cancelRun := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancelRun()

	command := exec.CommandContext(runCtx, binaryPath, arguments...)
	command.Dir = host.workingDirectory
	//nolint:forbidigo // the binary looks up nothing but PATH from the test process
	command.Env = []string{
		"DATABASUS_INSTALLATION=docker",
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + host.workingDirectory,
	}

	for name, value := range variables {
		command.Env = append(command.Env, name+"="+value)
	}

	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr

	err := command.Run()
	if _, isExitError := errors.AsType[*exec.ExitError](err); !isExitError {
		require.NoError(t, err)
	}

	return binaryRun{
		exitCode: command.ProcessState.ExitCode(), output: stdout.String() + stderr.String(),
		stdout: stdout.String(), stderr: stderr.String(),
	}
}

func newDatabaseEnvironment(databaseDsn string) map[string]string {
	return map[string]string{
		"ENV_MODE":                       "production",
		"DATABASE_DSN":                   databaseDsn,
		"IS_DISABLE_ANONYMOUS_TELEMETRY": "true",
	}
}

// requireVersionAnswers waits until the server answers, since Serve opens its port in its own
// goroutine.
func requireVersionAnswers(t *testing.T, address string) {
	t.Helper()

	testwait.Until(t, "GET /api/v1/system/version to answer", func(ctx context.Context) error {
		return checkServerAlive(ctx, "http://"+address)
	})
}

func executeStatement(t *testing.T, databaseDsn, statement string) {
	t.Helper()

	db, err := database.Open(t.Context(), databaseDsn)
	require.NoError(t, err)

	require.NoError(t, db.WithContext(t.Context()).Exec(statement).Error)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
}

type accountRow struct {
	Email          string
	HashedPassword string
	Role           string
}

func listAccountRows(t *testing.T, databaseDsn string) []accountRow {
	t.Helper()

	db, err := database.Open(t.Context(), databaseDsn)
	require.NoError(t, err)

	defer func() {
		sqlDB, sqlErr := db.DB()
		if sqlErr == nil {
			_ = sqlDB.Close()
		}
	}()

	var accountRows []accountRow
	require.NoError(t, db.WithContext(t.Context()).
		Raw("SELECT email, hashed_password, role FROM users ORDER BY email").
		Scan(&accountRows).Error)

	return accountRows
}

func listMigrationVersions(t *testing.T, databaseDsn string) []int64 {
	t.Helper()

	db, err := database.Open(t.Context(), databaseDsn)
	require.NoError(t, err)

	defer func() {
		sqlDB, sqlErr := db.DB()
		if sqlErr == nil {
			_ = sqlDB.Close()
		}
	}()

	var migrationVersions []int64
	require.NoError(t, db.WithContext(t.Context()).
		Raw("SELECT version_id FROM goose_db_version ORDER BY id").
		Scan(&migrationVersions).Error)

	return migrationVersions
}

func readHostFile(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)
	require.NoError(t, err)

	return content
}
