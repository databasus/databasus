package files

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenFirstStoredFile(t *testing.T) {
	t.Parallel()

	t.Run("opens the first reference when its file opens", func(t *testing.T) {
		t.Parallel()
		files := newTestFiles(t)
		first := files.writeStoredFile(t, "first copy")
		second := files.writeStoredFile(t, "second copy")

		openedContent := files.readFirstStoredFile(t, []StoredFileReference{first, second})

		assert.Equal(t, "first copy", openedContent)
	})

	t.Run("opens the next reference when the file of the first is missing", func(t *testing.T) {
		t.Parallel()
		files := newTestFiles(t)
		missing := StoredFileReference{StorageID: files.createStorage(t), FileName: "missing-" + uuid.NewString()}
		second := files.writeStoredFile(t, "second copy")

		openedContent := files.readFirstStoredFile(t, []StoredFileReference{missing, second})

		assert.Equal(t, "second copy", openedContent)
	})

	t.Run("opens the next reference when the storage of the first is unavailable", func(t *testing.T) {
		t.Parallel()
		files := newTestFiles(t)
		unavailable := files.writeStoredFile(t, "unavailable copy")
		second := files.writeStoredFile(t, "second copy")
		files.locator.unavailableStorages = map[uuid.UUID]error{unavailable.StorageID: errors.New("storage is down")}

		openedContent := files.readFirstStoredFile(t, []StoredFileReference{unavailable, second})

		assert.Equal(t, "second copy", openedContent)
	})

	t.Run("names every reference when none opens", func(t *testing.T) {
		t.Parallel()
		files := newTestFiles(t)
		unavailable := files.writeStoredFile(t, "unavailable copy")
		missing := StoredFileReference{StorageID: files.createStorage(t), FileName: "missing-" + uuid.NewString()}
		storageErr := errors.New("storage is down")
		files.locator.unavailableStorages = map[uuid.UUID]error{unavailable.StorageID: storageErr}

		_, err := OpenFirstStoredFile(t.Context(), files.store, []StoredFileReference{unavailable, missing})

		require.ErrorIs(t, err, storageErr)
		require.ErrorIs(t, err, errFakeFileNotFound)
		for _, reference := range []StoredFileReference{unavailable, missing} {
			assert.Contains(t, err.Error(), reference.FileName)
			assert.Contains(t, err.Error(), reference.StorageID.String())
		}
	})

	t.Run("fails without a reference to open", func(t *testing.T) {
		t.Parallel()
		files := newTestFiles(t)

		_, err := OpenFirstStoredFile(t.Context(), files.store, nil)

		assert.ErrorIs(t, err, ErrNoStoredFileReference)
	})
}

func (f *testFiles) writeStoredFile(t *testing.T, content string) StoredFileReference {
	t.Helper()

	reference := StoredFileReference{StorageID: f.createStorage(t), FileName: "copy-" + uuid.NewString()}
	_, err := f.store.WriteFile(t.Context(), reference, strings.NewReader(content))
	require.NoError(t, err)

	return reference
}

func (f *testFiles) readFirstStoredFile(t *testing.T, references []StoredFileReference) string {
	t.Helper()

	openedFile, err := OpenFirstStoredFile(t.Context(), f.store, references)
	require.NoError(t, err)
	t.Cleanup(func() { _ = openedFile.Close() })

	openedContent, err := io.ReadAll(openedFile)
	require.NoError(t, err)

	return string(openedContent)
}
