package physical

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestProposeSlotWalLimit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                       string
		databasesSizeBytes         int64
		expectedProposedLimitBytes int64
	}{
		{
			name:                       "proposes 10 GB for a 20 GB cluster",
			databasesSizeBytes:         20 * bytesPerGigabyte,
			expectedProposedLimitBytes: 10 * bytesPerGigabyte,
		},
		{
			name:                       "proposes 25 GB for a 100 GB cluster",
			databasesSizeBytes:         100 * bytesPerGigabyte,
			expectedProposedLimitBytes: 25 * bytesPerGigabyte,
		},
		{
			name:                       "proposes 256 GB for a 1 TB cluster",
			databasesSizeBytes:         1024 * bytesPerGigabyte,
			expectedProposedLimitBytes: 256 * bytesPerGigabyte,
		},
		{
			name:                       "proposes 10 GB for an empty cluster",
			databasesSizeBytes:         0,
			expectedProposedLimitBytes: 10 * bytesPerGigabyte,
		},
		{
			name:                       "rounds a quarter up to whole gigabytes",
			databasesSizeBytes:         101 * bytesPerGigabyte,
			expectedProposedLimitBytes: 26 * bytesPerGigabyte,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, testCase.expectedProposedLimitBytes, ProposeSlotWalLimitBytes(testCase.databasesSizeBytes))
		})
	}
}

//nolint:tparallel // Scenarios that change cluster-wide state (a limit, a platform role, a slot) run before the parallel ones on the shared server.
func TestSlotWalLimitCheck(t *testing.T) {
	t.Parallel()

	runOnEverySupportedVersion(t, func(t *testing.T, server testServer) {
		t.Helper()

		t.Run("reports another slot holding more wal than a small limit", func(t *testing.T) {
			ownSlotName := newSlotName()
			otherSlotName := newSlotName()
			server.createReservedPhysicalSlot(t, ownSlotName)
			server.createReservedPhysicalSlot(t, otherSlotName)
			t.Cleanup(func() { server.dropSlot(t, ownSlotName); server.dropSlot(t, otherSlotName) })
			execStatements(t, server.connectAs(t, getAdminRole()),
				"CREATE TABLE slot_wal_ballast_"+newNameSuffix()+" AS SELECT generate_series(1, 200000) AS n",
			)

			check, err := server.newSource(getAdminRole()).
				CheckSlotWalLimit(t.Context(), newTestLogger(t), []string{ownSlotName})

			require.NoError(t, err)
			assert.True(t, check.HasOtherSlots)
			assert.Greater(t, check.LargestOtherSlotWalBytes, bytesPerMegabyte)
		})

		t.Run("reports no other slots when only the database's own slots exist", func(t *testing.T) {
			ownSlotName := newSlotName()
			server.createReservedPhysicalSlot(t, ownSlotName)
			t.Cleanup(func() { server.dropSlot(t, ownSlotName) })

			check, err := server.newSource(getAdminRole()).
				CheckSlotWalLimit(t.Context(), newTestLogger(t), []string{ownSlotName})

			require.NoError(t, err)
			assert.False(t, check.HasOtherSlots)
			assert.Zero(t, check.LargestOtherSlotWalBytes)
		})

		t.Run("reports a managed service when the rds_replication role exists", func(t *testing.T) {
			server.createClusterRole(t, "rds_replication", false)

			check, err := server.newSource(getAdminRole()).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

			require.NoError(t, err)
			assert.True(t, check.IsManagedService)
		})

		t.Run("reports a set limit of 5 GB", func(t *testing.T) {
			server.setSlotWalKeepSize(t, "'5GB'")
			defer server.setSlotWalKeepSize(t, "-1")

			check, err := server.newSource(getAdminRole()).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

			require.NoError(t, err)
			require.NotNil(t, check.LimitBytes)
			assert.Equal(t, 5*bytesPerGigabyte, *check.LimitBytes)
		})

		t.Run("leaves a database the user may not connect to out of the size", func(t *testing.T) {
			adminConn := server.connectAs(t, getAdminRole())
			hiddenDatabaseName := "hidden_db_" + newNameSuffix()
			execStatements(t, adminConn,
				fmt.Sprintf(`CREATE DATABASE "%s"`, hiddenDatabaseName),
				fmt.Sprintf(`REVOKE CONNECT ON DATABASE "%s" FROM PUBLIC`, hiddenDatabaseName),
			)
			t.Cleanup(func() {
				_, _ = adminConn.Exec(
					context.WithoutCancel(t.Context()),
					fmt.Sprintf(`DROP DATABASE "%s"`, hiddenDatabaseName),
				)
			})
			ordinaryRole := server.createLoginRole(t, "")

			var visibleSizeBytes int64
			require.NoError(t, adminConn.QueryRow(t.Context(), `
				SELECT sum(pg_database_size(oid))::bigint FROM pg_database
				WHERE datallowconn AND datname <> $1
			`, hiddenDatabaseName).Scan(&visibleSizeBytes))

			check, err := server.newSource(ordinaryRole).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

			require.NoError(t, err)
			assert.Equal(t, visibleSizeBytes, check.DatabasesSizeBytes)
		})

		t.Run("reports that a superuser may set the missing limit on a self-managed source", func(t *testing.T) {
			t.Parallel()

			check, err := server.newSource(getAdminRole()).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

			require.NoError(t, err)
			assert.Nil(t, check.LimitBytes)
			assert.True(t, check.CanSetLimit)
			assert.False(t, check.IsManagedService)
			assert.Positive(t, check.DatabasesSizeBytes)
			assert.Equal(t, minimumProposedSlotWalLimitBytes, ProposeSlotWalLimitBytes(check.DatabasesSizeBytes))
		})

		t.Run("reports that a role granted alter system on the parameter may set the limit", func(t *testing.T) {
			t.Parallel()
			parameterRole := server.createParameterRole(t)

			check, err := server.newSource(parameterRole).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

			require.NoError(t, err)
			assert.True(t, check.CanSetLimit)
			assert.False(t, check.IsManagedService)
		})

		t.Run(
			"reports that a role granted alter system without pg_reload_conf may not set the limit",
			func(t *testing.T) {
				t.Parallel()
				parameterOnlyRole := server.createLoginRole(t, "")
				execStatements(
					t,
					server.connectAs(t, getAdminRole()),
					fmt.Sprintf(
						`GRANT ALTER SYSTEM ON PARAMETER max_slot_wal_keep_size TO "%s"`,
						parameterOnlyRole.Name,
					),
				)

				check, err := server.newSource(parameterOnlyRole).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

				require.NoError(t, err)
				assert.False(t, check.CanSetLimit)
			},
		)

		t.Run("reports that a role without the privilege may not set the limit", func(t *testing.T) {
			t.Parallel()
			ordinaryRole := server.createLoginRole(t, "")

			check, err := server.newSource(ordinaryRole).CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

			require.NoError(t, err)
			assert.False(t, check.CanSetLimit)
		})
	}, containers.WithoutSlotWalLimit())

	for _, image := range getSupportedVersionImages() {
		t.Run(image, func(t *testing.T) {
			t.Run("reports a standby as unable to set the limit with its slots unmeasured", func(t *testing.T) {
				_, standby := containers.StartPhysicalPrimaryWithStandby(t, image)
				standbyServer := testServer{endpoint: standby, image: image, version: ""}
				standbySlotName := newSlotName()
				require.NoError(
					t,
					standbyServer.openInspection(t, getAdminRole()).CreateSlot(t.Context(), standbySlotName),
				)

				check, err := standbyServer.newSource(getAdminRole()).
					CheckSlotWalLimit(t.Context(), newTestLogger(t), nil)

				require.NoError(t, err)
				assert.False(t, check.CanSetLimit)
				assert.True(t, check.HasOtherSlots)
				assert.Zero(t, check.LargestOtherSlotWalBytes)
			})
		})
	}
}

//nolint:tparallel // Every scenario changes max_slot_wal_keep_size of the shared server, so they run one after another.
func TestSetSlotWalLimit(t *testing.T) {
	t.Parallel()

	runOnEverySupportedVersion(t, func(t *testing.T, server testServer) {
		t.Helper()

		t.Run("sets the limit as a superuser and changes nothing else", func(t *testing.T) {
			defer server.setSlotWalKeepSize(t, "-1")
			settingsBefore := server.readOtherSettingsAndPrivileges(t)

			slotWalLimitSet, err := server.newSource(getAdminRole()).
				SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(25*bytesPerGigabyte))

			require.NoError(t, err)
			assert.Equal(t, SlotWalLimitSet{LimitBytes: 25 * bytesPerGigabyte, IsChanged: true}, slotWalLimitSet)
			assert.Equal(t, "25GB", server.showSlotWalKeepSize(t))
			assert.Equal(t, settingsBefore, server.readOtherSettingsAndPrivileges(t))
		})

		t.Run("sets the limit with the parameter privilege", func(t *testing.T) {
			defer server.setSlotWalKeepSize(t, "-1")
			parameterRole := server.createParameterRole(t)

			slotWalLimitSet, err := server.newSource(parameterRole).
				SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(10*bytesPerGigabyte))

			require.NoError(t, err)
			assert.Equal(t, SlotWalLimitSet{LimitBytes: 10 * bytesPerGigabyte, IsChanged: true}, slotWalLimitSet)
			assert.Equal(t, "10GB", server.showSlotWalKeepSize(t))
		})

		t.Run("refuses a role without the privilege", func(t *testing.T) {
			ordinaryRole := server.createLoginRole(t, "")

			_, err := server.newSource(ordinaryRole).
				SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(10*bytesPerGigabyte))

			require.ErrorIs(t, err, ErrSlotWalLimitNotSettable)
			assert.Equal(t, "-1", server.showSlotWalKeepSize(t))
		})

		t.Run("refuses when another slot holds more wal than the limit and keeps the slot", func(t *testing.T) {
			lagSlotName := newSlotName()
			server.createReservedPhysicalSlot(t, lagSlotName)
			t.Cleanup(func() { server.dropSlot(t, lagSlotName) })
			execStatements(t, server.connectAs(t, getAdminRole()),
				"CREATE TABLE slot_wal_ballast_"+newNameSuffix()+" AS SELECT generate_series(1, 200000) AS n",
			)

			_, err := server.newSource(getAdminRole()).
				SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(bytesPerMegabyte))

			require.ErrorIs(t, err, ErrSlotWalLimitNotSettable)
			assert.Equal(t, "-1", server.showSlotWalKeepSize(t))
			lagSlot, err := server.openInspection(t, getAdminRole()).GetSlot(t.Context(), lagSlotName)
			require.NoError(t, err)
			require.NotNil(t, lagSlot)
			assert.NotEqual(t, "lost", lagSlot.WalStatus)
		})

		t.Run("returns an existing limit unchanged to a role without the privilege", func(t *testing.T) {
			server.setSlotWalKeepSize(t, "'2GB'")
			defer server.setSlotWalKeepSize(t, "-1")
			ordinaryRole := server.createLoginRole(t, "")

			slotWalLimitSet, err := server.newSource(ordinaryRole).
				SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(10*bytesPerGigabyte))

			require.NoError(t, err)
			assert.Equal(t, SlotWalLimitSet{LimitBytes: 2 * bytesPerGigabyte, IsChanged: false}, slotWalLimitSet)
			assert.Equal(t, "2GB", server.showSlotWalKeepSize(t))
		})

		t.Run("refuses when the source does not allow alter system", func(t *testing.T) {
			server.setAllowAlterSystem(t, "off")
			defer server.setAllowAlterSystem(t, "on")

			_, err := server.newSource(getAdminRole()).
				SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(10*bytesPerGigabyte))

			require.ErrorIs(t, err, ErrSlotWalLimitNotSettable)
			assert.Equal(t, "-1", server.showSlotWalKeepSize(t))
		})
	}, containers.WithoutSlotWalLimit())

	for _, image := range getSupportedVersionImages() {
		t.Run(image, func(t *testing.T) {
			t.Run("resets the written limit when the reload does not apply it", func(t *testing.T) {
				server := startTestServer(t, image, containers.WithCommandLineSlotWalLimit("-1"))

				_, err := server.newSource(getAdminRole()).
					SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(10*bytesPerGigabyte))

				require.ErrorIs(t, err, ErrSlotWalLimitNotSettable)
				assert.Equal(t, "-1", server.showSlotWalKeepSize(t))
				assert.Zero(t, server.countAutoConfSlotWalKeepSizeEntries(t))
			})

			t.Run("refuses a standby", func(t *testing.T) {
				_, standby := containers.StartPhysicalPrimaryWithStandby(t, image, containers.WithoutSlotWalLimit())
				standbyServer := testServer{endpoint: standby, image: image, version: ""}

				_, err := standbyServer.newSource(getAdminRole()).
					SetSlotWalLimit(t.Context(), newTestLogger(t), nil, proposeFixedLimit(10*bytesPerGigabyte))

				require.ErrorIs(t, err, ErrSlotWalLimitNotSettable)
				assert.Equal(t, "-1", standbyServer.showSlotWalKeepSize(t))
			})
		})
	}
}

func TestCancelSlotWalLimitReload(t *testing.T) {
	t.Parallel()

	server := startTestServer(t, "postgres:17", containers.WithCommandLineSlotWalLimit("-1"))
	writer := server.connectAs(t, getAdminRole())
	blocker := server.connectAs(t, getAdminRole())
	execStatements(t, writer,
		"ALTER SYSTEM SET max_slot_wal_keep_size = '10GB'",
		`CREATE TEMP VIEW pg_settings AS
		 SELECT name, setting FROM pg_catalog.pg_settings, pg_advisory_xact_lock(42)`,
	)
	execStatements(t, blocker, "SELECT pg_advisory_lock(42)")

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	writerPID := writer.PgConn().PID()
	result := make(chan error, 1)
	go func() {
		_, err := reloadAndWaitForSlotWalLimit(ctx, writer, 10*bytesPerGigabyte)
		result <- err
	}()

	testwait.Until(t, "the settings query waits on the advisory lock", func(ctx context.Context) error {
		var isWaiting bool
		err := blocker.QueryRow(ctx, "SELECT pg_backend_pid() = ANY(pg_blocking_pids($1))", writerPID).Scan(&isWaiting)
		if err != nil {
			return err
		}
		if !isWaiting {
			return fmt.Errorf("the settings query has not started")
		}
		return nil
	})
	cancel()
	execStatements(t, blocker, "SELECT pg_advisory_unlock(42)")

	require.ErrorIs(t, <-result, context.Canceled)
	require.NoError(t, resetSlotWalLimit(ctx, writer))
	assert.Zero(t, server.countAutoConfSlotWalKeepSizeEntries(t))
}

func proposeFixedLimit(limitBytes int64) func(int64) int64 {
	return func(int64) int64 { return limitBytes }
}

func (s testServer) countAutoConfSlotWalKeepSizeEntries(t *testing.T) int {
	t.Helper()

	var entryCount int
	require.NoError(t, s.connectAs(t, getAdminRole()).QueryRow(t.Context(), `
		SELECT count(*)
		FROM pg_file_settings
		WHERE name = 'max_slot_wal_keep_size' AND sourcefile LIKE '%postgresql.auto.conf'
	`).Scan(&entryCount))

	return entryCount
}

// createParameterRole grants what a non-superuser needs to set the limit: ALTER SYSTEM on the
// parameter, and pg_reload_conf to apply it.
func (s testServer) createParameterRole(t *testing.T) testRole {
	t.Helper()

	parameterRole := s.createLoginRole(t, "")
	execStatements(t, s.connectAs(t, getAdminRole()),
		fmt.Sprintf(`GRANT ALTER SYSTEM ON PARAMETER max_slot_wal_keep_size TO "%s"`, parameterRole.Name),
		fmt.Sprintf(`GRANT EXECUTE ON FUNCTION pg_reload_conf() TO "%s"`, parameterRole.Name),
	)

	return parameterRole
}

func (s testServer) dropSlot(t *testing.T, slotName string) {
	t.Helper()

	cleanupConn, err := pgx.Connect(context.WithoutCancel(t.Context()), s.getConnString(getAdminRole(), false))
	require.NoError(t, err)

	defer closeTestConn(t, cleanupConn.Close)

	_, err = cleanupConn.Exec(context.WithoutCancel(t.Context()),
		"SELECT pg_drop_replication_slot(slot_name) FROM pg_replication_slots WHERE slot_name = $1", slotName)
	require.NoError(t, err)
}

func (s testServer) showSlotWalKeepSize(t *testing.T) string {
	t.Helper()

	var value string
	require.NoError(t, s.connectAs(t, getAdminRole()).QueryRow(t.Context(), "SHOW max_slot_wal_keep_size").Scan(&value))

	return value
}

// setSlotWalKeepSize takes a SQL literal, because -1 is an integer and a size is a quoted string.
func (s testServer) setSlotWalKeepSize(t *testing.T, literal string) {
	t.Helper()

	conn, err := pgx.Connect(context.WithoutCancel(t.Context()), s.getConnString(getAdminRole(), false))
	require.NoError(t, err)

	defer closeTestConn(t, conn.Close)

	_, err = conn.Exec(context.WithoutCancel(t.Context()), "ALTER SYSTEM SET max_slot_wal_keep_size = "+literal)
	require.NoError(t, err)
	s.reloadAndWaitFor(t, conn, "max_slot_wal_keep_size", literal)
}

// setAllowAlterSystem appends to postgresql.conf, because allow_alter_system cannot be changed
// through ALTER SYSTEM.
func (s testServer) setAllowAlterSystem(t *testing.T, value string) {
	t.Helper()

	conn, err := pgx.Connect(context.WithoutCancel(t.Context()), s.getConnString(getAdminRole(), false))
	require.NoError(t, err)

	defer closeTestConn(t, conn.Close)

	var configFile string
	require.NoError(t, conn.QueryRow(context.WithoutCancel(t.Context()), "SHOW config_file").Scan(&configFile))

	_, err = conn.Exec(context.WithoutCancel(t.Context()), fmt.Sprintf(
		`COPY (SELECT 'allow_alter_system = %s') TO PROGRAM 'cat >> %s'`, value, configFile,
	))
	require.NoError(t, err)
	s.reloadAndWaitFor(t, conn, "allow_alter_system", value)
}

func (s testServer) reloadAndWaitFor(t *testing.T, conn *pgx.Conn, settingName, literal string) {
	t.Helper()

	_, err := conn.Exec(context.WithoutCancel(t.Context()), "SELECT pg_reload_conf()")
	require.NoError(t, err)

	expectedValue := literal
	if len(literal) > 1 && literal[0] == '\'' {
		expectedValue = literal[1 : len(literal)-1]
	}

	testwait.Until(t, settingName+" is reloaded", func(ctx context.Context) error {
		var currentValue string
		if err := conn.QueryRow(ctx, "SHOW "+settingName).Scan(&currentValue); err != nil {
			return err
		}
		if currentValue != expectedValue {
			return fmt.Errorf("%s is %s, not %s", settingName, currentValue, expectedValue)
		}
		return nil
	})
}

// readOtherSettingsAndPrivileges snapshots what setting the limit must leave alone.
func (s testServer) readOtherSettingsAndPrivileges(t *testing.T) []string {
	t.Helper()

	rows, err := s.connectAs(t, getAdminRole()).Query(t.Context(), `
		SELECT 'setting ' || name || '=' || setting FROM pg_settings
		WHERE name <> 'max_slot_wal_keep_size'
		UNION ALL
		SELECT 'role ' || rolname || ' ' || rolsuper || rolcreaterole || rolreplication || rolbypassrls
		FROM pg_roles
		UNION ALL
		SELECT 'member ' || roleid || '>' || member FROM pg_auth_members
		UNION ALL
		SELECT 'parameter ' || parname || ' ' || COALESCE(paracl::text, '') FROM pg_parameter_acl
		ORDER BY 1
	`)
	require.NoError(t, err)

	snapshot, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)

	return snapshot
}
