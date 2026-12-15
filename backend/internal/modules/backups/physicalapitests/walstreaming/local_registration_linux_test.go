package walstreaming_test

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

type localUploadObserver struct {
	name     atomic.Pointer[string]
	finished atomic.Bool
}

func (o *localUploadObserver) WithAttrs(_ []slog.Attr) slog.Handler     { return o }
func (o *localUploadObserver) WithGroup(_ string) slog.Handler          { return o }
func (o *localUploadObserver) Enabled(context.Context, slog.Level) bool { return true }

func (o *localUploadObserver) Handle(_ context.Context, record slog.Record) error {
	name := o.name.Load()
	if name != nil && record.Message == "upload attempt failed" {
		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key == "file_name" && attr.Value.String() == *name {
				o.finished.Store(true)
			}
			return true
		})
	}
	return nil
}

type localUpload struct {
	team     *walTeam
	barrier  *apptest.StorageWriteBarrier
	observer *localUploadObserver
	name     string
}

func pauseLocalUpload(t *testing.T, pattern, stage string) localUpload {
	t.Helper()
	observer := &localUploadObserver{}
	spec := walTeamSpec{LogSink: observer}
	var primary containers.Endpoint
	if pattern == "-HIST-" {
		var standby containers.Endpoint
		primary, standby = containers.StartPhysicalPrimaryWithStandby(t, "postgres:17")
		spec.SourceEndpoint = &standby
	}
	team := newWalTeam(t, spec)
	team.enable(t)
	team.waitForReceiver(t)
	source := team.openSource(t)
	writer := source
	if pattern == "-HIST-" {
		primaryTeam := *team
		primaryTeam.Source = primary
		writer = primaryTeam.openSource(t)
	}
	rotateWal(t, writer)
	team.waitForWal(t, 1)
	team.App.WaitForPhysicalBackups(t)
	team.App.PausePhysicalJobs(t)

	// A segment leaves the queue only after the uploader closes any earlier incident.
	generateWal(t, writer, 1)
	var lastSegment string
	require.NoError(t, writer.QueryRow(t.Context(), "SELECT pg_walfile_name(pg_switch_wal())").Scan(&lastSegment))
	queue := team.App.GetWalQueueFilePath(team.Database.Id, "")
	testwait.Until(t, "all setup writes have finished", func(context.Context) error {
		if len(team.listStoredSegmentCopies(t, lastSegment)) == 0 {
			return fmt.Errorf("%s is not archived yet", lastSegment)
		}
		if remaining := len(readIdentityQueue(t, queue)); remaining > 0 {
			return fmt.Errorf("%d WAL segments still queued", remaining)
		}
		return nil
	})

	// A successful WAL write during promotion would close the incident under test.
	barrier := team.App.HoldLocalWrites(t, stage, "")
	if pattern == "-HIST-" {
		var promoted bool
		require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_promote()").Scan(&promoted))
		require.True(t, promoted)
	}
	rotateWal(t, source)
	name := barrier.Wait(t)
	for !strings.Contains(name, pattern) {
		name = barrier.Wait(t)
	}
	observer.name.Store(&name)
	return localUpload{team: team, barrier: barrier, observer: observer, name: name}
}

func (upload localUpload) resume(t *testing.T) {
	t.Helper()
	upload.barrier.Release()
	testwait.Until(t, "the uploader handles the local failure", func(context.Context) error {
		if !upload.observer.finished.Load() {
			return fmt.Errorf("waiting for %s", upload.name)
		}
		return nil
	})
}

func checkConflictingRegistration(t *testing.T, pattern string) {
	t.Helper()
	upload := pauseLocalUpload(t, pattern, apptest.BeforeRegistration)
	team := upload.team
	checkUnchanged := team.App.SeedConflictingDeletion(t, team.StorageID, upload.name)
	upload.resume(t)
	checkUnchanged()
	assert.False(t, team.App.IsLocalStorageFilePresent(t, upload.name))
}

func checkSupersededUpload(t *testing.T, pattern, stage string) {
	t.Helper()
	upload := pauseLocalUpload(t, pattern, stage)
	team := upload.team
	path := team.App.GetLocalStorageFilePath(upload.name)
	if stage == apptest.BeforeCreation {
		require.NoError(t, os.WriteFile(path, []byte("existing"), 0o600))
	} else {
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Zero(t, info.Size())
	}
	if stage == apptest.BeforeCreation {
		team.App.ExecuteSQL(t, `INSERT INTO backups_storage_write_incidents
 (config_storage_id,first_failed_at,last_failed_at,failed_writes)
 SELECT id,now()-interval '1 day',now()-interval '1 day',ARRAY['BACKUP_COPY']
 FROM backups_config_storages WHERE database_id=?`, team.Database.Id)
	}

	readIncidents := func() string {
		var state string
		team.App.QuerySQL(
			t,
			&state,
			"SELECT coalesce(jsonb_agg(row_to_json(i)), '[]')::text FROM backups_storage_write_incidents i",
		)
		return state
	}
	before := readIncidents()
	if stage == apptest.BeforeCreation {
		require.NotEqual(t, "[]", before)
	} else {
		require.Equal(t, "[]", before)
	}

	team.App.ExecuteSQL(
		t,
		"UPDATE backups_configs SET history_generation=history_generation+1 WHERE database_id=?",
		team.Database.Id,
	)
	upload.resume(t)
	var count int
	team.App.QuerySQL(t, &count, "SELECT count(*) FROM storages_pending_file_deletions WHERE file_name=?", upload.name)
	assert.Zero(t, count)
	assert.Equal(t, before, readIncidents())
	if stage == apptest.BeforeCreation {
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "existing", string(content))
	} else {
		assert.NoFileExists(t, path)
	}
}

func checkCurrentRefusal(t *testing.T, pattern string) {
	t.Helper()
	upload := pauseLocalUpload(t, pattern, apptest.BeforeCreation)
	app := upload.team.App
	path := app.GetLocalStorageFilePath(upload.name)
	require.NoError(t, os.WriteFile(path, []byte("existing"), 0o600))

	// Another queued segment could succeed and clear the incident while we inspect it.
	require.NoError(t, os.Chmod(app.GetDataFolder(), 0o500))
	t.Cleanup(func() { _ = os.Chmod(app.GetDataFolder(), 0o700) })
	upload.resume(t)

	kind := "WAL_SEGMENT"
	if pattern == "-HIST-" {
		kind = "TIMELINE_HISTORY"
	}
	var count int
	app.QuerySQL(t, &count, `SELECT count(*) FROM backups_storage_write_incidents i
 JOIN backups_config_storages s ON s.id=i.config_storage_id
 WHERE s.database_id=? AND ?=ANY(i.failed_writes)`, upload.team.Database.Id, kind)
	assert.Equal(t, 1, count)
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "existing", string(content))
}

func checkReplacedSelection(t *testing.T, pattern string) {
	t.Helper()
	upload := pauseLocalUpload(t, pattern, apptest.BeforeRegistration)
	app := upload.team.App
	app.ExecuteSQL(
		t,
		"UPDATE backups_config_storages SET id=gen_random_uuid() WHERE database_id=?",
		upload.team.Database.Id,
	)
	upload.resume(t)

	assert.False(t, upload.barrier.HasRegistered(upload.name))
	assert.False(t, app.IsLocalStorageFilePresent(t, upload.name))
	var count int
	app.QuerySQL(t, &count, "SELECT count(*) FROM storages_pending_file_deletions WHERE file_name=?", upload.name)
	assert.Zero(t, count)
	app.QuerySQL(t, &count, "SELECT count(*) FROM backups_storage_write_incidents")
	assert.Zero(t, count)
	app.QuerySQL(t, &count, `SELECT count(*) FROM (
 SELECT file_name FROM backups_physical_wal_segment_copies
 UNION ALL SELECT file_name FROM backups_physical_wal_history_file_copies
 ) copies WHERE file_name=?`, upload.name)
	assert.Zero(t, count)
}
