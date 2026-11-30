package physicaltest

import (
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func (team Team) requirePublishedTimelineHistory(t *testing.T, source *pgx.Conn) {
	t.Helper()

	timelineID := getLiveTimeline(t, source)
	historyFilename := fmt.Sprintf("%08X.history", timelineID)

	configuration, err := team.Owner.Client.GetBackupConfigWithResponse(t.Context(), team.Database.Id)
	require.NoError(t, err)
	require.NotNil(t, configuration.JSON200)
	primaryStorageID := apptest.GetPrimaryStorageID(*configuration.JSON200)
	require.NotNil(t, primaryStorageID)

	var histories []struct {
		FileName        string
		HistoryFilename string
	}
	team.App.QuerySQL(
		t,
		&histories,
		`SELECT copies.file_name, histories.history_filename
		FROM backups_physical_wal_history_files histories
		JOIN backups_physical_wal_history_file_copies copies ON copies.wal_history_file_id = histories.id
		WHERE histories.database_id=? AND histories.timeline_id=? AND copies.storage_id=? AND copies.status='STORED'`,
		team.Database.Id,
		timelineID,
		*primaryStorageID,
	)
	require.Len(t, histories, 1, "the history of timeline %d needs a stored copy in the primary storage", timelineID)
	require.Equal(t, historyFilename, histories[0].HistoryFilename)

	var sourceHistory []byte
	require.NoError(
		t,
		// The SQL is constant and the history file path is a bound parameter.
		// nosemgrep: go.lang.security.audit.sqli.pgx-sqli.pgx-sqli
		source.QueryRow(t.Context(), "SELECT pg_read_binary_file($1)", "pg_wal/"+historyFilename).Scan(&sourceHistory),
	)

	compressed, err := os.ReadFile(team.App.GetLocalStorageFilePath(histories[0].FileName))
	require.NoError(t, err)

	decoder, err := zstd.NewReader(nil)
	require.NoError(t, err)
	defer decoder.Close()

	body, err := decoder.DecodeAll(compressed, nil)
	require.NoError(t, err)
	require.Equal(t, sourceHistory, body)
}
