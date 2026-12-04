package storages_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestUpdateStorage(t *testing.T) {
	t.Parallel()

	t.Run("returns 400 invalid_request and keeps the sub-path when another sub-path is sent", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		localStorage := createStorage(t, tm.owner, apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "Team A",
			Settings:    newLocalSettingsWithSubPath(t, "team-a"),
		})

		response := updateStorage(t, tm.owner, localStorage.Id, apiclient.StorageUpdate{
			Name:     "Team A",
			Settings: newLocalSettingsWithSubPath(t, "team-b"),
		})

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		requireFieldError(t, response.Body, "settings.subPath")
		assert.Equal(t, new("team-a"), getLocalSubPath(t, getStorage(t, tm.owner, localStorage.Id)))
	})

	t.Run("renames a local storage and keeps its sub-path when the same sub-path is sent", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		localStorage := createStorage(t, tm.owner, apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "Team A",
			Settings:    newLocalSettingsWithSubPath(t, "team-a"),
		})

		response := updateStorage(t, tm.owner, localStorage.Id, apiclient.StorageUpdate{
			Name:     "Team A on NFS",
			Settings: newLocalSettingsWithSubPath(t, "team-a"),
		})

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		storedStorage := getStorage(t, tm.owner, localStorage.Id)
		assert.Equal(t, "Team A on NFS", storedStorage.Name)
		assert.Equal(t, new("team-a"), getLocalSubPath(t, storedStorage))
	})

	t.Run("returns 400 invalid_request and keeps the local storage when S3 settings are sent", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		localStorage := tm.createLocalStorage(t, "Local")

		response := updateStorage(t, tm.owner, localStorage.Id, apiclient.StorageUpdate{
			Name: "Now S3",
			Settings: newS3Settings(t, apiclient.S3StorageSettings{
				S3Bucket:    "backups",
				S3AccessKey: new("access"),
				S3SecretKey: new("secret"),
			}),
		})

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		storedStorage := getStorage(t, tm.owner, localStorage.Id)
		assert.Equal(t, "Local", storedStorage.Name)
		_, err := storedStorage.Settings.AsLocalStorageSettings()
		require.NoError(t, err)
		storageType, err := storedStorage.Settings.Discriminator()
		require.NoError(t, err)
		assert.Equal(t, "LOCAL", storageType)
	})

	t.Run("returns 400 invalid_request and keeps the port when an FTP storage gets port 70000", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		ftpStorage := createStorage(t, tm.owner, apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "FTP",
			Settings: newFtpSettings(t, apiclient.FtpStorageSettings{
				Host:     "ftp.example.com",
				Port:     21,
				Username: "backup",
				Password: new("password"),
			}),
		})

		response := updateStorage(t, tm.owner, ftpStorage.Id, apiclient.StorageUpdate{
			Name: "FTP",
			Settings: newFtpSettings(t, apiclient.FtpStorageSettings{
				Host:     "ftp.example.com",
				Port:     70000,
				Username: "backup",
			}),
		})

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		storedFtp, err := getStorage(t, tm.owner, ftpStorage.Id).Settings.AsFtpStorageSettings()
		require.NoError(t, err)
		assert.Equal(t, 21, storedFtp.Port)
	})

	t.Run("returns 400 invalid_request and keeps the name when the name is empty", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		localStorage := tm.createLocalStorage(t, "Local")

		response := updateStorage(t, tm.owner, localStorage.Id, apiclient.StorageUpdate{
			Name:     "",
			Settings: newLocalSettings(t),
		})

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		assert.Equal(t, "Local", getStorage(t, tm.owner, localStorage.Id).Name)
	})
}

func TestCreateInvalidStorage(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name    string
		subPath string
	}{
		{name: "climbs out of the data folder", subPath: "../secret.key"},
		{name: "climbs out from a folder", subPath: "team/../../temp"},
		{name: "is absolute", subPath: "/etc"},
		{name: "has an empty folder name", subPath: "a//b"},
		{name: "ends with a slash", subPath: "a/"},
		{name: "has a dot folder name", subPath: "./a"},
		{name: "has a space", subPath: "team a"},
		{name: "is longer than 255 characters", subPath: strings.Repeat("a", 256)},
		{name: "is the local WAL queue", subPath: "wal-queue"},
		{name: "is inside the local WAL queue", subPath: "wal-queue/backups"},
	} {
		t.Run("returns 400 invalid_request and creates nothing when the local sub-path "+testCase.name,
			func(t *testing.T) {
				t.Parallel()

				tm := newTeam(t)
				dataFolderEntries := listFolderEntries(t, tm.app.GetDataFolder())

				response, err := tm.owner.Client.CreateStorageWithResponse(t.Context(), apiclient.StorageCreate{
					WorkspaceId: tm.workspace.Id,
					Name:        "Local",
					Settings:    newLocalSettingsWithSubPath(t, testCase.subPath),
				})

				require.NoError(t, err)
				requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
					apiclient.ProblemCodeInvalidRequest)
				assert.Empty(t, listStorages(t, tm.owner, tm.workspace.Id))
				assert.Equal(t, dataFolderEntries, listFolderEntries(t, tm.app.GetDataFolder()))
			})
	}

	t.Run("returns 400 invalid_request and creates nothing when the S3 storage has no bucket", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		response, err := tm.owner.Client.CreateStorageWithResponse(t.Context(), apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "Offsite",
			Settings: newS3Settings(t, apiclient.S3StorageSettings{
				S3Bucket:    "",
				S3AccessKey: new("access"),
				S3SecretKey: new("secret"),
			}),
		})

		require.NoError(t, err)
		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		assert.Empty(t, listStorages(t, tm.owner, tm.workspace.Id))
	})

	t.Run("returns 401 unauthenticated without a session", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		response, err := tm.app.NewClient(t).CreateStorageWithResponse(t.Context(), apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "Local",
			Settings:    newLocalSettings(t),
		})

		require.NoError(t, err)
		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
		assert.Empty(t, listStorages(t, tm.owner, tm.workspace.Id))
	})
}

func TestS3StorageClass(t *testing.T) {
	t.Parallel()

	for _, storageClass := range []string{"COLD", "DEEP_ARCHIVE"} {
		t.Run("preserves the class on create and rename when it is "+storageClass, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			s3Settings := apiclient.S3StorageSettings{
				S3Bucket:       "backups",
				S3AccessKey:    new("access"),
				S3SecretKey:    new("secret"),
				S3StorageClass: new(storageClass),
			}
			storage := createStorage(t, tm.owner, apiclient.StorageCreate{
				WorkspaceId: tm.workspace.Id,
				Name:        "Offsite",
				Settings:    newS3Settings(t, s3Settings),
			})

			savedSettings, err := getStorage(t, tm.owner, storage.Id).Settings.AsS3StorageSettings()
			require.NoError(t, err)
			require.NotNil(t, savedSettings.S3StorageClass)
			assert.Equal(t, storageClass, *savedSettings.S3StorageClass)

			rename := updateStorage(t, tm.owner, storage.Id, apiclient.StorageUpdate{
				Name:     "Renamed offsite",
				Settings: newS3Settings(t, savedSettings),
			})
			require.Equal(t, http.StatusOK, rename.StatusCode(), string(rename.Body))
			renamedStorage := getStorage(t, tm.owner, storage.Id)
			assert.Equal(t, "Renamed offsite", renamedStorage.Name)
			renamedSettings, err := renamedStorage.Settings.AsS3StorageSettings()
			require.NoError(t, err)
			require.NotNil(t, renamedSettings.S3StorageClass)
			assert.Equal(t, storageClass, *renamedSettings.S3StorageClass)
		})
	}
}

func TestStorageEnumValidation(t *testing.T) {
	t.Parallel()

	t.Run("returns 400 and creates nothing with an unsupported Azure authentication method", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)

		response, err := tm.owner.Client.CreateStorageWithResponse(t.Context(), apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "Invalid Azure storage",
			Settings: newAzureBlobSettings(t, apiclient.AzureBlobStorageSettings{
				AuthMethod:    "SAS_TOKEN",
				ContainerName: "backups",
			}),
		})

		require.NoError(t, err)
		requireProblem(
			t,
			response.StatusCode(),
			response.Body,
			http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest,
		)
		assert.Empty(t, listStorages(t, tm.owner, tm.workspace.Id))
	})
}
