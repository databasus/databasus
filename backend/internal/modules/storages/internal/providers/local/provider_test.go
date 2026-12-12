package local

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func TestDeleteFile(t *testing.T) {
	t.Parallel()

	t.Run("keeps the temporary namesake when the write was interrupted", func(t *testing.T) {
		t.Parallel()

		provider, folders := newTestProvider(t)
		fileName := "interrupted"
		stagingPath := filepath.Join(folders.TempFolder, fileName)
		require.NoError(t, os.WriteFile(stagingPath, []byte("partial"), 0o600))

		err := provider.DeleteFile(t.Context(), newFileAccess(fileName))

		require.NoError(t, err)
		assert.FileExists(t, stagingPath)
	})

	t.Run("keeps the temporary namesake when the file was published", func(t *testing.T) {
		t.Parallel()

		provider, folders := newTestProvider(t)
		fileName := "published"
		require.NoError(t, provider.SaveFile(t.Context(), newFileAccess(fileName), strings.NewReader("payload")))

		stagingPath := filepath.Join(folders.TempFolder, fileName)
		require.NoError(t, os.WriteFile(stagingPath, []byte("partial"), 0o600))

		err := provider.DeleteFile(t.Context(), newFileAccess(fileName))

		require.NoError(t, err)
		assert.NoFileExists(t, filepath.Join(folders.DataFolder, fileName))
		assert.FileExists(t, stagingPath)
	})

	t.Run("succeeds when nothing exists", func(t *testing.T) {
		t.Parallel()

		provider, _ := newTestProvider(t)

		err := provider.DeleteFile(t.Context(), newFileAccess("never-written"))

		assert.NoError(t, err)
	})

	t.Run("succeeds when called twice", func(t *testing.T) {
		t.Parallel()

		provider, _ := newTestProvider(t)
		fileName := "twice"
		require.NoError(t, provider.SaveFile(t.Context(), newFileAccess(fileName), strings.NewReader("payload")))
		require.NoError(t, provider.DeleteFile(t.Context(), newFileAccess(fileName)))

		assert.NoError(t, provider.DeleteFile(t.Context(), newFileAccess(fileName)))
	})

	t.Run("returns the filesystem error when the removal is refused", func(t *testing.T) {
		t.Parallel()

		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}

		provider, folders := newTestProvider(t)
		fileName := filepath.Join("locked", "artifact")
		directory := filepath.Join(folders.DataFolder, "locked")
		require.NoError(t, os.MkdirAll(directory, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(folders.DataFolder, fileName), []byte("x"), 0o600))
		require.NoError(t, os.Chmod(directory, 0o500))

		t.Cleanup(func() {
			_ = os.Chmod(directory, 0o755)
		})

		err := provider.DeleteFile(t.Context(), newFileAccess(fileName))

		assert.Error(t, err, "an unconfirmed absence must not be reported as a successful deletion")
	})
}

type readFunc func([]byte) (int, error)

func (read readFunc) Read(buf []byte) (int, error) { return read(buf) }

func TestSaveFile(t *testing.T) {
	t.Parallel()

	t.Run("rejects cancellation before creation without reading", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		source := strings.NewReader("payload")

		require.ErrorIs(t, provider.SaveFile(ctx, newFileAccess("backup"), source), context.Canceled)
		assert.Equal(t, int(source.Size()), source.Len())
		assert.NoFileExists(t, filepath.Join(folders.DataFolder, "backup"))
	})

	t.Run("stops before reading the next chunk on cancellation", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		first := readFunc(func(buf []byte) (int, error) {
			cancel()
			return copy(buf, "first"), io.EOF
		})
		rest := strings.NewReader("last")

		require.ErrorIs(
			t,
			provider.SaveFile(ctx, newFileAccess("backup"), io.MultiReader(first, rest)),
			context.Canceled,
		)
		assert.Equal(t, int(rest.Size()), rest.Len())
		data, err := os.ReadFile(filepath.Join(folders.DataFolder, "backup"))
		require.NoError(t, err)
		assert.Equal(t, "first", string(data))
	})

	// #961: a mounted destination can hold the archive even when the host cannot.
	t.Run("writes to the destination when the temporary volume refuses the file", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		require.NoError(t, os.Mkdir(filepath.Join(folders.TempFolder, "backup"), 0o700))
		require.NoError(t, provider.SaveFile(t.Context(), newFileAccess("backup"), strings.NewReader("payload")))
	})
	t.Run("exposes the first chunk when the source pauses", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		inspect := readFunc(func([]byte) (int, error) {
			content, err := os.ReadFile(filepath.Join(folders.DataFolder, "backup"))
			require.NoError(t, err)
			assert.Equal(t, "first", string(content))
			destination, err := os.ReadDir(folders.DataFolder)
			require.NoError(t, err)
			require.Len(t, destination, 1)
			assert.Equal(t, "backup", destination[0].Name())
			entries, err := os.ReadDir(folders.TempFolder)
			require.NoError(t, err)
			assert.Empty(t, entries)
			return 0, io.EOF
		})
		source := io.MultiReader(strings.NewReader("first"), inspect, strings.NewReader("last"))
		require.NoError(t, provider.SaveFile(t.Context(), newFileAccess("backup"), source))
		content, err := os.ReadFile(filepath.Join(folders.DataFolder, "backup"))
		require.NoError(t, err)
		assert.Equal(t, "firstlast", string(content))
	})
	t.Run("returns a read failure after partial output", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		source := io.MultiReader(strings.NewReader("first"), iotest.ErrReader(io.ErrUnexpectedEOF))
		require.ErrorIs(t, provider.SaveFile(t.Context(), newFileAccess("backup"), source), io.ErrUnexpectedEOF)
		assert.FileExists(t, filepath.Join(folders.DataFolder, "backup"))
	})
	t.Run("preserves the link when the leaf already exists", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		path := filepath.Join(folders.DataFolder, "backup")
		require.NoError(t, os.Symlink("other", path))
		require.ErrorIs(
			t,
			provider.SaveFile(t.Context(), newFileAccess("backup"), strings.NewReader("payload")),
			os.ErrExist,
		)
		link, err := os.Readlink(path)
		require.NoError(t, err)
		assert.Equal(t, "other", link)
	})
	t.Run("publishes the file into the data folder and leaves no staging copy", func(t *testing.T) {
		t.Parallel()

		provider, folders := newTestProvider(t)
		fileName := filepath.Join("nested", "backup")

		require.NoError(t, provider.SaveFile(t.Context(), newFileAccess(fileName), strings.NewReader("payload")))

		openedFile, err := provider.OpenFile(t.Context(), newFileAccess(fileName))
		require.NoError(t, err)

		defer func() { _ = openedFile.Close() }()

		storedContent, err := io.ReadAll(openedFile)
		require.NoError(t, err)
		assert.Equal(t, "payload", string(storedContent))
		assert.NoFileExists(t, filepath.Join(folders.TempFolder, fileName))
	})
}

func TestTestConnection(t *testing.T) {
	t.Parallel()

	t.Run("removes both probes when simultaneous checks share a destination", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		require.NoError(t, os.Chmod(folders.TempFolder, 0o500))
		t.Cleanup(func() { _ = os.Chmod(folders.TempFolder, 0o700) })
		finished := make(chan error, 2)
		for range 2 {
			go func() {
				finished <- provider.TestConnection(t.Context(), providers.Location{Settings: Settings{SubPath: "team"}})
			}()
		}
		for range 2 {
			require.NoError(t, <-finished)
		}
		assert.Empty(t, readFolder(t, filepath.Join(folders.DataFolder, "team")))
	})
	t.Run("succeeds when the temp folder is writable", func(t *testing.T) {
		t.Parallel()

		provider, _ := newTestProvider(t)

		err := provider.TestConnection(t.Context(), providers.Location{StorageID: uuid.New(), Settings: Settings{}})

		assert.NoError(t, err)
	})

	t.Run("creates the storage folder when the temporary folder refuses writes", func(t *testing.T) {
		t.Parallel()

		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}

		provider, folders := newTestProvider(t)
		require.NoError(t, os.Chmod(folders.TempFolder, 0o500))

		t.Cleanup(func() {
			_ = os.Chmod(folders.TempFolder, 0o755)
		})

		err := provider.TestConnection(t.Context(), providers.Location{
			StorageID: uuid.New(), Settings: Settings{SubPath: "team-a"},
		})

		require.NoError(t, err)
		assert.DirExists(t, filepath.Join(folders.DataFolder, "team-a"))
	})
}

func newTestProvider(t *testing.T) (*Provider, providers.LocalFolders) {
	t.Helper()

	folders := providers.LocalFolders{
		TempFolder: filepath.Join(t.TempDir(), "temp"),
		DataFolder: filepath.Join(t.TempDir(), "data"),
	}
	require.NoError(t, os.MkdirAll(folders.TempFolder, 0o755))
	require.NoError(t, os.MkdirAll(folders.DataFolder, 0o755))

	return New(Deps{WrapDestination: nil, Repositories: Repositories{settings: nil}, Folders: folders}), folders
}

func newFileAccess(fileName string) providers.FileAccess {
	return providers.FileAccess{
		StorageID: uuid.New(), Settings: Settings{},
		FileName: fileName,
		Logger:   slog.New(slog.DiscardHandler),
	}
}
