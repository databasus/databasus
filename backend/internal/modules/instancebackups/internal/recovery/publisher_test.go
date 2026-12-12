package recovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/privatefiles"
)

func TestInterruptedPublication(t *testing.T) {
	t.Parallel()

	for _, interruption := range []struct {
		name              string
		shouldFailRestart bool
		interrupt         func(t *testing.T, startup *Startup, journal Journal)
	}{
		{
			name: "finishes a publication stopped right after it was recorded",
			interrupt: func(t *testing.T, startup *Startup, journal Journal) {
				t.Helper()
				recordPublishing(t, startup, journal)
			},
		},
		{
			shouldFailRestart: true,
			name:              "finishes publication after a failed restart following the internal database switch",
			interrupt: func(t *testing.T, startup *Startup, journal Journal) {
				t.Helper()
				recordPublishing(t, startup, journal)
				require.NoError(t, startup.publisher.swapDatabasesOnce(t.Context(), journal))
			},
		},
		{
			name: "finishes a publication stopped after the key was installed",
			interrupt: func(t *testing.T, startup *Startup, journal Journal) {
				t.Helper()
				recordPublishing(t, startup, journal)

				require.NoError(t, startup.publisher.swapDatabasesOnce(t.Context(), journal))
				installStagedKey(t, startup, journal)
			},
		},
		{
			name: "releases what a publication stopped after recording completion left behind",
			interrupt: func(t *testing.T, startup *Startup, journal Journal) {
				t.Helper()
				recordPublishing(t, startup, journal)

				require.NoError(t, startup.publisher.swapDatabasesOnce(t.Context(), journal))
				keyContent := installStagedKey(t, startup, journal)
				require.NoError(t, startup.journal.Write(startup.publisher.recordCompletion(journal, hashBytes(keyContent))))
			},
		},
	} {
		t.Run(interruption.name, func(t *testing.T) {
			t.Parallel()
			source := newSourceArchive(t)
			initializedTarget := newInitializedTarget(t)
			startup := initializedTarget.newStartup(t, source)
			journal := prepareStartupImportBeforePublication(t, startup, source)
			operationID := journal.Operation.ID
			originalKey := initializedTarget.readKey(t)
			interruption.interrupt(t, startup, journal)
			if interruption.shouldFailRestart {
				require.Equal(t, originalKey, initializedTarget.readKey(t))
				initializedTarget.checkFailedRestart(t, operationID)
			}

			consoleErr := CheckConsoleStartup(initializedTarget.journal, initializedTarget.secretKeyPath)
			if initializedTarget.readJournal(t).IsPublicationUnfinished() {
				require.ErrorIs(t, consoleErr, ErrPublicationUnfinished)
			}
			err := initializedTarget.newStartup(t, sourceArchive{}).OpenForServer(t.Context())

			require.NoError(t, err)
			archiveSha256, err := hashFile(source.path)
			require.NoError(t, err)
			finishedJournal := initializedTarget.readJournal(t)
			assert.Equal(t, []string{sourceWorkspaceName}, initializedTarget.listWorkspaceNames(t))
			assert.Equal(t, source.keyContent, initializedTarget.readKey(t))
			assert.Equal(t, &operationID, initializedTarget.getRecoveredByOperationID(t))
			assert.Equal(t, []string{archiveSha256}, finishedJournal.ConsumedStartupArchives)
			assert.Equal(t, int64(1), finishedJournal.PublicationGeneration)
			assert.Nil(t, finishedJournal.Operation)
			assert.Empty(t, initializedTarget.listRecoveryDatabases(t))
			assertNoOperationFiles(t, initializedTarget)
			input, err := os.ReadFile(source.keyPath)
			require.NoError(t, err)
			assert.Equal(t, source.keyContent, input)
			assert.Equal(t, journal.Operation.ArchiveSha256, archiveSha256)
		})
	}

	t.Run("discards an imported operation whose apply was never accepted", func(t *testing.T) {
		t.Parallel()
		source := newSourceArchive(t)
		initializedTarget := newInitializedTarget(t)
		generatedKey := initializedTarget.readKey(t)
		prepareStartupImportBeforePublication(t, initializedTarget.newStartup(t, source), source)

		err := initializedTarget.newStartup(t, sourceArchive{}).OpenForServer(t.Context())

		require.NoError(t, err)
		assertTargetUnchanged(t, initializedTarget, generatedKey)
		assert.Empty(t, initializedTarget.readJournal(t).ConsumedStartupArchives)
	})

	t.Run("publishes an imported operation whose apply was accepted", func(t *testing.T) {
		t.Parallel()
		source := newSourceArchive(t)
		initializedTarget := newInitializedTarget(t)
		startup := initializedTarget.newStartup(t, source)
		journal := prepareStartupImportBeforePublication(t, startup, source)
		journal.Operation.Origin = OriginUpload
		journal.Operation.IsApplyAccepted = true
		require.NoError(t, startup.journal.Write(journal))

		err := initializedTarget.newStartup(t, sourceArchive{}).OpenForServer(t.Context())

		require.NoError(t, err)
		assert.Equal(t, []string{sourceWorkspaceName}, initializedTarget.listWorkspaceNames(t))
		assert.Equal(t, source.keyContent, initializedTarget.readKey(t))
		assert.Empty(t, initializedTarget.readJournal(t).ConsumedStartupArchives)
	})
}

func TestPublishedState(t *testing.T) {
	t.Parallel()

	t.Run("keeps an upload import current when the consumed startup archive stays configured", func(t *testing.T) {
		t.Parallel()
		source := newSourceArchive(t)
		uploadedSource := newSourceArchiveWith(
			t,
			archiveSpec{release: testRelease, bundleDigest: "", workspaceName: "Uploaded"},
		)
		recoveredTarget := newFreshTarget(t)
		require.NoError(t, recoveredTarget.newStartup(t, source).OpenForServer(t.Context()))
		publishAsUpload(t, recoveredTarget, uploadedSource)

		err := recoveredTarget.newStartup(t, source).OpenForServer(t.Context())

		require.NoError(t, err)
		archiveSha256, err := hashFile(source.path)
		require.NoError(t, err)
		journal := recoveredTarget.readJournal(t)
		assert.Equal(t, []string{"Uploaded"}, recoveredTarget.listWorkspaceNames(t))
		assert.Equal(t, uploadedSource.keyContent, recoveredTarget.readKey(t))
		assert.Equal(t, []string{archiveSha256}, journal.ConsumedStartupArchives)
		assert.Equal(t, OriginUpload, journal.LastCompleted.Origin)
		assert.Equal(t, int64(2), journal.PublicationGeneration)
	})

	t.Run("refuses to start when the key file is not the one published with the database", func(t *testing.T) {
		t.Parallel()
		source := newSourceArchive(t)
		recoveredTarget := newFreshTarget(t)
		require.NoError(t, recoveredTarget.newStartup(t, source).OpenForServer(t.Context()))
		require.NoError(
			t,
			os.WriteFile(recoveredTarget.secretKeyPath, []byte(uuid.NewString()+uuid.NewString()), 0o600),
		)

		serverErr := recoveredTarget.newStartup(t, sourceArchive{}).OpenForServer(t.Context())
		consoleErr := CheckConsoleStartup(recoveredTarget.journal, recoveredTarget.secretKeyPath)

		require.ErrorIs(t, serverErr, ErrPublishedKeyMismatch)
		require.ErrorIs(t, consoleErr, ErrPublishedKeyMismatch)
	})
}

func recordPublishing(t *testing.T, startup *Startup, journal Journal) {
	t.Helper()

	journal.Operation.Phase = PhasePublishing
	require.NoError(t, startup.journal.Write(journal))
}

func installStagedKey(t *testing.T, startup *Startup, journal Journal) []byte {
	t.Helper()

	keyContent, err := os.ReadFile(startup.directory.getStagedKeyPath(journal.Operation.ID))
	require.NoError(t, err)
	require.NoError(t, privatefiles.Write(startup.secretKeyPath, keyContent))

	return keyContent
}

// publishAsUpload stands in for a confirmed UI import: the same staging and publication with the
// upload origin.
func publishAsUpload(t *testing.T, tg target, source sourceArchive) {
	t.Helper()

	startup := tg.newStartup(t, source)
	journal := prepareStartupImportBeforePublication(t, startup, source)
	journal.Operation.Origin = OriginUpload
	journal.Operation.IsApplyAccepted = true
	require.NoError(t, startup.journal.Write(journal))

	_, err := startup.publisher.Publish(t.Context(), journal)
	require.NoError(t, err)
}

func (tg target) checkFailedRestart(t *testing.T, operationID uuid.UUID) {
	t.Helper()
	directory := tg.getDirectory()
	require.Equal(t, &operationID, tg.getRecoveredByOperationID(t))
	originalKey := tg.readKey(t)
	stagedPath := directory.getStagedKeyPath(operationID)
	staged, err := os.ReadFile(stagedPath)
	require.NoError(t, err)

	abandoned := filepath.Join(directory.getOperationPath(operationID), ".pending-abandoned")
	require.NoError(t, os.WriteFile(abandoned, []byte("partial"), 0o600))
	sibling := tg.secretKeyPath + ".tmp"
	require.NoError(t, os.WriteFile(sibling, []byte("operator"), 0o600))
	originalSibling, err := os.Stat(sibling)
	require.NoError(t, err)
	t.Cleanup(func() {
		siblingInfo, err := os.Stat(sibling)
		require.NoError(t, err)
		require.True(t, os.SameFile(originalSibling, siblingInfo))
		content, err := os.ReadFile(sibling)
		require.NoError(t, err)
		assert.Equal(t, "operator", string(content))
	})

	failedStart := tg.newStartup(t, sourceArchive{})
	failedStart.publisher.server.User = "missing_" + uuid.NewString()
	require.ErrorContains(t, failedStart.OpenForServer(t.Context()), "connect to the internal database server")

	pending := tg.readJournal(t)
	require.NotNil(t, pending.Operation)
	require.Equal(t, PhasePublishing, pending.Operation.Phase)
	require.Equal(t, operationID, pending.Operation.ID)
	require.Zero(t, pending.PublicationGeneration)
	require.Equal(t, originalKey, tg.readKey(t))
	retained, err := os.ReadFile(stagedPath)
	require.NoError(t, err)
	require.Equal(t, staged, retained)
}
