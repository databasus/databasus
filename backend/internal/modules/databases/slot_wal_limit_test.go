package databases_test

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testplatform"
)

func TestPhysicalDatabaseSlotWalLimit(t *testing.T) {
	testplatform.Require(t, "internal/modules/databases")
	t.Parallel()

	physicalBackupTypes := []apiclient.PhysicalBackupType{
		apiclient.PhysicalBackupTypeFULL,
		apiclient.PhysicalBackupTypeFULLINCREMENTAL,
		apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM,
	}

	for _, image := range []string{"postgres:17", "postgres:19"} {
		t.Run(image, func(t *testing.T) {
			t.Parallel()

			unlimitedServer := containers.StartPhysicalPostgres(t, image, containers.WithoutSlotWalLimit())

			for _, backupType := range physicalBackupTypes {
				t.Run("refuses a test and a creation of "+string(backupType)+" backups without a limit",
					func(t *testing.T) {
						t.Parallel()
						tm := newTeam(t)
						settings := fromPhysicalSettings(t, newPhysicalSettings(unlimitedServer, backupType))

						testResult := testUnsavedSettings(
							t,
							tm.owner,
							newSettingsTarget(tm.workspace.Id, nil, settings),
						)
						response, err := tm.owner.Client.CreateDatabaseWithResponse(
							t.Context(),
							newCreation(tm, settings),
						)

						assert.False(t, testResult.IsConnected)
						assert.Equal(t, new(apiclient.DatabaseConnectionFailureNOSLOTWALLIMIT), testResult.Reason)
						require.NoError(t, err)
						requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
							apiclient.ProblemCodeSlotWalLimitMissing)
						assert.Contains(t, response.ApplicationproblemJSON400.Detail, "max_slot_wal_keep_size")
						assert.Empty(t, listDatabases(t, tm.owner, tm.workspace.Id))
					})
			}

			t.Run("refuses changes of a saved database whose source lost its limit", func(t *testing.T) {
				t.Parallel()
				server := containers.StartPhysicalPostgres(t, image)
				tm := newTeam(t)
				savedDatabase := tm.createDatabaseNamed(t, "Cluster",
					fromPhysicalSettings(t, newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)))
				containers.SetSlotWalKeepSize(t, server, "-1")

				// The subtests run in order on one saved database, so the later ones also show that the
				// earlier refusals left it unchanged.
				t.Run("fails a viewer's test with a message naming the setting", func(t *testing.T) {
					viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)

					response, err := viewer.Client.TestDatabaseWithResponse(t.Context(), savedDatabase.Id)

					require.NoError(t, err)
					require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
					assert.False(t, response.JSON200.IsConnected)
					assert.Equal(t, new(apiclient.DatabaseConnectionFailureNOSLOTWALLIMIT), response.JSON200.Reason)
					require.NotNil(t, response.JSON200.Error)
					assert.Contains(t, *response.JSON200.Error, "max_slot_wal_keep_size")
				})

				t.Run("fails a test of changed settings that name the saved database", func(t *testing.T) {
					changedUsername := "slot_limit_user"
					_, err := connectAsAdmin(t, server, "postgres").Exec(t.Context(), fmt.Sprintf(
						`CREATE ROLE %s WITH LOGIN SUPERUSER REPLICATION PASSWORD '%s'`,
						changedUsername, containers.PostgresPassword,
					))
					require.NoError(t, err)
					changedPhysical := getPhysicalSettings(t, savedDatabase)
					changedPhysical.Username = changedUsername

					testResult := testUnsavedSettings(t, tm.owner, newSettingsTarget(tm.workspace.Id, &savedDatabase.Id,
						fromPhysicalSettings(t, changedPhysical)))

					assert.False(t, testResult.IsConnected)
					assert.Equal(t, new(apiclient.DatabaseConnectionFailureNOSLOTWALLIMIT), testResult.Reason)
				})

				t.Run("refuses a rename and keeps the name", func(t *testing.T) {
					update := toUpdate(savedDatabase)
					update.Name = "Renamed"

					response := updateDatabase(t, tm.owner, savedDatabase.Id, update)

					requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
						apiclient.ProblemCodeSlotWalLimitMissing)
					assert.Equal(t, "Cluster", getDatabase(t, tm.owner, savedDatabase.Id).Name)
				})

				t.Run("refuses a switch to wal streaming and keeps the backup type", func(t *testing.T) {
					streamingPhysical := getPhysicalSettings(t, savedDatabase)
					streamingPhysical.BackupType = apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM
					update := toUpdate(savedDatabase)
					update.Settings = fromPhysicalSettings(t, streamingPhysical)

					response := updateDatabase(t, tm.owner, savedDatabase.Id, update)

					requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
						apiclient.ProblemCodeSlotWalLimitMissing)
					assert.Equal(t, apiclient.PhysicalBackupTypeFULL,
						getPhysicalSettings(t, getDatabase(t, tm.owner, savedDatabase.Id)).BackupType)
				})

				t.Run("copies and moves the database without checking the source", func(t *testing.T) {
					copiedDatabase := copyDatabase(t, tm.owner, savedDatabase.Id)
					targetWorkspace := apptest.CreateWorkspace(t, tm.owner, "Target")
					storageID := tm.app.CreateLocalStorage(t, tm.owner, tm.workspace.Id)
					tm.app.InsertPhysicalBackupConfigUsingStorage(t, apptest.StorageUse{
						DatabaseID: copiedDatabase.Id,
						StorageID:  storageID,
					})
					var movedStorage apiclient.DatabaseTransferStorage
					require.NoError(t, movedStorage.FromStorageMovedWithDatabase(apiclient.StorageMovedWithDatabase{
						Type: apiclient.StorageMovedWithDatabaseTypeMOVEWITHDATABASE,
					}))

					response, err := tm.owner.Client.TransferDatabaseWithResponse(t.Context(), copiedDatabase.Id,
						apiclient.DatabaseTransfer{
							TargetWorkspaceId: targetWorkspace.Id,
							Storage:           movedStorage,
							IsMovingNotifiers: false,
							TargetNotifierIds: nil,
						})

					require.NoError(t, err)
					require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
					assert.Equal(t, targetWorkspace.Id, getDatabase(t, tm.owner, copiedDatabase.Id).WorkspaceId)
				})
			})
		})
	}
}

func TestSlotWalLimitOperations(t *testing.T) {
	testplatform.Require(t, "internal/modules/databases")
	t.Parallel()

	for _, image := range []string{"postgres:17", "postgres:19"} {
		t.Run(image, func(t *testing.T) {
			t.Parallel()

			t.Run(
				"lets a member check and set the proposed limit for unsaved settings and records an audit event",
				func(t *testing.T) {
					t.Parallel()
					server := containers.StartPhysicalPostgres(t, image, containers.WithoutSlotWalLimit())
					tm := newTeam(t)
					member := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
					target := newSettingsTarget(tm.workspace.Id, nil,
						fromPhysicalSettings(t, newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)))

					slotWalLimitCheck := checkSlotWalLimit(t, member, target)
					setLimit := setSlotWalLimit(t, member, target)

					assert.False(t, slotWalLimitCheck.IsLimitSet)
					assert.Nil(t, slotWalLimitCheck.LimitBytes)
					assert.Equal(t, int64(10*bytesPerGigabyte), slotWalLimitCheck.ProposedLimitBytes)
					assert.True(t, slotWalLimitCheck.CanSetLimit)
					assert.False(t, slotWalLimitCheck.HasOtherSlots)
					assert.False(t, slotWalLimitCheck.IsOtherSlotAboveProposedLimit)
					assert.False(t, slotWalLimitCheck.IsManagedService)
					assert.Equal(t, slotWalLimitCheck.ProposedLimitBytes, setLimit.LimitBytes)
					assert.Equal(t, []string{"Slot WAL limit set to 10240 MB for a new database"},
						listSlotWalLimitAuditMessages(t, tm))
				},
			)

			t.Run("records an audit event naming a saved database", func(t *testing.T) {
				t.Parallel()
				server := containers.StartPhysicalPostgres(t, image)
				tm := newTeam(t)
				savedDatabase := tm.createDatabaseNamed(t, "prod-db",
					fromPhysicalSettings(t, newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)))
				containers.SetSlotWalKeepSize(t, server, "-1")
				physicalWithoutPassword := getPhysicalSettings(t, savedDatabase)
				physicalWithoutPassword.Password = nil

				setSlotWalLimit(t, tm.owner, newSettingsTarget(tm.workspace.Id, &savedDatabase.Id,
					fromPhysicalSettings(t, physicalWithoutPassword)))

				assert.Equal(t, []string{"Slot WAL limit set to 10240 MB for database: prod-db"},
					listSlotWalLimitAuditMessages(t, tm))
			})

			t.Run("refuses a user without the privilege with 409 and records nothing", func(t *testing.T) {
				t.Parallel()
				server := containers.StartPhysicalPostgres(t, image, containers.WithoutSlotWalLimit())
				tm := newTeam(t)
				replicationOnlyUsername := "replication_only_" + uuid.NewString()[:8]
				_, err := connectAsAdmin(t, server, "postgres").Exec(t.Context(), fmt.Sprintf(
					`CREATE ROLE %s WITH LOGIN REPLICATION PASSWORD '%s'`,
					replicationOnlyUsername, containers.PostgresPassword,
				))
				require.NoError(t, err)
				replicationOnlyPhysical := newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)
				replicationOnlyPhysical.Username = replicationOnlyUsername
				target := newSettingsTarget(tm.workspace.Id, nil, fromPhysicalSettings(t, replicationOnlyPhysical))

				slotWalLimitCheck := checkSlotWalLimit(t, tm.owner, target)
				response, err := tm.owner.Client.SetSlotWalLimitWithResponse(t.Context(), target)

				assert.False(t, slotWalLimitCheck.CanSetLimit)
				require.NoError(t, err)
				requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
					apiclient.ProblemCodeSlotWalLimitNotSettable)
				assert.Empty(t, listSlotWalLimitAuditMessages(t, tm))
			})

			t.Run("returns an existing limit without an audit event", func(t *testing.T) {
				t.Parallel()
				server := containers.StartPhysicalPostgres(t, image)
				tm := newTeam(t)
				target := newSettingsTarget(tm.workspace.Id, nil,
					fromPhysicalSettings(t, newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)))

				setLimit := setSlotWalLimit(t, tm.owner, target)

				assert.Equal(t, int64(10*bytesPerGigabyte), setLimit.LimitBytes)
				assert.Empty(t, listSlotWalLimitAuditMessages(t, tm))
			})
		})
	}

	t.Run("refuses a viewer with 403", func(t *testing.T) {
		t.Parallel()
		recorder := startConnectionRecorder(t)
		tm := newTeam(t)
		viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		target := newSettingsTarget(tm.workspace.Id, nil,
			fromPhysicalSettings(t, newPhysicalSettings(recorder.getEndpoint(), apiclient.PhysicalBackupTypeFULL)))

		checkResponse, err := viewer.Client.CheckSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)
		setResponse, err := viewer.Client.SetSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)

		requireProblem(t, checkResponse.StatusCode(), checkResponse.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		requireProblem(t, setResponse.StatusCode(), setResponse.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		assert.Zero(t, recorder.getAcceptedCount())
	})

	t.Run("refuses a viewer with 403 for settings that name a saved database", func(t *testing.T) {
		t.Parallel()
		server := containers.StartPhysicalPostgres(t, "postgres:17")
		recorder := startConnectionRecorder(t)
		tm := newTeam(t)
		viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		savedDatabase := tm.createDatabaseNamed(t, "Cluster",
			fromPhysicalSettings(t, newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)))
		target := newSettingsTarget(tm.workspace.Id, &savedDatabase.Id,
			fromPhysicalSettings(t, newPhysicalSettings(recorder.getEndpoint(), apiclient.PhysicalBackupTypeFULL)))

		checkResponse, err := viewer.Client.CheckSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)
		setResponse, err := viewer.Client.SetSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)

		requireProblem(t, checkResponse.StatusCode(), checkResponse.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		requireProblem(t, setResponse.StatusCode(), setResponse.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		assert.Zero(t, recorder.getAcceptedCount())
		assert.Empty(t, listSlotWalLimitAuditMessages(t, tm))
	})

	t.Run(
		"refuses a member's saved database at another host without its password and connects nowhere",
		func(t *testing.T) {
			t.Parallel()
			server := containers.StartPhysicalPostgres(t, "postgres:17")
			recorder := startConnectionRecorder(t)
			tm := newTeam(t)
			savedDatabase := tm.createDatabaseNamed(t, "Cluster",
				fromPhysicalSettings(t, newPhysicalSettings(server, apiclient.PhysicalBackupTypeFULL)))
			movedPhysical := newPhysicalSettings(recorder.getEndpoint(), apiclient.PhysicalBackupTypeFULL)
			movedPhysical.Password = nil
			target := newSettingsTarget(tm.workspace.Id, &savedDatabase.Id, fromPhysicalSettings(t, movedPhysical))
			member := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)

			checkResponse, err := member.Client.CheckSlotWalLimitWithResponse(t.Context(), target)
			require.NoError(t, err)
			setResponse, err := member.Client.SetSlotWalLimitWithResponse(t.Context(), target)
			require.NoError(t, err)

			requireInvalidField(t, checkResponse.StatusCode(), checkResponse.Body, "settings.password")
			requireInvalidField(t, setResponse.StatusCode(), setResponse.Body, "settings.password")
			assert.Zero(t, recorder.getAcceptedCount())
			assert.Empty(t, listSlotWalLimitAuditMessages(t, tm))
		},
	)

	t.Run("refuses a SQLite database with 400 without connecting", func(t *testing.T) {
		t.Parallel()
		recorder := startConnectionRecorder(t)
		tm := newTeam(t)
		target := newSettingsTarget(tm.workspace.Id, nil, fromSqliteSettings(t,
			newSqliteSettings(containers.SqliteHost{Endpoint: recorder.getEndpoint(), Container: nil})))

		checkResponse, err := tm.owner.Client.CheckSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)
		setResponse, err := tm.owner.Client.SetSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)

		requireInvalidField(t, checkResponse.StatusCode(), checkResponse.Body, "settings.type")
		requireInvalidField(t, setResponse.StatusCode(), setResponse.Body, "settings.type")
		assert.Zero(t, recorder.getAcceptedCount())
		assert.Empty(t, listSlotWalLimitAuditMessages(t, tm))
	})

	t.Run("answers 400 database_connection_failed for an unreachable source", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		target := newSettingsTarget(tm.workspace.Id, nil, fromPhysicalSettings(
			t,
			newPhysicalSettings(
				containers.Endpoint{Host: "127.0.0.1", Port: closedPort(t)},
				apiclient.PhysicalBackupTypeFULL,
			),
		))

		checkResponse, err := tm.owner.Client.CheckSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)
		setResponse, err := tm.owner.Client.SetSlotWalLimitWithResponse(t.Context(), target)
		require.NoError(t, err)

		requireProblem(t, checkResponse.StatusCode(), checkResponse.Body, http.StatusBadRequest,
			apiclient.ProblemCodeDatabaseConnectionFailed)
		requireProblem(t, setResponse.StatusCode(), setResponse.Body, http.StatusBadRequest,
			apiclient.ProblemCodeDatabaseConnectionFailed)
		assert.Empty(t, listSlotWalLimitAuditMessages(t, tm))
	})
}

const bytesPerGigabyte = 1024 * 1024 * 1024

func checkSlotWalLimit(
	t *testing.T,
	session apptest.Session,
	target apiclient.DatabaseSettingsTarget,
) apiclient.SlotWalLimitCheck {
	t.Helper()

	response, err := session.Client.CheckSlotWalLimitWithResponse(t.Context(), target)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return *response.JSON200
}

func setSlotWalLimit(
	t *testing.T,
	session apptest.Session,
	target apiclient.DatabaseSettingsTarget,
) apiclient.SlotWalLimit {
	t.Helper()

	response, err := session.Client.SetSlotWalLimitWithResponse(t.Context(), target)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))

	return *response.JSON201
}

func listSlotWalLimitAuditMessages(t *testing.T, tm team) []string {
	t.Helper()

	auditEvents := apptest.ListAllAuditEvents(t, tm.owner, apiclient.ListAuditEventsParams{
		WorkspaceId:  &tm.workspace.Id,
		AuthorUserId: nil,
		Limit:        nil,
		After:        nil,
	})

	slotWalLimitMessages := []string{}
	for _, auditEvent := range auditEvents {
		if strings.HasPrefix(auditEvent.Message, "Slot WAL limit") {
			slotWalLimitMessages = append(slotWalLimitMessages, auditEvent.Message)
		}
	}

	return slotWalLimitMessages
}

func closedPort(t *testing.T) int {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	listenerAddress, isTCPAddress := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddress)
	require.NoError(t, listener.Close())

	return listenerAddress.Port
}
