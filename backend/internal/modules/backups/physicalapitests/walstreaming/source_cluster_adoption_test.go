package walstreaming_test

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalSourceClusterAdoption(t *testing.T) {
	t.Parallel()

	t.Run("streams WAL from the 18 cluster, archives queued 17 WAL into the 17 cluster and announces the "+
		"adoption after a switch from 17 to 18", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t, "postgres:17")
		upgraded := containers.StartPhysicalPostgres(t, "postgres:18")
		firstSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)
		originalSource := openIdentitySource(t, team.Original)
		rotateWal(t, originalSource)
		team.waitForWal(t, 1)

		heldWal := team.Storage.HoldUploads(t, team.Owner, team.Database.Id.String()+"-WAL-")
		rotateWal(t, originalSource)
		generateWal(t, originalSource, 16*1024*1024)
		rotateWal(t, originalSource)
		team.waitForQueuedWal(t, 2)
		walArchivedBeforeSwitch := team.listCommittedWalFilenames(t, firstSourceClusterID)

		heldFull := team.Proxy.HoldCommand("BASE_BACKUP")
		team.switchTo(t, upgraded)
		team.waitForAdoption(t, apiclient.PostgresqlVersionN18)
		queuedWalFilenames := team.waitForQueuedWal(t, 2)
		heldWal.Release()

		team.waitForWalArchivedInto(t, firstSourceClusterID, queuedWalFilenames)
		team.waitForHeldCommand(t, heldFull)
		latestRestore := team.downloadLatestRestore(t)

		assert.Equal(t, apiclient.PostgresqlVersionN17, latestRestore.PostgresqlVersion)
		for _, walFilename := range queuedWalFilenames {
			assert.Contains(t, latestRestore.EntryNames, "wal/"+walFilename+".zst")
		}

		team.makeBackupsDue(t)
		team.App.RunJobPass(t, "backups_physical_scheduler")
		close(heldFull.Release)
		waitForCompletedFullBackups(t, team.walTeam, 2)
		team.waitForReceiver(t)
		currentSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)
		team.waitForCommittedWalIn(t, currentSourceClusterID, openIdentitySource(t, upgraded))
		team.App.RunJobPass(t, "backups_physical_scheduler")

		assert.ElementsMatch(t, append(walArchivedBeforeSwitch, queuedWalFilenames...),
			team.listCommittedWalFilenames(t, firstSourceClusterID), "no WAL of the 18 cluster enters the 17 one")

		assert.Equal(t, []sourceClusterRow{
			{ID: firstSourceClusterID, PostgresqlVersion: "17", IsClosed: true},
			{ID: currentSourceClusterID, PostgresqlVersion: "18", IsClosed: false},
		}, team.listSourceClusters(t))
		assert.Equal(t, []uuid.UUID{firstSourceClusterID, currentSourceClusterID},
			team.listCompletedFullSourceClusters(t))
		for _, backup := range team.listBackups(t) {
			assert.NotEqual(t, "INCREMENTAL", backup.Type, "no incremental continues the 17 chain")
		}
		team.requireNoIdentityRefusal(t)

		team.App.WaitForNotificationDeliveries(t)
		adoptionMessages := team.Inbox.getMessagesContaining("moved to a new PostgreSQL")
		require.Len(t, adoptionMessages, 1)
		assert.Contains(t, adoptionMessages[0], team.Database.Name)
		assert.Contains(t, adoptionMessages[0], "PostgreSQL 17")
		assert.Contains(t, adoptionMessages[0], "PostgreSQL 18")
		assert.Empty(t, team.Inbox.getMessagesContaining("WAL streaming stopped"))
		for _, message := range team.Inbox.getMessages() {
			assert.NotContains(t, message, "testpassword")
		}

		auditEvents := apptest.ListAllAuditEvents(t, team.Owner,
			apiclient.ListAuditEventsParams{WorkspaceId: &team.Workspace.Id})
		adoptionMessage := fmt.Sprintf("Database %q moved to a new PostgreSQL 18 cluster from PostgreSQL 17",
			team.Database.Name)
		var adoptionEvents []apiclient.AuditEvent
		for _, auditEvent := range auditEvents {
			assert.NotContains(t, auditEvent.Message, "testpassword")
			if strings.Contains(auditEvent.Message, adoptionMessage) {
				adoptionEvents = append(adoptionEvents, auditEvent)
			}
		}
		require.Len(t, adoptionEvents, 1)
		assert.Nil(t, adoptionEvents[0].Author)

		saveResponse := team.saveDatabase(t)

		require.Equal(t, http.StatusOK, saveResponse.StatusCode(), "%s", saveResponse.Body)
		assert.Equal(t, apiclient.PostgresqlVersionN18, team.getSavedVersion(t))
	})

	t.Run("streams WAL from the 17 cluster and completes its full after a switch from 18 to 17",
		func(t *testing.T) {
			t.Parallel()

			team := newClusterSwitchTeam(t, "postgres:18")
			downgraded := containers.StartPhysicalPostgres(t, "postgres:17")
			firstSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)

			team.switchTo(t, downgraded)
			team.waitForAdoption(t, apiclient.PostgresqlVersionN17)
			team.waitForReceiver(t)
			currentSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)
			team.waitForCommittedWalIn(t, currentSourceClusterID, openIdentitySource(t, downgraded))
			waitForCompletedFullBackups(t, team.walTeam, 2)

			assert.Equal(t, []sourceClusterRow{
				{ID: firstSourceClusterID, PostgresqlVersion: "18", IsClosed: true},
				{ID: currentSourceClusterID, PostgresqlVersion: "17", IsClosed: false},
			}, team.listSourceClusters(t))
			assert.Equal(t, []uuid.UUID{firstSourceClusterID, currentSourceClusterID},
				team.listCompletedFullSourceClusters(t))
			team.requireNoIdentityRefusal(t)
		})

	t.Run("keeps SYSTEM_IDENTIFIER_MISMATCH, pauses scheduling and keeps the source cluster "+
		"after a switch to another 17 server", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t, "postgres:17")
		foreign := containers.StartPhysicalPostgres(t, "postgres:17")
		sourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)

		team.switchTo(t, foreign)
		team.waitForIdentityRefusal(t)
		team.call(t, apptest.PhysicalStartRequest(team.Database.Id, "FULL"), http.StatusAccepted, nil)
		team.App.RunJobPass(t, "backups_physical_request_scheduler")
		team.waitForBackupWithReason(t, "SYSTEM_IDENTIFIER_MISMATCH")
		backupCountBeforeSchedule := len(team.listBackups(t))
		team.makeBackupsDue(t)
		team.App.RunJobPass(t, "backups_physical_scheduler")

		assert.Len(t, team.listBackups(t), backupCountBeforeSchedule, "scheduling pauses on the mismatch")
		assert.Equal(t, []sourceClusterRow{{ID: sourceClusterID, PostgresqlVersion: "17", IsClosed: false}},
			team.listSourceClusters(t))
		assert.Equal(t, apiclient.PostgresqlVersionN17, team.getSavedVersion(t))
		team.requirePersistedIdentityRefusal(t)
	})

	t.Run("refuses a 16 server naming the supported range, then adopts an 18 server and clears the mismatch "+
		"after a switch from 16 to 18", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t, "postgres:17")
		unsupported := containers.StartPhysicalPostgres(t, "postgres:16")
		upgraded := containers.StartPhysicalPostgres(t, "postgres:18")
		firstSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)

		team.switchTo(t, unsupported)
		team.waitForIdentityRefusal(t)
		refusalMessage := team.waitForMessageContaining(t, "WAL streaming stopped")

		assert.Contains(t, refusalMessage, "SYSTEM_IDENTIFIER_MISMATCH")
		assert.Contains(t, refusalMessage, fmt.Sprintf(
			"the connected cluster runs PostgreSQL 16, and physical backups support %s",
			pgshared.GetPhysicalBackupVersionRange(),
		))
		assert.NotContains(t, refusalMessage, "testpassword")
		assert.Equal(t, apiclient.PostgresqlVersionN17, team.getSavedVersion(t))
		assert.Equal(t, []sourceClusterRow{{ID: firstSourceClusterID, PostgresqlVersion: "17", IsClosed: false}},
			team.listSourceClusters(t))

		team.switchTo(t, upgraded)
		team.waitForAdoption(t, apiclient.PostgresqlVersionN18)
		team.waitForReceiver(t)
		testwait.Until(t, "the WAL statistics drop the identity mismatch", func(context.Context) error {
			for _, reason := range team.statistics(t).Health.Reasons {
				if reason.Code == "SYSTEM_IDENTIFIER_MISMATCH" {
					return errIdentityMismatchReported
				}
			}

			return nil
		})
		currentSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)
		team.waitForCommittedWalIn(t, currentSourceClusterID, openIdentitySource(t, upgraded))

		assert.Equal(t, []sourceClusterRow{
			{ID: firstSourceClusterID, PostgresqlVersion: "17", IsClosed: true},
			{ID: currentSourceClusterID, PostgresqlVersion: "18", IsClosed: false},
		}, team.listSourceClusters(t))
		team.requireNoIdentityRefusal(t)
	})

	t.Run("streams WAL into the 18 cluster without a mismatch when another identity check adopted it first",
		func(t *testing.T) {
			t.Parallel()

			team := newClusterSwitchTeam(t, "postgres:17")
			upgraded := containers.StartPhysicalPostgres(t, "postgres:18")
			upgradedSource := openIdentitySource(t, upgraded)
			firstSourceClusterID := team.App.GetCurrentPhysicalSourceClusterID(t, team.Database.Id)
			var upgradedSystemIdentifier string
			require.NoError(t, upgradedSource.QueryRow(t.Context(),
				"SELECT system_identifier::text FROM pg_control_system()").Scan(&upgradedSystemIdentifier))

			adoptedSourceClusterID := team.adoptBehindStreamer(t, upgradedSystemIdentifier)
			team.switchTo(t, upgraded)
			team.waitForCommittedWalIn(t, adoptedSourceClusterID, upgradedSource)

			assert.Equal(t, []sourceClusterRow{
				{ID: firstSourceClusterID, PostgresqlVersion: "17", IsClosed: true},
				{ID: adoptedSourceClusterID, PostgresqlVersion: "18", IsClosed: false},
			}, team.listSourceClusters(t))
			assert.Equal(t, apiclient.PostgresqlVersionN18, team.getSavedVersion(t))
			team.requireNoIdentityRefusal(t)
			team.App.WaitForNotificationDeliveries(t)
			assert.Empty(t, team.Inbox.getMessagesContaining("WAL streaming stopped"))
		})
}

var errIdentityMismatchReported = errors.New("the WAL statistics report SYSTEM_IDENTIFIER_MISMATCH")

// clusterSwitchTeam streams WAL through a proxy, so a test can move the database's address from the
// original server to another cluster without changing the database's settings.
type clusterSwitchTeam struct {
	*walTeam

	Original containers.Endpoint
	Proxy    *containers.PostgresProxy
	Storage  apptest.StorageNamespace
	Inbox    *webhookInbox
}

// newClusterSwitchTeam returns once WAL streams from the original server and its first full backup
// completed, with chain failures notified to a webhook.
func newClusterSwitchTeam(t *testing.T, image string) *clusterSwitchTeam {
	t.Helper()
	original := containers.StartPhysicalPostgres(t, image)
	proxy := containers.StartPostgresProxy(t, original)
	team := newWalTeam(t, walTeamSpec{SourceEndpoint: &proxy.Endpoint})
	storage := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
	team.StorageID = storage.StorageID
	inbox := &webhookInbox{}
	team.attachWebhook(t, inbox)
	team.setNotifications(t, apiclient.NotificationTriggerCHAINBROKEN)

	team.waitForReceiver(t)
	waitForCompletedFullBackups(t, team, 1)

	return &clusterSwitchTeam{walTeam: team, Original: original, Proxy: proxy, Storage: storage, Inbox: inbox}
}

func (team *clusterSwitchTeam) switchTo(t *testing.T, destination containers.Endpoint) {
	t.Helper()
	team.Proxy.Route(containers.PostgresProxyRoute{SQLDestination: destination, ReplicationDestination: destination})
	team.Proxy.CutConnections()
	team.App.RunJobPass(t, "backups_physical_wal_stream_manager")
}

// waitForAdoption runs passes of the WAL stream manager, because a streamer that failed on an
// unsupported cluster before is only restarted by the next pass.
func (team *clusterSwitchTeam) waitForAdoption(t *testing.T, version apiclient.PostgresqlVersion) {
	t.Helper()
	testwait.Until(t, "the database moves to the new source cluster", func(ctx context.Context) error {
		if err := team.App.RunJobPassWithContext(ctx, "backups_physical_wal_stream_manager"); err != nil {
			return err
		}

		if savedVersion := team.getSavedVersion(t); savedVersion != version {
			return fmt.Errorf("the database shows PostgreSQL %s", savedVersion)
		}

		return nil
	})

	currentSourceCluster := team.listSourceClusters(t)
	require.Equal(t, string(version), currentSourceCluster[len(currentSourceCluster)-1].PostgresqlVersion)
}

func (team *clusterSwitchTeam) getSavedVersion(t *testing.T) apiclient.PostgresqlVersion {
	t.Helper()
	response, err := team.Owner.Client.GetDatabaseWithResponse(t.Context(), team.Database.Id)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, "%s", response.Body)
	settings, err := response.JSON200.Settings.AsPostgresqlPhysicalSettings()
	require.NoError(t, err)
	require.NotNil(t, settings.Version)

	return *settings.Version
}

func (team *clusterSwitchTeam) saveDatabase(t *testing.T) *apiclient.UpdateDatabaseResponse {
	t.Helper()
	database, err := team.Owner.Client.GetDatabaseWithResponse(t.Context(), team.Database.Id)
	require.NoError(t, err)
	require.NotNil(t, database.JSON200, "%s", database.Body)
	physicalSettings, err := database.JSON200.Settings.AsPostgresqlPhysicalSettings()
	require.NoError(t, err)
	physicalSettings.Password = new("testpassword")
	var settings apiclient.DatabaseSettings
	require.NoError(t, settings.FromPostgresqlPhysicalSettings(physicalSettings))

	response, err := team.Owner.Client.UpdateDatabaseWithResponse(t.Context(), team.Database.Id,
		apiclient.DatabaseUpdate{
			Name:        database.JSON200.Name,
			NotifierIds: database.JSON200.NotifierIds,
			Settings:    settings,
		})
	require.NoError(t, err)

	return response
}

type sourceClusterRow struct {
	ID                uuid.UUID `gorm:"column:id"`
	PostgresqlVersion string    `gorm:"column:postgresql_version"`
	IsClosed          bool      `gorm:"column:is_closed"`
}

// listSourceClusters reads the source clusters, which no HTTP operation returns.
func (team *clusterSwitchTeam) listSourceClusters(t *testing.T) []sourceClusterRow {
	t.Helper()
	var sourceClusters []sourceClusterRow
	team.App.QuerySQL(t, &sourceClusters, `SELECT id, postgresql_version, closed_at IS NOT NULL AS is_closed
		FROM backups_physical_source_clusters WHERE database_id = ? ORDER BY adopted_at`, team.Database.Id)

	return sourceClusters
}

func (team *clusterSwitchTeam) listCompletedFullSourceClusters(t *testing.T) []uuid.UUID {
	t.Helper()
	var sourceClusterIDs []uuid.UUID
	team.App.QuerySQL(t, &sourceClusterIDs, `SELECT source_cluster_id FROM backups_physical
		WHERE database_id = ? AND kind = 'FULL' AND status = 'COMPLETED' ORDER BY completed_at`, team.Database.Id)

	return sourceClusterIDs
}

// waitForQueuedWal returns the WAL file names of the completed segments that wait in the local queue.
func (team *clusterSwitchTeam) waitForQueuedWal(t *testing.T, minimum int) []string {
	t.Helper()
	queueRoot := team.App.GetWalQueueFilePath(team.Database.Id, "")
	var queuedWalFilenames []string

	testwait.Until(t, "completed segments wait in the local queue", func(context.Context) error {
		queuedWalFilenames = queuedWalFilenames[:0]
		for queuedPath := range readIdentityQueue(t, queueRoot) {
			queuedWalFilenames = append(queuedWalFilenames, filepath.Base(queuedPath))
		}

		if len(queuedWalFilenames) < minimum {
			return fmt.Errorf("%d of %d completed segments are queued", len(queuedWalFilenames), minimum)
		}

		return nil
	})

	slices.Sort(queuedWalFilenames)

	return queuedWalFilenames
}

func (team *clusterSwitchTeam) waitForWalArchivedInto(
	t *testing.T,
	sourceClusterID uuid.UUID,
	walFilenames []string,
) {
	t.Helper()
	testwait.Until(t, "the queued segments are archived into their source cluster", func(context.Context) error {
		var archivedWalFilenames []string
		team.App.QuerySQL(t, &archivedWalFilenames, `SELECT wal_filename FROM backups_physical_wal_segments
			WHERE database_id = ? AND source_cluster_id = ? AND wal_filename IN ? AND committed_at IS NOT NULL`,
			team.Database.Id, sourceClusterID, walFilenames)

		if len(archivedWalFilenames) < len(walFilenames) {
			return fmt.Errorf("%d of %d queued segments archived", len(archivedWalFilenames), len(walFilenames))
		}

		return nil
	})
}

// adoptBehindStreamer makes the 18 cluster current as a winning identity check would, while the
// running streamer still expects the 17 one. No HTTP operation can adopt a cluster.
func (team *clusterSwitchTeam) adoptBehindStreamer(t *testing.T, systemIdentifier string) uuid.UUID {
	t.Helper()
	adoptedSourceClusterID := team.App.AdoptPhysicalSourceCluster(t, apptest.PhysicalSourceClusterSeed{
		DatabaseID: team.Database.Id, SystemIdentifier: &systemIdentifier, PostgresqlVersion: "18",
	})
	team.App.ExecuteSQL(t, `UPDATE databases_postgresql_physical
		SET system_identifier = ?, version = '18', wal_segment_size_bytes = 16777216
		WHERE database_id = ?`, systemIdentifier, team.Database.Id)

	return adoptedSourceClusterID
}

func (team *clusterSwitchTeam) listCommittedWalFilenames(t *testing.T, sourceClusterID uuid.UUID) []string {
	t.Helper()
	var walFilenames []string
	team.App.QuerySQL(t, &walFilenames, `SELECT wal_filename FROM backups_physical_wal_segments
		WHERE source_cluster_id = ? AND committed_at IS NOT NULL`, sourceClusterID)

	return walFilenames
}

// waitForCommittedWalIn switches the source's WAL on every check, because the receiver of the
// source cluster may start after the first switch.
func (team *clusterSwitchTeam) waitForCommittedWalIn(t *testing.T, sourceClusterID uuid.UUID, source *pgx.Conn) {
	t.Helper()
	testwait.Until(t, "WAL of the source cluster is archived", func(context.Context) error {
		rotateWal(t, source)

		var segmentCount int
		team.App.QuerySQL(t, &segmentCount, `SELECT count(*) FROM backups_physical_wal_segments
			WHERE source_cluster_id = ? AND committed_at IS NOT NULL`, sourceClusterID)

		if segmentCount == 0 {
			return fmt.Errorf("no WAL of source cluster %s is archived", sourceClusterID)
		}

		return nil
	})
}

func (team *clusterSwitchTeam) waitForHeldCommand(t *testing.T, barrier *containers.PostgresProxyCommandBarrier) {
	t.Helper()
	testwait.Until(t, "the source receives "+barrier.Prefix, func(context.Context) error {
		select {
		case <-barrier.Reached:
			return nil
		default:
			return fmt.Errorf("%s has not been sent", barrier.Prefix)
		}
	})
}

func (team *clusterSwitchTeam) waitForBackupWithReason(t *testing.T, errorReason string) {
	t.Helper()
	testwait.Until(t, "a backup ends with "+errorReason, func(context.Context) error {
		var backupCount int
		team.App.QuerySQL(t, &backupCount, `SELECT count(*) FROM backups_physical
			WHERE database_id = ? AND status = 'CHAIN_BROKEN' AND error_reason = ?`, team.Database.Id, errorReason)

		if backupCount == 0 {
			return fmt.Errorf("no backup ended with %s", errorReason)
		}

		return nil
	})
}

// makeBackupsDue moves the completed backups two days back, a state no HTTP operation can prepare
// while live jobs use the system clock.
func (team *clusterSwitchTeam) makeBackupsDue(t *testing.T) {
	t.Helper()
	team.App.ExecuteSQL(t, `UPDATE backups_physical
		SET created_at = created_at - interval '48 hours', completed_at = completed_at - interval '48 hours'
		WHERE database_id = ? AND status = 'COMPLETED'`, team.Database.Id)
}

type latestRestore struct {
	PostgresqlVersion apiclient.PostgresqlVersion
	EntryNames        []string
}

func (team *clusterSwitchTeam) downloadLatestRestore(t *testing.T) latestRestore {
	t.Helper()
	var token apiclient.PhysicalRestoreToken
	team.call(t, apptest.PhysicalPitrTokenRequest(team.Database.Id, nil), http.StatusCreated, &token)

	response := team.App.OpenPhysicalAPI(t, apptest.Session{}, apptest.PhysicalDownloadRequest(token.Token))
	defer func() { _ = response.Body.Close() }()
	require.Equal(t, http.StatusOK, response.StatusCode)

	var entryNames []string
	archive := tar.NewReader(response.Body)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}

		require.NoError(t, err)
		entryNames = append(entryNames, header.Name)
	}

	return latestRestore{PostgresqlVersion: token.PostgresqlVersion, EntryNames: entryNames}
}

func (team *clusterSwitchTeam) requireNoIdentityRefusal(t *testing.T) {
	t.Helper()
	for _, reason := range team.statistics(t).Health.Reasons {
		require.NotEqual(t, "SYSTEM_IDENTIFIER_MISMATCH", reason.Code)
	}

	var refusal *string
	team.App.QuerySQL(t, &refusal, "SELECT error_reason FROM backups_physical_wal_streamers WHERE database_id = ?",
		team.Database.Id)
	require.Nil(t, refusal)
}

func (team *clusterSwitchTeam) waitForMessageContaining(t *testing.T, fragment string) string {
	t.Helper()
	var matchingMessage string

	testwait.Until(t, "the notifier receives a message with "+fragment, func(context.Context) error {
		matchingMessages := team.Inbox.getMessagesContaining(fragment)
		if len(matchingMessages) == 0 {
			return fmt.Errorf("no message contains %q", fragment)
		}

		matchingMessage = matchingMessages[0]

		return nil
	})

	return matchingMessage
}
