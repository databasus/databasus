package e2e_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestVerifyBackup(t *testing.T) {
	t.Parallel()

	for _, version := range []struct {
		major string
		image string
	}{
		{"12", "postgres:12"}, {"13", "postgres:13"}, {"14", "postgres:14"}, {"15", "postgres:15"}, {"16", "postgres:16"}, {"17", "postgres:17"}, {"18", "postgres:18"}, {"19", "postgres:19"},
	} {
		t.Run("completes with an encrypted backup on postgres "+version.major, func(t *testing.T) {
			t.Parallel()
			endpoint := containers.StartPostgres(t, version.image)
			verifyBackup(t, backupScenario{endpoint: endpoint, major: version.major})
		})
	}
	t.Run("completes with a timescaledb ha backup containing GPS points", func(t *testing.T) {
		t.Parallel()
		verifyAutomaticTimescale(t, apiclient.VerificationScheduleTypeAFTERBACKUP)
	})
	t.Run("completes with a scheduled ordinary timescaledb backup", func(t *testing.T) {
		t.Parallel()
		verifyAutomaticTimescale(t, apiclient.VerificationScheduleTypeINTERVAL)
	})
	t.Run("completes with a timescaledb hypertable and its chunks", func(t *testing.T) {
		t.Parallel()
		endpoint := containers.StartTimescaleDB(t, timescaleImage)
		verifyBackup(t, backupScenario{endpoint: endpoint, isTimescale: true})
	})
	t.Run("completes with a vectorchord 1.1.1 backup on postgres 18", func(t *testing.T) {
		t.Parallel()
		recipeImage := buildRecipeImage(t, newImageEngine(t), "18")
		endpoint := containers.StartPostgres(t, pinnedVerificationImageRepository+":"+getPinnedPostgresVersion(t, "18"))
		verifyBackup(t, backupScenario{
			endpoint:                 endpoint,
			major:                    "18",
			vectorchordIndex:         vectorchordPlainIndex,
			sourceVectorchordVersion: "1.1.1",
			verificationImage:        recipeImage,
		})
	})
	t.Run("completes with a vectorchord index filtered by a column on postgres 18", func(t *testing.T) {
		t.Parallel()
		recipeImage := buildRecipeImage(t, newImageEngine(t), "18")
		endpoint := containers.StartPostgresFromFirstPartyImage(t, recipeImage)
		verifyBackup(t, backupScenario{
			endpoint:          endpoint,
			major:             "18",
			vectorchordIndex:  vectorchordFilteredIndex,
			verificationImage: recipeImage,
		})
	})
	t.Run(
		"completes after a verification image refresh of a republished image when the host holds a copy without vectorchord",
		func(t *testing.T) {
			t.Parallel()
			engine := newImageEngine(t)
			recipeImage := buildRecipeImage(t, engine, "19")
			staleImage := buildImageWithoutVectorchord(t, engine, "19")
			repository, staleImageID := prepareRepublishedVerificationImage(t, engine, recipeImage, staleImage, "19")
			endpoint := containers.StartPostgresFromFirstPartyImage(t, recipeImage)
			verifyBackup(t, backupScenario{
				endpoint:                    endpoint,
				major:                       "19",
				vectorchordIndex:            vectorchordFilteredIndex,
				verificationImageRepository: repository,
			})

			assert.False(t, hasLocalImage(t, engine, staleImageID))
		},
	)
	t.Run("completes when the backup includes only the public schema", func(t *testing.T) {
		t.Parallel()
		endpoint := containers.StartPostgres(t, "postgres:18")
		verifyBackup(t, backupScenario{endpoint: endpoint, major: "18", isPublicOnly: true})
	})
	t.Run("fails after one attempt when the backup is broken", func(t *testing.T) {
		t.Parallel()
		endpoint := containers.StartPostgres(t, "postgres:18")
		verifyBackup(t, backupScenario{endpoint: endpoint, major: "18", isBroken: true})
	})
	t.Run("fails after one attempt when the disk budget is exceeded", func(t *testing.T) {
		t.Parallel()
		endpoint := containers.StartPostgres(t, "postgres:18")
		verifyBackup(t, backupScenario{endpoint: endpoint, major: "18", diskCapMb: 1})
	})
	t.Run("completes after removing a container left by an earlier attempt", func(t *testing.T) {
		t.Parallel()
		endpoint := containers.StartPostgres(t, "postgres:18")
		verifyBackup(t, backupScenario{endpoint: endpoint, major: "18", isRetry: true})
	})
}

type backupScenario struct {
	endpoint         containers.Endpoint
	major            string
	isTimescale      bool
	isPublicOnly     bool
	isBroken         bool
	isRetry          bool
	diskCapMb        int
	vectorchordIndex vectorchordIndex
	// sourceVectorchordVersion pins the VectorChord version the source must run, so a source image
	// that moves to another version fails the scenario instead of changing what it proves.
	sourceVectorchordVersion string
	// verificationImage is an image the scenario built itself, tagged into the agent's repository
	// instead of the published image of the pinned version.
	verificationImage string
	// verificationImageRepository replaces the agent's repository with one the scenario prepared,
	// including the local tag of the pinned version.
	verificationImageRepository string
}

func verifyBackup(t *testing.T, scenario backupScenario) {
	t.Helper()
	team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
	versionResponse, err := team.Owner.Client.GetVersionWithResponse(t.Context())
	require.NoError(t, err)
	require.Equal(t, serverVersion, versionResponse.JSON200.Version)

	var settings apiclient.PostgresqlLogicalSettings
	if scenario.vectorchordIndex == withoutVectorchord {
		settings = seedSource(t, scenario.endpoint, scenario.isTimescale)
	} else {
		settings = seedSourceWithStatements(
			t, scenario.endpoint, ordinaryTables+"\n"+getVectorchordStatements(scenario.vectorchordIndex),
		)
	}
	if scenario.sourceVectorchordVersion != "" {
		require.Equal(
			t,
			scenario.sourceVectorchordVersion,
			getVectorchordVersion(t, scenario.endpoint, *settings.Database),
		)
	}
	if scenario.isPublicOnly {
		settings.IncludeSchemas = []string{"public"}
	}
	database := team.CreateDatabase(t, settings)
	encryption := apiclient.BackupEncryptionENCRYPTED
	if scenario.isBroken {
		encryption = apiclient.BackupEncryptionNONE
	}

	backup := team.BackUp(t, database.Id, encryption)
	if scenario.isBroken {
		team.App.DamageLocalBackup(t, backup.Id, []byte("not a pg_dump archive\n"))
	}

	credentials := team.App.CreateVerificationAgent(t, team.Admin)
	engine := newEngine(t, credentials.Agent.ID)
	gate := newGateway(t, team.App.URL, gatewayOptions{isClaimHeld: scenario.isRetry, diskCapMb: scenario.diskCapMb})
	agent := newAgentProcess(t, currentBinaryDirectory)
	switch {
	case scenario.isTimescale:
	case scenario.verificationImageRepository != "":
		agent.verificationImageRepository = scenario.verificationImageRepository
	case scenario.verificationImage != "":
		tagImage(
			t,
			engine,
			scenario.verificationImage,
			agent.verificationImageRepository+":"+getPinnedPostgresVersion(t, scenario.major),
		)
	default:
		agent.provideVerificationImage(t, engine, scenario.major)
	}

	var verificationID uuid.UUID
	if scenario.isRetry {
		agent.start(t, gate.url, credentials)
		waitForHeartbeat(t, team.App, team.Admin, credentials.Agent.ID, time.Time{})
		verificationID = team.App.EnqueueVerification(t, team.Owner, backup.Id)
		leftoverContainerID := createLeftoverAttemptContainer(t, engine, credentials.Agent.ID, verificationID)
		t.Cleanup(func() { removeContainer(t, engine, leftoverContainerID) })
		gate.releaseClaims()
	} else {
		verificationID = team.App.EnqueueVerification(t, team.Owner, backup.Id)
		agent.start(t, gate.url, credentials)
	}

	verification := waitForVerification(t, team.App, team.Owner, verificationID)
	if scenario.isBroken || scenario.diskCapMb > 0 {
		require.Equal(t, "FAILED", verification.Status, fmt.Sprint(verification.FailMessage))
		assert.Equal(t, 1, verification.AttemptCount)
		require.NotNil(t, verification.FailMessage)
		assert.NotEmpty(t, *verification.FailMessage)
		if scenario.diskCapMb > 0 {
			assert.Contains(t, strings.ToLower(*verification.FailMessage), "disk budget")
		}
	} else {
		requireCompleted(t, verification)
		if scenario.isTimescale {
			var hasSensorTable bool
			var chunkRows int64
			for _, table := range verification.TableStats {
				if table.Name == "sensor_data" {
					hasSensorTable = true
				}
				if strings.HasPrefix(table.SchemaName, "_timescaledb") && strings.HasPrefix(table.Name, "_hyper_") {
					chunkRows += table.RowCount
				}
			}
			assert.True(t, hasSensorTable)
			assert.Positive(t, chunkRows)
		} else {
			seededTableCount := 2
			if scenario.vectorchordIndex != withoutVectorchord {
				seededTableCount = 3
			}
			require.NotNil(t, verification.TableCount)
			assert.Equal(t, seededTableCount, *verification.TableCount)
			require.NotNil(t, verification.SchemaCount)
			assert.Equal(t, 1, *verification.SchemaCount)
			tableRows := map[string]int64{}
			for _, table := range verification.TableStats {
				tableRows[table.Name] = table.RowCount
			}
			assert.Equal(t, int64(3), tableRows["t_a"])
			assert.Equal(t, int64(5), tableRows["t_b"])
			if scenario.vectorchordIndex != withoutVectorchord {
				assert.Equal(t, int64(vectorchordTableRows), tableRows[vectorchordTable])
			}
		}
	}

	requireNoLeftovers(t, engine, credentials.Agent.ID)
	agent.requireNoStockFallback(t)

	if scenario.isBroken {
		details, err := team.Owner.Client.GetVerificationWithResponse(t.Context(), verificationID)
		require.NoError(t, err)
		require.NotNil(t, details.JSON200)
		require.NotNil(t, details.JSON200.FailureDiagnostic)
		assert.Contains(t, details.JSON200.FailureDiagnostic.Output, "pg_restore:")
		assert.False(t, details.JSON200.FailureDiagnostic.IsTruncated)
	}
}

func requireCompleted(t *testing.T, verification apptest.Verification) {
	t.Helper()
	require.Equal(t, "COMPLETED", verification.Status, fmt.Sprint(verification.FailMessage))
	require.NotNil(t, verification.PgRestoreExitCode)
	assert.Zero(t, *verification.PgRestoreExitCode)
	require.NotNil(t, verification.DBSizeBytesAfterRestore)
	assert.Positive(t, *verification.DBSizeBytesAfterRestore)
}
