package recovery

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPublishAccepted(t *testing.T) {
	t.Parallel()

	t.Run("publishes the accepted upload after the application drains", func(t *testing.T) {
		t.Parallel()
		source := newSourceArchive(t)
		uploadTarget := newUploadTarget(t)
		preparedRecovery := uploadTarget.uploadAndPrepare(t, newUploadParts(t, source.path, source.keyContent))
		uploadTarget.acceptApply(t)

		err := uploadTarget.newStartup(t, sourceArchive{}).PublishAccepted(t.Context(), true)

		require.NoError(t, err)
		journal := uploadTarget.readJournal(t)
		assert.Nil(t, journal.Operation)
		require.NotNil(t, journal.LastCompleted)
		assert.Equal(t, preparedRecovery.ID, journal.LastCompleted.OperationID)
		assert.Equal(t, source.keyContent, uploadTarget.readKey(t))
		assert.Equal(t, []string{sourceWorkspaceName}, uploadTarget.listWorkspaceNames(t))
		assert.Equal(t, &preparedRecovery.ID, uploadTarget.getRecoveredByOperationID(t))
	})

	t.Run(
		"ends the recovery as QUIESCENCE_FAILED and changes nothing when the drain did not finish",
		func(t *testing.T) {
			t.Parallel()
			source := newSourceArchive(t)
			uploadTarget := newUploadTarget(t)
			activeKey := uploadTarget.readKey(t)
			preparedRecovery := uploadTarget.uploadAndPrepare(t, newUploadParts(t, source.path, source.keyContent))
			uploadTarget.acceptApply(t)

			err := uploadTarget.newStartup(t, sourceArchive{}).PublishAccepted(t.Context(), false)

			require.NoError(t, err)
			requireQuiescenceFailure(t, uploadTarget, preparedRecovery.ID.String())
			assert.Equal(t, activeKey, uploadTarget.readKey(t))
			assert.Empty(t, uploadTarget.listWorkspaceNames(t))
		},
	)

	t.Run("keeps a prepared recovery when apply has not been accepted", func(t *testing.T) {
		t.Parallel()
		source := newSourceArchive(t)
		uploadTarget := newUploadTarget(t)
		preparedRecovery := uploadTarget.uploadAndPrepare(t, newUploadParts(t, source.path, source.keyContent))

		err := uploadTarget.newStartup(t, sourceArchive{}).PublishAccepted(t.Context(), true)

		require.NoError(t, err)
		journal := uploadTarget.readJournal(t)
		require.NotNil(t, journal.Operation)
		assert.Equal(t, preparedRecovery.ID, journal.Operation.ID)
		assert.Equal(t, PhaseImported, journal.Operation.Phase)
		assert.Empty(t, uploadTarget.listWorkspaceNames(t))
	})
}

// acceptApply records an accepted apply as Service.Apply does after root admin's proof.
func (ut uploadTarget) acceptApply(t *testing.T) {
	t.Helper()

	journalStore := ut.journal
	journal, err := journalStore.Read()
	require.NoError(t, err)
	require.NotNil(t, journal.Operation)

	journal.Operation.IsApplyAccepted = true
	require.NoError(t, journalStore.Write(journal))
}

func requireQuiescenceFailure(t *testing.T, uploadTarget uploadTarget, operationID string) {
	t.Helper()

	journal := uploadTarget.readJournal(t)
	assert.Nil(t, journal.Operation)
	require.NotNil(t, journal.LastEnded)
	assert.Equal(t, operationID, journal.LastEnded.OperationID.String())
	require.NotNil(t, journal.LastEnded.Failure)
	assert.Equal(t, FailureQuiescenceFailed, *journal.LastEnded.Failure)
	assert.Empty(t, uploadTarget.listRecoveryDatabases(t))
	assert.Contains(t, uploadTarget.getLogs(), "the accepted recovery was not published")
}
