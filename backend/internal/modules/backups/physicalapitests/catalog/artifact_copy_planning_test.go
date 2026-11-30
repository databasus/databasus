package catalog_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalArtifactCopyPlanning(t *testing.T) {
	t.Parallel()

	t.Run(
		"plans a pending copy in the second storage after a full, an incremental, a wal segment and a history file publish into the first",
		func(t *testing.T) {
			t.Parallel()

			_, standby := containers.StartPhysicalPrimaryWithStandby(t, "postgres:17")
			source := openPlanningSource(t, standby)
			promoteToSecondTimeline(t, source)

			team := newCopyPlanningTeam(t, copyPlanningTeamSpec{
				Source: standby, BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM,
				Options: []apptest.Option{apptest.WithPhysicalBackupLoops()},
			})
			firstStorageID := team.App.CreateLocalStorage(t, team.Owner, team.WorkspaceID)
			secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.WorkspaceID)
			team.saveStorages(
				t,
				storageListSave{StorageIDs: []uuid.UUID{firstStorageID, secondStorageID}, IsWalStream: true},
			)

			full := team.waitForCompletedBackup(t, "FULL")
			team.waitForHistoryFile(t)

			_, err := source.Exec(t.Context(), "CREATE TABLE copy_planning_activity AS SELECT generate_series(1, 1000)")
			require.NoError(t, err)
			_, err = source.Exec(t.Context(), "SELECT pg_switch_wal()")
			require.NoError(t, err)
			team.waitForCommittedSegment(t)

			team.startBackup(t, "INCREMENTAL")
			incremental := team.waitForCompletedBackup(t, "INCREMENTAL")

			plannedCopies := map[uuid.UUID]string{firstStorageID: "STORED", secondStorageID: "PENDING"}
			assert.Equal(t, plannedCopies, team.getCopyStatuses(t, backupCopiesOf(full.ID)))
			assert.Equal(t, plannedCopies, team.getCopyStatuses(t, backupCopiesOf(incremental.ID)))

			for _, segmentID := range team.listCommittedSegmentIDs(t) {
				assert.Equal(t, plannedCopies, team.getCopyStatuses(t, artifactCopies{
					Table:          "backups_physical_wal_segment_copies",
					ArtifactColumn: "wal_segment_id",
					ArtifactID:     segmentID,
				}))
			}

			for _, historyFileID := range team.listHistoryFileIDs(t) {
				assert.Equal(t, plannedCopies, team.getCopyStatuses(t, artifactCopies{
					Table:          "backups_physical_wal_history_file_copies",
					ArtifactColumn: "wal_history_file_id",
					ArtifactID:     historyFileID,
				}))
			}
		},
	)

	t.Run(
		"leaves no copy and queues the files for deletion when a full fails to write into the first storage",
		func(t *testing.T) {
			t.Parallel()

			team := newCopyPlanningTeam(t, copyPlanningTeamSpec{
				Source:     containers.StartPhysicalPostgres(t, "postgres:17"),
				BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTAL,
				Options:    nil,
			})
			deniedStorageID := team.createDenyingStorage(t)
			secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.WorkspaceID)
			team.saveStorages(
				t,
				storageListSave{StorageIDs: []uuid.UUID{deniedStorageID, secondStorageID}, IsWalStream: false},
			)

			team.startBackup(t, "FULL")
			team.App.RunJobPass(t, "backups_physical_scheduler")
			failedFull := team.waitForTerminalBackup(t, "FULL")
			team.App.WaitForBackupRuns(t)

			require.Equal(t, "ERROR", failedFull.Status)
			assert.Empty(t, team.getCopyStatuses(t, backupCopiesOf(failedFull.ID)))

			var queuedFileCount int64
			team.App.QuerySQL(t, &queuedFileCount, `SELECT count(*) FROM storages_pending_file_deletions
			WHERE storage_id = ? AND file_name LIKE ? AND generation > 0`,
				deniedStorageID, "%"+failedFull.ID.String()+"%")
			assert.Positive(t, queuedFileCount)
		},
	)
}

type copyPlanningTeam struct {
	App         *apptest.App
	Owner       apptest.Session
	WorkspaceID uuid.UUID
	DatabaseID  uuid.UUID
}

type copyPlanningTeamSpec struct {
	Source     containers.Endpoint
	BackupType apiclient.PhysicalBackupType
	Options    []apptest.Option
}

func newCopyPlanningTeam(t *testing.T, spec copyPlanningTeamSpec) *copyPlanningTeam {
	t.Helper()
	testApp := apptest.New(t, spec.Options...)
	owner := testApp.CreateAdmin(t)
	workspace := apptest.CreateWorkspace(t, owner, "Physical copy planning")

	var settings apiclient.DatabaseSettings
	require.NoError(t, settings.FromPostgresqlPhysicalSettings(apiclient.PostgresqlPhysicalSettings{
		Type:       apiclient.PostgresqlPhysicalSettingsTypePOSTGRESPHYSICAL,
		Host:       spec.Source.Host,
		Port:       spec.Source.Port,
		Username:   "testuser",
		Password:   new("testpassword"),
		SslMode:    apiclient.PostgresqlSslModeDisable,
		SshTunnel:  apiclient.SshTunnelSettings{IsEnabled: false},
		BackupType: spec.BackupType,
	}))
	database := apptest.CreateDatabase(t, owner, workspace.Id, settings)

	return &copyPlanningTeam{App: testApp, Owner: owner, WorkspaceID: workspace.Id, DatabaseID: database.Id}
}

func (team *copyPlanningTeam) createDenyingStorage(t *testing.T) uuid.UUID {
	t.Helper()
	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromS3StorageSettings(apiclient.S3StorageSettings{
		Type:        apiclient.S3StorageSettingsTypeS3,
		S3Bucket:    "backups",
		S3Region:    new("us-east-1"),
		S3Endpoint:  new(apptest.StartDenyingS3(t)),
		S3AccessKey: new("test-access"),
		S3SecretKey: new("test-secret"),
	}))

	response, err := team.Owner.Client.CreateStorageWithResponse(t.Context(), apiclient.StorageCreate{
		Name: "Denying S3", WorkspaceId: team.WorkspaceID, Settings: settings,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), "%s", response.Body)

	return response.JSON201.Id
}

type storageListSave struct {
	StorageIDs  []uuid.UUID
	IsWalStream bool
}

// saveStorages turns backups on with schedules that never come due, so only the first full and the
// backups the test starts run.
func (team *copyPlanningTeam) saveStorages(t *testing.T, save storageListSave) {
	t.Helper()
	var walLagThresholdBytes int64
	if save.IsWalStream {
		walLagThresholdBytes = 64 * 1024 * 1024
	}

	expression := "0 0 1 1 *"
	schedule := apiclient.Schedule{Type: apiclient.ScheduleTypeCRON, CronExpression: &expression}
	var settings apiclient.BackupSettings
	require.NoError(t, settings.FromPhysicalBackupSettings(apiclient.PhysicalBackupSettings{
		Type:                      apiclient.PhysicalBackupSettingsTypePHYSICAL,
		FullBackupSchedule:        schedule,
		IncrementalBackupSchedule: &schedule,
		Retention: apiclient.PhysicalRetention{
			Policy:      apiclient.PhysicalRetentionPolicyCHAINS,
			ChainsCount: 50,
		},
		WalLagThresholdBytes: walLagThresholdBytes,
		NotificationTriggers: []apiclient.NotificationTrigger{},
	}))

	response, err := team.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), team.DatabaseID,
		apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(save.StorageIDs...),
			Encryption:       apiclient.BackupEncryptionNONE,
			Settings:         settings,
		})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}

func (team *copyPlanningTeam) startBackup(t *testing.T, kind string) {
	t.Helper()
	status, body := team.App.CallPhysicalAPI(t, team.Owner, apptest.PhysicalStartRequest(team.DatabaseID, kind))
	require.Equal(t, http.StatusAccepted, status, "%s", body)
}

type plannedBackupRow struct {
	ID     uuid.UUID `json:"id"`
	Type   string    `json:"type"`
	Status string    `json:"status"`
}

func (team *copyPlanningTeam) listBackups(t *testing.T) []plannedBackupRow {
	t.Helper()
	status, body := team.App.CallPhysicalAPI(t, team.Owner, apptest.PhysicalListRequest(team.DatabaseID, "?limit=1000"))
	require.Equal(t, http.StatusOK, status, "%s", body)

	var page struct {
		Items []plannedBackupRow `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &page))

	return page.Items
}

func (team *copyPlanningTeam) waitForTerminalBackup(t *testing.T, backupType string) plannedBackupRow {
	t.Helper()
	var terminalBackup plannedBackupRow
	testwait.Until(t, "a "+backupType+" backup ends", func(context.Context) error {
		for _, backup := range team.listBackups(t) {
			if backup.Type == backupType && backup.Status != "IN_PROGRESS" {
				terminalBackup = backup
				return nil
			}
		}

		return fmt.Errorf("no %s backup has ended", backupType)
	})

	return terminalBackup
}

func (team *copyPlanningTeam) waitForCompletedBackup(t *testing.T, backupType string) plannedBackupRow {
	t.Helper()
	terminalBackup := team.waitForTerminalBackup(t, backupType)
	require.Equal(t, "COMPLETED", terminalBackup.Status, "the %s backup must complete", backupType)

	return terminalBackup
}

func (team *copyPlanningTeam) waitForHistoryFile(t *testing.T) {
	t.Helper()
	testwait.Until(t, "the history of the second timeline publishes", func(context.Context) error {
		if len(team.listHistoryFileIDs(t)) == 0 {
			return fmt.Errorf("no history file is published")
		}

		return nil
	})
}

func (team *copyPlanningTeam) waitForCommittedSegment(t *testing.T) {
	t.Helper()
	testwait.Until(t, "a wal segment commits", func(context.Context) error {
		if len(team.listCommittedSegmentIDs(t)) == 0 {
			return fmt.Errorf("no wal segment is committed")
		}

		return nil
	})
}

func (team *copyPlanningTeam) listCommittedSegmentIDs(t *testing.T) []uuid.UUID {
	t.Helper()
	var segmentIDs []uuid.UUID
	team.App.QuerySQL(t, &segmentIDs,
		"SELECT id FROM backups_physical_wal_segments WHERE database_id = ? AND committed_at IS NOT NULL",
		team.DatabaseID)

	return segmentIDs
}

func (team *copyPlanningTeam) listHistoryFileIDs(t *testing.T) []uuid.UUID {
	t.Helper()
	var historyFileIDs []uuid.UUID
	team.App.QuerySQL(t, &historyFileIDs,
		"SELECT id FROM backups_physical_wal_history_files WHERE database_id = ?", team.DatabaseID)

	return historyFileIDs
}

type artifactCopies struct {
	Table          string
	ArtifactColumn string
	ArtifactID     uuid.UUID
}

func backupCopiesOf(backupID uuid.UUID) artifactCopies {
	return artifactCopies{Table: "backups_physical_copies", ArtifactColumn: "backup_id", ArtifactID: backupID}
}

func walCopiesOf(segmentID uuid.UUID) artifactCopies {
	return artifactCopies{
		Table: "backups_physical_wal_segment_copies", ArtifactColumn: "wal_segment_id", ArtifactID: segmentID,
	}
}

func historyCopiesOf(historyID uuid.UUID) artifactCopies {
	return artifactCopies{
		Table: "backups_physical_wal_history_file_copies", ArtifactColumn: "wal_history_file_id", ArtifactID: historyID,
	}
}

// getCopyStatuses maps each copy's storage to its status and fails the test when a copy is not
// attributed to its storage's row of the config's list, because the worker and the fence find a copy
// by that row.
func (team *copyPlanningTeam) getCopyStatuses(t *testing.T, copies artifactCopies) map[uuid.UUID]string {
	t.Helper()
	var copyRows []struct {
		StorageID uuid.UUID
		Status    string
		IsListed  bool
	}
	team.App.QuerySQL(t, &copyRows, `SELECT artifact_copy.storage_id, artifact_copy.status,
			EXISTS (SELECT 1 FROM backups_config_storages
				WHERE backups_config_storages.id = artifact_copy.config_storage_id
					AND backups_config_storages.database_id = ?
					AND backups_config_storages.storage_id = artifact_copy.storage_id) AS is_listed
		FROM `+copies.Table+` AS artifact_copy WHERE artifact_copy.`+copies.ArtifactColumn+` = ?`,
		team.DatabaseID, copies.ArtifactID)

	statuses := make(map[uuid.UUID]string, len(copyRows))
	for _, copyRow := range copyRows {
		require.True(t, copyRow.IsListed, "the copy in %s must belong to its row of the list", copyRow.StorageID)
		statuses[copyRow.StorageID] = copyRow.Status
	}

	return statuses
}

func openPlanningSource(t *testing.T, endpoint containers.Endpoint) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), fmt.Sprintf(
		"postgres://testuser:testpassword@%s:%d/postgres?sslmode=disable", endpoint.Host, endpoint.Port,
	))
	require.NoError(t, err)
	t.Cleanup(func() { _ = connection.Close(context.WithoutCancel(t.Context())) })

	return connection
}

func promoteToSecondTimeline(t *testing.T, source *pgx.Conn) {
	t.Helper()
	var isPromoted bool
	require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_promote(wait => true, wait_seconds => 60)").
		Scan(&isPromoted))
	require.True(t, isPromoted)
}
