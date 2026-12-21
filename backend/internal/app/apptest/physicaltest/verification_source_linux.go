package physicaltest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

// VerificationSource is a physical source whose backup chain and streamed WAL an end-to-end test of
// the verification agent restores. Databasus reaches it as a replication role without superuser
// rights, as it does after creating its limited user. Rows are written through conn; a source that
// Databasus backs up from a standby keeps standbyConn until the standby is promoted.
type VerificationSource struct {
	Team
	conn        *pgx.Conn
	standbyConn *pgx.Conn
	chain       []backupRow
}

type VerificationSourceSpec struct {
	Image         string
	TeamOptions   []apptest.Option
	SourceOptions []containers.PhysicalPostgresOption
}

func NewVerificationSource(t *testing.T, spec VerificationSourceSpec) *VerificationSource {
	t.Helper()

	team := newTeam(t, spec.TeamOptions...)
	endpoint := containers.StartPhysicalPostgres(t, spec.Image, spec.SourceOptions...)
	team.createDatabase(t, physicalDatabaseSpec{
		Endpoint:   endpoint,
		BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM,
		Tunnel:     enginetest.NewDisabledSSHTunnelSettings(),
		Access:     sourceAccess{},
	})
	team.useReplicationOnlyUser(t)

	conn := openConnAt(t, team.Settings.Host, team.Settings.Port)
	createMarkerTable(t, conn)

	return &VerificationSource{Team: team, conn: conn, standbyConn: nil, chain: nil}
}

// NewStandbyVerificationSource starts a primary with a standby that Databasus backs up from, so a
// test can promote the standby to timeline 2 in the middle of the set.
func NewStandbyVerificationSource(t *testing.T, spec VerificationSourceSpec) *VerificationSource {
	t.Helper()

	team := newTeam(t, spec.TeamOptions...)
	primary, standby := containers.StartPhysicalPrimaryWithStandby(t, spec.Image, spec.SourceOptions...)
	team.createPromotionDatabase(t, promotionSourceSpec{
		Primary:    primary,
		Standby:    standby,
		BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM,
	})

	primaryConn := openConnAt(t, primary.Host, primary.Port)
	createMarkerTable(t, primaryConn)

	return &VerificationSource{
		Team:        team,
		conn:        primaryConn,
		standbyConn: openConnAt(t, standby.Host, standby.Port),
		chain:       nil,
	}
}

// PromoteStandby streams WAL of timeline 1 after the chain's tip, then promotes the standby
// Databasus backs up from; later rows are written there.
func (source *VerificationSource) PromoteStandby(t *testing.T) {
	t.Helper()

	require.NotNil(t, source.standbyConn, "the source has no standby")
	source.streamPostFullSegments(t, source.conn, walArchiveSpec{Chain: source.chain, Count: 2})
	promoteStandby(t, source.standbyConn)
	source.conn = source.standbyConn
	source.standbyConn = nil
}

func (source *VerificationSource) ExecAsAdministrator(t *testing.T, statements string) {
	t.Helper()

	_, err := source.conn.Exec(t.Context(), statements)
	require.NoError(t, err)
}

// WritePasswordOnlyAccessRules replaces the source's pg_hba.conf with rules that require a password
// from every client. The source does not reload the file, so it keeps serving Databasus, while a
// base backup copies the new rules.
func (source *VerificationSource) WritePasswordOnlyAccessRules(t *testing.T) {
	t.Helper()

	var hbaFile, dataDirectory string
	require.NoError(
		t,
		source.conn.QueryRow(t.Context(), `SELECT current_setting('hba_file'), current_setting('data_directory')`).
			Scan(&hbaFile, &dataDirectory),
	)
	require.True(
		t,
		strings.HasPrefix(hbaFile, dataDirectory+"/"),
		"pg_hba.conf %s is outside the data directory",
		hbaFile,
	)

	source.ExecAsAdministrator(t, `COPY (VALUES
		('local all all scram-sha-256'),
		('host all all all scram-sha-256'),
		('host replication all all scram-sha-256')
	) TO '`+strings.ReplaceAll(hbaFile, "'", "''")+`'`)
}

// CountConnectableDatabases counts what the restored cluster should report: the databases that
// allow connections and are not templates.
func (source *VerificationSource) CountConnectableDatabases(t *testing.T) int {
	t.Helper()

	var count int
	require.NoError(t, source.conn.QueryRow(
		t.Context(),
		`SELECT count(*) FROM pg_database WHERE NOT datistemplate AND datallowconn`,
	).Scan(&count))

	return count
}

func (source *VerificationSource) HasDataChecksums(t *testing.T) bool {
	t.Helper()

	var dataChecksums string
	require.NoError(t, source.conn.QueryRow(t.Context(), `SHOW data_checksums`).Scan(&dataChecksums))

	return dataChecksums == "on"
}

func (source *VerificationSource) GetClock(t *testing.T) time.Time {
	t.Helper()

	var clock time.Time
	require.NoError(t, source.conn.QueryRow(t.Context(), "SELECT clock_timestamp()").Scan(&clock))

	return clock.UTC()
}

func (source *VerificationSource) InsertMarker(t *testing.T, phase string) {
	t.Helper()

	insertMarker(t, source.conn, markerRow{Phase: phase, Payload: "row-" + phase})
	if source.standbyConn != nil {
		waitForMarkerOnStandby(t, source.standbyConn, phase)
	}
}

// StartBackups enables backups with streamed WAL and waits for the first FULL, whose ID it returns.
func (source *VerificationSource) StartBackups(t *testing.T) uuid.UUID {
	t.Helper()

	source.enableBackups(t, true)
	source.chain = source.waitForChain(t, 0)

	return source.chain[len(source.chain)-1].ID
}

// TakeFull starts a new chain, as a promoted source needs: an INCREMENTAL across a timeline switch
// breaks its chain.
func (source *VerificationSource) TakeFull(t *testing.T) uuid.UUID {
	t.Helper()

	previousFulls := map[uuid.UUID]bool{}
	for _, full := range source.listBackups(t, "FULL") {
		previousFulls[full.ID] = true
	}

	source.triggerFull(t)

	var newFull backupRow
	testwait.Until(t, "the triggered FULL completes", func(context.Context) error {
		for _, full := range source.listBackups(t, "FULL") {
			if !previousFulls[full.ID] && full.Status == "COMPLETED" {
				newFull = full

				return nil
			}
		}

		return fmt.Errorf("no new completed FULL: %+v", source.listBackups(t, "FULL"))
	})
	source.chain = []backupRow{newFull}

	return newFull.ID
}

func (source *VerificationSource) TakeIncremental(t *testing.T) uuid.UUID {
	t.Helper()

	incrementalCount := len(source.chain)
	source.chain = source.buildIncremental(t, source.conn, incrementalSpec{
		ParentStopLSN: chainTipStopLSN(t, source.chain),
		Count:         incrementalCount,
	})

	return source.chain[len(source.chain)-1].ID
}

// WaitForWalOfWrittenRows writes more WAL so the segment holding every row written so far is
// closed, then waits until Databasus holds WAL without gaps through those rows.
func (source *VerificationSource) WaitForWalOfWrittenRows(t *testing.T) {
	t.Helper()

	writtenThroughLSN := currentLSN(t, source.conn)
	generateWalActivity(t, source.conn, 32*1024*1024)
	forceWalRotation(t, source.conn)
	source.waitForReplayableThroughLSN(t, source.chain, writtenThroughLSN)
}

// WaitForWalRangeOfWrittenRows writes more WAL so the segment holding every row written so far is
// closed, waits until a stored WAL range on the current timeline reaches those rows and returns the
// range's last segment, which starts a verification of the range.
func (source *VerificationSource) WaitForWalRangeOfWrittenRows(t *testing.T) uuid.UUID {
	t.Helper()

	writtenThroughLSN := currentLSN(t, source.conn)
	timelineID := getLiveTimeline(t, source.conn)
	generateWalActivity(t, source.conn, 32*1024*1024)
	forceWalRotation(t, source.conn)
	if timelineID > 1 {
		source.waitForTimelineHistory(t, timelineID)
	}

	var lastSegmentID uuid.UUID
	testwait.Until(t, "a stored WAL range reaches the written rows", func(context.Context) error {
		walRows := source.listBackups(t, "WAL")
		for _, wal := range walRows {
			isStored := wal.WalSegmentsCount != nil && wal.LastWalSegmentID != nil
			if isStored && wal.TimelineID == timelineID && parseLSN(t, wal.StopLSN) >= writtenThroughLSN {
				lastSegmentID = *wal.LastWalSegmentID

				return nil
			}
		}

		return fmt.Errorf("no WAL range on timeline %d reaches %X: %+v", timelineID, writtenThroughLSN, walRows)
	})

	return lastSegmentID
}

// VerifyAfter makes every completed backup of the kind start an automatic verification, which
// restores the latest moment of the database when an agent takes it.
func (source *VerificationSource) VerifyAfter(t *testing.T, kind apiclient.PhysicalBackupKind) {
	t.Helper()

	response, err := source.Owner.Client.UpdateVerificationConfigWithResponse(
		t.Context(),
		source.Database.Id,
		apiclient.VerificationConfigInput{
			IsAutomaticVerificationEnabled: true,
			ScheduleType:                   apiclient.VerificationScheduleTypeAFTERBACKUP,
			Schedule:                       cronSchedule(),
			AfterBackupKinds:               []apiclient.PhysicalBackupKind{kind},
			NotificationTriggers:           []apiclient.VerificationNotificationTrigger{},
		},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}

// WaitForPendingVerification returns the only verification of the database once it exists.
func (source *VerificationSource) WaitForPendingVerification(t *testing.T) uuid.UUID {
	t.Helper()

	var verificationID uuid.UUID
	testwait.Until(t, "an automatic verification is created", func(ctx context.Context) error {
		response, err := source.Owner.Client.ListVerificationsWithResponse(
			ctx,
			&apiclient.ListVerificationsParams{DatabaseId: source.Database.Id},
		)
		if err != nil {
			return err
		}

		if response.JSON200 == nil {
			return fmt.Errorf("list verifications: %d %s", response.StatusCode(), response.Body)
		}

		if len(response.JSON200.Items) != 1 {
			return fmt.Errorf("%d verifications exist", len(response.JSON200.Items))
		}

		verificationID = response.JSON200.Items[0].Id

		return nil
	})

	return verificationID
}

func (source *VerificationSource) RequireBackupDownload(t *testing.T, backupID uuid.UUID) {
	t.Helper()
	source.writeBackupBundle(t, apptest.PhysicalBackupTokenRequest(backupID), io.Discard)
}
