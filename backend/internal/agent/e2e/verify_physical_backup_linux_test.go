package e2e_test

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	"databasus-backend/internal/app/apptest/physicaltest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const (
	oldestPhysicalImage = "postgres:17"
	newestPhysicalImage = "postgres:19"
)

type physicalSourceVersion struct {
	major string
	image string
	// checksumsStatus follows the image's initdb default: page checksums are off before 18 and on
	// from 18 on.
	checksumsStatus apiclient.VerificationChecksumsStatus
}

// getPhysicalSourceVersions are the oldest and the newest majors with physical backups; the
// agent's physical branch differs between them only in the image and the data directory layout.
func getPhysicalSourceVersions() []physicalSourceVersion {
	return []physicalSourceVersion{
		{"17", oldestPhysicalImage, apiclient.VerificationChecksumsStatusDISABLEDONSOURCE},
		{"19", newestPhysicalImage, apiclient.VerificationChecksumsStatusVERIFIED},
	}
}

func TestVerifyPhysicalBackup(t *testing.T) {
	t.Parallel()

	for _, version := range getPhysicalSourceVersions() {
		t.Run("completes with every database of the chain and its WAL and reports checksums "+
			string(version.checksumsStatus)+" on postgres "+version.major, func(t *testing.T) {
			t.Parallel()

			source := newPhysicalVerificationSource(t, version.image)
			require.Equal(t, version.checksumsStatus == apiclient.VerificationChecksumsStatusVERIFIED,
				source.HasDataChecksums(t))
			for range 2 {
				source.ExecAsAdministrator(t, "CREATE DATABASE extra_"+enginetest.NewUniqueSuffix())
			}

			source.InsertMarker(t, "before-full")
			source.Encryption = apiclient.BackupEncryptionENCRYPTED
			source.StartBackups(t)

			source.InsertMarker(t, "after-full")
			source.TakeIncremental(t)

			source.VerifyAfter(t, apiclient.PhysicalBackupKindINCREMENTAL)
			source.InsertMarker(t, "after-first-incremental")
			source.TakeIncremental(t)
			verificationID := source.WaitForPendingVerification(t)

			markerWrittenAfter := source.GetClock(t)
			source.InsertMarker(t, "after-incremental")
			source.WaitForWalOfWrittenRows(t)

			details := runPhysicalVerification(t, source, version.major, verificationID)

			require.Equal(t, apiclient.VerificationStatusCOMPLETED, details.Status, fmt.Sprint(details.FailMessage))
			assert.Nil(t, details.BackupId)
			require.NotNil(t, details.Physical)
			requireRestoredAfter(t, details, markerWrittenAfter)
			require.NotNil(t, details.Physical.DatabaseCount)
			assert.GreaterOrEqual(t, *details.Physical.DatabaseCount, 3)
			assert.Equal(t, source.CountConnectableDatabases(t), *details.Physical.DatabaseCount)
			assert.Equal(t, &version.checksumsStatus, details.Physical.ChecksumsStatus)
			require.NotNil(t, details.RestoredDatabaseSizeBytes)
			assert.Positive(t, *details.RestoredDatabaseSizeBytes)
			require.NotNil(t, details.SchemaCount)
			assert.Positive(t, *details.SchemaCount)
			require.NotNil(t, details.TableCount)
			assert.Positive(t, *details.TableCount)
		})

		t.Run("completes when the copied configuration, role settings and access rules name what the agent's "+
			"container cannot serve on postgres "+version.major, func(t *testing.T) {
			t.Parallel()
			source := physicaltest.NewVerificationSource(t, physicaltest.VerificationSourceSpec{
				Image:       version.image,
				TeamOptions: []apptest.Option{apptest.WithAgentBinariesDir(currentBinaryDirectory)},
				SourceOptions: []containers.PhysicalPostgresOption{
					containers.WithMaxConnections(500),
					containers.WithMaxWorkerProcesses(32),
				},
			})
			for _, setting := range []string{
				"port = 5433",
				"unix_socket_directories = '/nonexistent/socket'",
				"shared_buffers = '64GB'",
				"shared_preload_libraries = 'databasus_missing_library'",
				"ssl = on",
				"archive_mode = on",
				// The archiver runs commands in the data directory, so a run would stop the
				// restored server at once and the verification could not complete.
				`archive_command = 'touch databasus_archive_marker && kill -QUIT "$(head -1 postmaster.pid)"'`,
			} {
				source.ExecAsAdministrator(t, "ALTER SYSTEM SET "+setting)
			}

			// Databasus backs up as its own role, so only the source's administrator, the bootstrap
			// superuser the agent connects as, takes the missing libraries.
			source.ExecAsAdministrator(
				t,
				`ALTER ROLE CURRENT_USER SET session_preload_libraries = 'databasus_missing_library'`,
			)
			source.ExecAsAdministrator(
				t,
				`ALTER ROLE CURRENT_USER SET local_preload_libraries = 'databasus_missing_library'`,
			)
			source.WritePasswordOnlyAccessRules(t)

			source.InsertMarker(t, "before-full")
			fullID := source.StartBackups(t)
			verificationID := source.App.EnqueueVerification(t, source.Owner, fullID)

			details := runPhysicalVerification(t, source, version.major, verificationID)

			require.Equal(t, apiclient.VerificationStatusCOMPLETED, details.Status, fmt.Sprint(details.FailMessage))
			require.NotNil(t, details.Physical)
			assert.Equal(t, new(source.CountConnectableDatabases(t)), details.Physical.DatabaseCount)
		})

		t.Run("completes a manual verification of an incremental in the middle of the chain on postgres "+
			version.major, func(t *testing.T) {
			t.Parallel()
			source := newPhysicalVerificationSource(t, version.image)
			source.InsertMarker(t, "before-full")
			source.StartBackups(t)
			source.InsertMarker(t, "after-full")
			middleIncrementalID := source.TakeIncremental(t)
			source.InsertMarker(t, "after-first-incremental")
			source.TakeIncremental(t)
			verificationID := source.App.EnqueueVerification(t, source.Owner, middleIncrementalID)

			details := runPhysicalVerification(t, source, version.major, verificationID)

			require.Equal(t, apiclient.VerificationStatusCOMPLETED, details.Status, fmt.Sprint(details.FailMessage))
			assert.Equal(t, &middleIncrementalID, details.BackupId)
			require.NotNil(t, details.Physical)
			assert.Equal(t, new(source.CountConnectableDatabases(t)), details.Physical.DatabaseCount)
		})

		t.Run("completes a manual verification of the WAL range between two incrementals at the moment its start "+
			"named on postgres "+version.major, func(t *testing.T) {
			t.Parallel()
			source := newPhysicalVerificationSource(t, version.image)
			source.InsertMarker(t, "before-full")
			source.StartBackups(t)
			source.TakeIncremental(t)
			source.InsertMarker(t, "in-wal-range")
			lastSegmentID := source.WaitForWalRangeOfWrittenRows(t)
			source.TakeIncremental(t)
			startedVerification := startWalRangeVerification(t, source, lastSegmentID)

			details := runPhysicalVerification(t, source, version.major, startedVerification.Id)

			require.Equal(t, apiclient.VerificationStatusCOMPLETED, details.Status, fmt.Sprint(details.FailMessage))
			require.NotNil(t, details.Physical)
			require.NotNil(t, details.Physical.RestoredToAt)
			assert.True(
				t,
				startedVerification.Physical.RestoredToAt.Equal(*details.Physical.RestoredToAt),
				"started at %s, restored to %s",
				startedVerification.Physical.RestoredToAt,
				details.Physical.RestoredToAt,
			)
		})
	}

	t.Run("completes an automatic verification with the last transactions of timeline 2 of a promoted source "+
		"on postgres 19", func(t *testing.T) {
		t.Parallel()
		source := newPromotedVerificationSource(t)
		source.VerifyAfter(t, apiclient.PhysicalBackupKindFULL)
		source.TakeFull(t)
		verificationID := source.WaitForPendingVerification(t)
		markerWrittenAfter := source.GetClock(t)
		source.InsertMarker(t, "on-timeline-2")
		source.WaitForWalOfWrittenRows(t)

		details := runPhysicalVerification(t, source, "19", verificationID)

		require.Equal(t, apiclient.VerificationStatusCOMPLETED, details.Status, fmt.Sprint(details.FailMessage))
		assert.Nil(t, details.BackupId)
		requireRestoredAfter(t, details, markerWrittenAfter)
	})

	t.Run("completes a manual verification of a WAL range on timeline 2 of a promoted source on postgres 19",
		func(t *testing.T) {
			t.Parallel()
			source := newPromotedVerificationSource(t)
			source.InsertMarker(t, "on-timeline-2")
			lastSegmentID := source.WaitForWalRangeOfWrittenRows(t)
			startedVerification := startWalRangeVerification(t, source, lastSegmentID)

			details := runPhysicalVerification(t, source, "19", startedVerification.Id)

			require.Equal(t, apiclient.VerificationStatusCOMPLETED, details.Status, fmt.Sprint(details.FailMessage))
			require.NotNil(t, details.Physical)
			require.NotNil(t, details.Physical.RestoredToAt)
			assert.True(t, startedVerification.Physical.RestoredToAt.Equal(*details.Physical.RestoredToAt))
		})

	t.Run("fails with a connection error of the database whose catalog is damaged on postgres 17", func(t *testing.T) {
		t.Parallel()
		source := newPhysicalVerificationSource(t, oldestPhysicalImage)
		damagedDatabase := "damaged_" + enginetest.NewUniqueSuffix()
		source.ExecAsAdministrator(t, "CREATE DATABASE "+damagedDatabase)
		source.InsertMarker(t, "before-full")
		fullID := source.StartBackups(t)
		source.DamageDatabaseCatalog(t, fullID, damagedDatabase)
		verificationID := source.App.EnqueueVerification(t, source.Owner, fullID)

		details := runPhysicalVerification(t, source, "17", verificationID)

		require.Equal(t, apiclient.VerificationStatusFAILED, details.Status)
		require.NotNil(t, details.FailMessage)
		assert.Contains(
			t,
			*details.FailMessage,
			fmt.Sprintf("the restored cluster refused database %q", damagedDatabase),
		)
	})

	t.Run("fails with the reached and the expected positions when a WAL segment in the middle of the set is damaged "+
		"on postgres 19", func(t *testing.T) {
		t.Parallel()
		source := newPhysicalVerificationSource(t, newestPhysicalImage)
		source.InsertMarker(t, "before-full")
		source.StartBackups(t)
		source.VerifyAfter(t, apiclient.PhysicalBackupKindINCREMENTAL)
		source.TakeIncremental(t)
		verificationID := source.WaitForPendingVerification(t)
		source.InsertMarker(t, "after-incremental")
		source.DamageMiddleWalSegment(t)

		details := runPhysicalVerification(t, source, "19", verificationID)

		require.Equal(t, apiclient.VerificationStatusFAILED, details.Status)
		require.NotNil(t, details.FailMessage)
		assert.Regexp(
			t,
			`WAL replay stopped at [0-9A-F]+/[0-9A-F]+ before the expected end [0-9A-F]+/[0-9A-F]+`,
			*details.FailMessage,
		)
	})

	t.Run("fails the manifest check when a file of an incremental is damaged on postgres 17", func(t *testing.T) {
		t.Parallel()
		source := newPhysicalVerificationSource(t, oldestPhysicalImage)
		source.InsertMarker(t, "before-full")
		source.StartBackups(t)
		source.InsertMarker(t, "after-full")
		incrementalID := source.TakeIncremental(t)
		source.DamageIncrementalFile(t, incrementalID)
		verificationID := source.App.EnqueueVerification(t, source.Owner, incrementalID)

		details := runPhysicalVerification(t, source, "17", verificationID)

		require.Equal(t, apiclient.VerificationStatusFAILED, details.Status)
		require.NotNil(t, details.FailMessage)
		assert.Contains(t, *details.FailMessage, "does not match its manifest")
	})

	t.Run("fails the page checksum check when a page of a source with checksums is damaged on postgres 19",
		func(t *testing.T) {
			t.Parallel()
			source := newPhysicalVerificationSource(t, newestPhysicalImage)
			require.True(t, source.HasDataChecksums(t))
			source.ExecAsAdministrator(
				t,
				`CREATE TABLE damaged_rows AS SELECT id, repeat('x', 100) AS payload FROM generate_series(1, 1000) AS id`,
			)
			source.ExecAsAdministrator(t, `VACUUM FREEZE damaged_rows`)
			source.ExecAsAdministrator(t, `CHECKPOINT`)
			source.InsertMarker(t, "before-full")
			fullID := source.StartBackups(t)
			source.DamageTablePage(t, fullID, "damaged_rows")
			verificationID := source.App.EnqueueVerification(t, source.Owner, fullID)

			details := runPhysicalVerification(t, source, "19", verificationID)

			require.Equal(t, apiclient.VerificationStatusFAILED, details.Status)
			require.NotNil(t, details.FailMessage)
			assert.Contains(t, *details.FailMessage, "page checksums do not match")
		})

	t.Run("recovers under the staged budget after an interrupted stream", func(t *testing.T) {
		t.Parallel()

		source := newPhysicalVerificationSource(t, oldestPhysicalImage)
		source.InsertMarker(t, "before-full")
		fullID := source.StartBackups(t)
		// Fix the catalog estimate between the two strategies without generating hundreds of MiB.
		source.App.ExecuteSQL(t, "UPDATE backups_physical SET raw_size_mb = 300 WHERE id = ?", fullID)
		verificationID := source.App.EnqueueVerification(t, source.Owner, fullID)
		credentials := source.App.CreateVerificationAgent(t, source.Admin)
		engine := newEngine(t, credentials.Agent.ID)
		agent := newAgentProcess(t, currentBinaryDirectory)
		agent.provideRecipeVerificationImage(t, engine, "17")
		agent.capacity.maxDiskGb = 2

		var prefix bytes.Buffer
		archive := tar.NewWriter(&prefix)
		require.NoError(t, archive.WriteHeader(&tar.Header{Name: "partial-only", Size: 1 << 20, Mode: 0o600}))
		// Include padding so HTTP and Docker flush the entire first member before the cut.
		prefix.Write(make([]byte, (1<<20)+(32<<10)))

		forward := make(chan struct{})
		options := gatewayOptions{isStreamHeld: true, interruptedPrefix: prefix.Bytes(), retryRelease: forward}
		gate := newGateway(t, source.App.URL, options)

		agent.start(t, gate.url, credentials)
		held := heldRestore{source.Team.Team, engine, gate, credentials.Agent.ID, verificationID}
		instance := waitForHeldRestoreContainer(t, held)
		findFiles := func(args ...string) string {
			cmd := append([]string{"find", "/var/lib/postgresql", "/tmp"}, args...)
			return runInContainer(t, engine, instance.ID, cmd...)
		}

		attempt := source.App.GetVerification(t, source.Owner, verificationID).AttemptCount
		testwait.Until(t, "the first member reaches disk", func(context.Context) error {
			files := findFiles("-type", "f", "-size", "+900k", "-printf", "%f %s")
			if files != "partial-only 1048576" {
				return fmt.Errorf("large files: %s", files)
			}

			return nil
		})

		gate.releaseStream()
		testwait.Until(t, "the agent retries the download", func(context.Context) error {
			if gate.streamCount.Load() < 2 {
				return fmt.Errorf("waiting for retry")
			}

			return nil
		})

		require.Empty(t, findFiles("-name", "partial-only"))

		close(forward)

		verification := waitForVerification(t, source.App, source.Owner, verificationID)

		require.Equal(t, "COMPLETED", verification.Status, fmt.Sprint(verification.FailMessage))
		assert.Equal(t, attempt, verification.AttemptCount)
		requireNoLeftovers(t, engine, credentials.Agent.ID)
		source.RequireBackupDownload(t, fullID)
	})

	t.Run("leaves a physical verification pending for an agent that does not claim physical support",
		func(t *testing.T) {
			t.Parallel()
			source := newPhysicalVerificationSource(t, oldestPhysicalImage)
			source.InsertMarker(t, "before-full")
			fullID := source.StartBackups(t)
			verificationID := source.App.EnqueueVerification(t, source.Owner, fullID)
			enqueuedVerification := source.App.GetVerification(t, source.Owner, verificationID)
			credentials := source.App.CreateVerificationAgent(t, source.Admin)
			gate := newGateway(t, source.App.URL, gatewayOptions{isPhysicalSupportHidden: true})

			newAgentProcess(t, currentBinaryDirectory).start(t, gate.url, credentials)

			testwait.Until(t, "the agent claims twice", func(context.Context) error {
				if claimCount := gate.claimCount.Load(); claimCount < 2 {
					return fmt.Errorf("the agent claimed %d times", claimCount)
				}

				return nil
			})
			pendingVerification := source.App.GetVerification(t, source.Owner, verificationID)
			assert.Equal(t, "PENDING", pendingVerification.Status)
			assert.Equal(t, enqueuedVerification.AttemptCount, pendingVerification.AttemptCount)
		})
}

// newPromotedVerificationSource backs up a standby, writes WAL on timeline 1 past the FULL and
// promotes the standby to timeline 2.
func newPromotedVerificationSource(t *testing.T) *physicaltest.VerificationSource {
	t.Helper()
	source := physicaltest.NewStandbyVerificationSource(t, physicaltest.VerificationSourceSpec{
		Image:         newestPhysicalImage,
		TeamOptions:   []apptest.Option{apptest.WithAgentBinariesDir(currentBinaryDirectory)},
		SourceOptions: nil,
	})
	source.InsertMarker(t, "before-full")
	source.StartBackups(t)
	source.InsertMarker(t, "on-timeline-1")
	source.WaitForWalOfWrittenRows(t)
	source.PromoteStandby(t)

	return source
}

// requireRestoredAfter checks the restored moment reaches a row written after the clock reading:
// the latest restorable moment is the last transaction in the set's WAL.
func requireRestoredAfter(t *testing.T, details apiclient.VerificationDetails, clock time.Time) {
	t.Helper()
	require.NotNil(t, details.Physical)
	require.NotNil(t, details.Physical.RestoredToAt)
	assert.False(
		t,
		details.Physical.RestoredToAt.Before(clock),
		"restored to %s, before the row written after %s",
		details.Physical.RestoredToAt,
		clock,
	)
}

func newPhysicalVerificationSource(t *testing.T, image string) *physicaltest.VerificationSource {
	t.Helper()

	return physicaltest.NewVerificationSource(t, physicaltest.VerificationSourceSpec{
		Image:         image,
		TeamOptions:   []apptest.Option{apptest.WithAgentBinariesDir(currentBinaryDirectory)},
		SourceOptions: nil,
	})
}

// startWalRangeVerification starts a verification of the WAL range that ends with the segment, as
// the action on a WAL row of the backup list does. The start is refused while the WAL between the
// range and its backup is still being stored.
func startWalRangeVerification(
	t *testing.T,
	source *physicaltest.VerificationSource,
	lastSegmentID uuid.UUID,
) apiclient.Verification {
	t.Helper()

	var startedVerification apiclient.Verification
	testwait.Until(t, "the WAL range verification starts", func(ctx context.Context) error {
		response, err := source.Owner.Client.StartVerificationWithResponse(
			ctx,
			apiclient.StartVerificationInput{BackupId: nil, WalSegmentId: &lastSegmentID},
		)
		if err != nil {
			return err
		}

		if response.JSON202 == nil {
			return fmt.Errorf("start verification: %d %s", response.StatusCode(), response.Body)
		}

		startedVerification = *response.JSON202

		return nil
	})
	require.NotNil(t, startedVerification.Physical)
	require.NotNil(t, startedVerification.Physical.RestoredToAt)

	return startedVerification
}

// runPhysicalVerification starts an agent with an image built from the recipe, waits for the
// verification's outcome and checks that the agent removed its container.
func runPhysicalVerification(
	t *testing.T,
	source *physicaltest.VerificationSource,
	major string,
	verificationID uuid.UUID,
) apiclient.VerificationDetails {
	t.Helper()

	credentials := source.App.CreateVerificationAgent(t, source.Admin)
	engine := newEngine(t, credentials.Agent.ID)
	agent := newAgentProcess(t, currentBinaryDirectory)
	agent.provideRecipeVerificationImage(t, engine, major)
	agent.start(t, source.App.URL, credentials)

	waitForVerification(t, source.App, source.Owner, verificationID)
	requireNoLeftovers(t, engine, credentials.Agent.ID)

	response, err := source.Owner.Client.GetVerificationWithResponse(t.Context(), verificationID)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))

	return *response.JSON200
}
