package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app"
	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/config"
	"databasus-backend/internal/lib/testdb"
	"databasus-backend/internal/lib/testwait"
)

const targetRootPassword = "target-root-password-123"

//nolint:paralleltest // Each scenario sets the process environment the server loads its settings from.
func TestServeUntilStopped(t *testing.T) {
	t.Run("publishes an accepted recovery and serves the recovered instance without a restart",
		func(t *testing.T) {
			source := newRecoverySource(t)
			target := startRebuildingServer(t, newOperatorHost(t), testdb.Open(t))
			targetRoot, _ := target.signUp(t)
			recoveryID := target.prepareRecovery(t, targetRoot, source)

			applyResponse := applyTargetRecovery(t, targetRoot, recoveryID)
			restoredRoot := target.waitForSignIn(
				t,
				signInCredentials{email: source.rootEmail, password: apptest.TestPassword},
			)

			require.Equal(t, http.StatusAccepted, applyResponse.StatusCode(), string(applyResponse.Body))
			assert.Equal(t, http.StatusUnauthorized, getStatusCode(t, targetRoot))
			status := getRecoveryStatus(t, restoredRoot)
			require.NotNil(t, status.Recovery)
			assert.Equal(t, recoveryID, status.Recovery.Id)
			assert.Equal(t, apiclient.InstanceRecoveryStatusCOMPLETED, status.Recovery.Status)
			assert.Equal(t, source.masterKey, target.readMasterKey(t))
			target.requireServing(t)

			target.restart(t)
			restartedRoot := target.waitForSignIn(
				t,
				signInCredentials{email: source.rootEmail, password: apptest.TestPassword},
			)
			restarted := getRecoveryStatus(t, restartedRoot)
			require.NotNil(t, restarted.Recovery)
			assert.Equal(t, recoveryID, restarted.Recovery.Id)
			assert.Equal(t, apiclient.InstanceRecoveryStatusCOMPLETED, restarted.Recovery.Status)
		})

	t.Run("resumes the original installation when an active request exceeds the drain deadline",
		func(t *testing.T) {
			source := newRecoverySource(t)
			target := startRebuildingServer(t, newOperatorHost(t), testdb.Open(t))
			targetRoot, targetEmail := target.signUp(t)
			targetKey := target.readMasterKey(t)
			recoveryID := target.prepareRecovery(t, targetRoot, source)
			release := target.holdSignInRequest(t)

			applyResponse := applyTargetRecovery(t, targetRoot, recoveryID)
			failedRecovery := waitForRecoveryStatus(t, targetRoot, recoveryID, apiclient.InstanceRecoveryStatusFAILED)

			require.Equal(t, http.StatusAccepted, applyResponse.StatusCode(), string(applyResponse.Body))
			release()
			require.Equal(t, recoveryID, failedRecovery.Id)
			require.NotNil(t, failedRecovery.Failure)
			assert.Equal(t, apiclient.InstanceRecoveryFailureQUIESCENCEFAILED, *failedRecovery.Failure)
			resumedRoot := target.waitForSignIn(t, signInCredentials{email: targetEmail, password: targetRootPassword})
			retry := applyTargetRecovery(t, resumedRoot, recoveryID)
			require.Equal(t, http.StatusConflict, retry.StatusCode(), string(retry.Body))
			require.NotNil(t, retry.ApplicationproblemJSON409)
			assert.Equal(t, apiclient.ProblemCodeRecoveryNotReady, retry.ApplicationproblemJSON409.Code)
			assert.Nil(t, getRecoveryStatus(t, resumedRoot).Recovery, "a failed apply leaves no completed recovery")
			assert.Equal(t, targetKey, target.readMasterKey(t))
			target.requireServing(t)
		})
}

// recoverySource is a Databasus backup file made through the API of another instance, and that
// instance's master key, kept apart from it as the owner keeps them.
type recoverySource struct {
	archive   []byte
	masterKey []byte
	rootEmail string
}

func newRecoverySource(t *testing.T) recoverySource {
	t.Helper()

	return makeRecoverySource(t, nil)
}

func makeRecoverySource(t *testing.T, setup func(apptest.Session, uuid.UUID, uuid.UUID)) recoverySource {
	t.Helper()
	sourceApp := apptest.New(t)
	rootAdmin := sourceApp.CreateAdmin(t)
	workspace := apptest.CreateWorkspace(t, rootAdmin, "Recovered workspace")
	storageID := sourceApp.CreateLocalStorage(t, rootAdmin, workspace.Id)

	if setup != nil {
		setup(rootAdmin, workspace.Id, storageID)
	}

	settings, err := rootAdmin.Client.GetInstanceBackupSettingsWithResponse(t.Context())
	require.NoError(t, err)
	require.NotNil(t, settings.JSON200)
	selection := *settings.JSON200
	selection.SelectedStorageIds = []uuid.UUID{storageID}
	updated, err := rootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), selection)
	require.NoError(t, err)
	require.NotNil(t, updated.JSON200, string(updated.Body))

	sourceApp.RunJobPass(t, "instancebackups_backup_production")
	sourceApp.RunJobPass(t, "instancebackups_copy_delivery")

	backups, err := rootAdmin.Client.ListInstanceBackupsWithResponse(t.Context(), nil)
	require.NoError(t, err)
	require.NotNil(t, backups.JSON200)
	require.Len(t, backups.JSON200.Items, 1)
	storedBackup := backups.JSON200.Items[0]
	require.Len(t, storedBackup.Copies, 1)

	token, err := rootAdmin.Client.CreateInstanceBackupDownloadTokenWithResponse(t.Context(), storedBackup.Id,
		apiclient.InstanceBackupDownloadTokenCreate{CopyId: storedBackup.Copies[0].Id})
	require.NoError(t, err)
	require.NotNil(t, token.JSON201, string(token.Body))
	download, err := sourceApp.NewClient(t).DownloadInstanceBackupWithResponse(t.Context(),
		&apiclient.DownloadInstanceBackupParams{Token: token.JSON201.Token})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, download.StatusCode())

	return recoverySource{archive: download.Body, masterKey: sourceApp.ReadMasterKeyFile(t), rootEmail: rootAdmin.Email}
}

type serverAPI struct {
	address string
}

// rebuildingServer runs serveUntilStopped in the test process on a free port, as main does.
type rebuildingServer struct {
	serverAPI
	environment *app.Environment
	exitCodes   chan int
	stop        func()
}

func startRebuildingServer(t *testing.T, host operatorHost, databaseDsn string) *rebuildingServer {
	t.Helper()

	server := newRebuildingServer(t, host, databaseDsn)
	server.start(t)
	return server
}

func newRebuildingServer(t *testing.T, host operatorHost, databaseDsn string) *rebuildingServer {
	t.Helper()
	t.Setenv("ENV_MODE", "production")
	t.Setenv("DATABASE_DSN", databaseDsn)
	t.Setenv("IS_DISABLE_ANONYMOUS_TELEMETRY", "true")

	rootDirectory := filepath.Dir(host.dataDirectory)

	environment, err := app.LoadEnvironment(t.Context(), config.LoadSpec{
		IsDatabaseRequired:       true,
		RootDirectory:            rootDirectory,
		PublishedDatabaseDsnPath: filepath.Join(rootDirectory, "never-published"),
	})
	require.NoError(t, err)

	return &rebuildingServer{environment: environment, serverAPI: serverAPI{getFreeAddress(t)}}
}

func (s *rebuildingServer) start(t *testing.T) {
	t.Helper()

	require.NoError(t, app.OpenServerLifecycle(t.Context(), s.environment))

	serveCtx, stopServing := context.WithCancel(context.WithoutCancel(t.Context()))
	exitCodes := make(chan int, 1)

	go func() {
		exitCodes <- serveUntilStopped(serveCtx, s.environment, s.address)
	}()

	var stopOnce sync.Once
	s.exitCodes = exitCodes
	s.stop = func() {
		stopOnce.Do(func() {
			stopServing()
			assert.Equal(t, 0, <-exitCodes)
		})
	}
	t.Cleanup(s.stop)

	requireVersionAnswers(t, s.address)
}

func (s *rebuildingServer) restart(t *testing.T) {
	t.Helper()

	s.stop()
	s.start(t)
}

func (s *rebuildingServer) requireServing(t *testing.T) {
	t.Helper()

	assert.Empty(t, s.exitCodes, "serveUntilStopped returned after the rebuild")
	requireVersionAnswers(t, s.address)
}

func (s serverAPI) newClient(t *testing.T, options ...apiclient.ClientOption) *apiclient.ClientWithResponses {
	t.Helper()

	return apiclient.New(t, "http://"+s.address, options...)
}

func (s serverAPI) signUp(t *testing.T) (*apiclient.ClientWithResponses, string) {
	t.Helper()

	email := apptest.NewTestEmail("target-root")
	response, err := s.newClient(t).SignUpWithResponse(t.Context(), apiclient.SignUpRequest{
		Email:                    openapi_types.Email(email),
		Password:                 new(targetRootPassword),
		Name:                     "Target root",
		CloudflareTurnstileToken: nil,
	})
	require.NoError(t, err)
	require.NotNil(t, response.JSON201, string(response.Body))

	return s.newClient(t, apiclient.WithSessionCookie(apiclient.GetSessionToken(t, response.HTTPResponse))), email
}

// A 100 Continue response proves the handler started reading the incomplete request.
func (s *rebuildingServer) holdSignInRequest(t *testing.T) func() {
	t.Helper()

	var dialer net.Dialer
	connection, err := dialer.DialContext(t.Context(), "tcp", s.address)
	require.NoError(t, err)
	release := sync.OnceFunc(func() { require.NoError(t, connection.Close()) })
	t.Cleanup(release)
	require.NoError(t, connection.SetDeadline(time.Now().Add(2*time.Minute)))

	_, err = fmt.Fprintf(connection, "POST /api/v1/sessions HTTP/1.1\r\nHost: %s\r\n"+
		"Expect: 100-continue\r\nContent-Type: application/json\r\nContent-Length: 2\r\n\r\n", s.address)
	require.NoError(t, err)
	response, err := http.ReadResponse(bufio.NewReader(connection), nil)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	require.Equal(t, http.StatusContinue, response.StatusCode)

	return release
}

type signInCredentials struct {
	email    string
	password string
}

func (s serverAPI) waitForSignIn(t *testing.T, credentials signInCredentials) *apiclient.ClientWithResponses {
	t.Helper()

	var sessionToken string

	testwait.Until(t, "the root admin to sign in after rebuild", func(ctx context.Context) error {
		response, err := s.newClient(t).SignInWithResponse(ctx, apiclient.SignInRequest{
			Email:                    credentials.email,
			Password:                 new(credentials.password),
			CloudflareTurnstileToken: nil,
		})
		if err != nil {
			return err
		}

		if response.JSON200 == nil {
			return fmt.Errorf("sign-in answered %d", response.StatusCode())
		}

		sessionCookie, isSet := apiclient.GetSessionCookie(response.HTTPResponse)
		if !isSet {
			return fmt.Errorf("sign-in set no session cookie: %s", response.Body)
		}

		sessionToken = sessionCookie.Value

		return nil
	})

	return s.newClient(t, apiclient.WithSessionCookie(sessionToken))
}

func (s serverAPI) prepareRecovery(
	t *testing.T,
	root *apiclient.ClientWithResponses,
	source recoverySource,
) uuid.UUID {
	t.Helper()

	contentType, body := newRecoveryUploadBody(t, source)

	response, err := root.CreateInstanceRecoveryWithBodyWithResponse(t.Context(), contentType, body)
	require.NoError(t, err)
	require.NotNil(t, response.JSON202, string(response.Body))

	waitForRecoveryStatus(t, root, response.JSON202.Id, apiclient.InstanceRecoveryStatusREADY)

	return response.JSON202.Id
}

func (s *rebuildingServer) readMasterKey(t *testing.T) []byte {
	t.Helper()

	masterKey, err := os.ReadFile(s.environment.Config.SecretKeyPath)
	require.NoError(t, err)

	return masterKey
}

func newRecoveryUploadBody(t *testing.T, source recoverySource) (string, *bytes.Buffer) {
	t.Helper()

	var body bytes.Buffer

	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("masterKey", string(source.masterKey)))
	archiveWriter, err := writer.CreateFormFile("archive", "databasus.dbbackup")
	require.NoError(t, err)
	_, err = archiveWriter.Write(source.archive)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	return writer.FormDataContentType(), &body
}

func applyTargetRecovery(
	t *testing.T,
	root *apiclient.ClientWithResponses,
	recoveryID uuid.UUID,
) *apiclient.ApplyInstanceRecoveryResponse {
	t.Helper()

	response, err := root.ApplyInstanceRecoveryWithResponse(t.Context(), recoveryID, apiclient.InstanceRecoveryApply{
		IsReplacementConfirmed: true,
		Code:                   nil,
	})
	require.NoError(t, err)

	return response
}

func waitForRecoveryStatus(
	t *testing.T,
	root *apiclient.ClientWithResponses,
	recoveryID uuid.UUID,
	expectedStatus apiclient.InstanceRecoveryStatus,
) apiclient.InstanceRecovery {
	t.Helper()

	var observedRecovery apiclient.InstanceRecovery

	testwait.Until(t, "the recovery to become "+string(expectedStatus), func(ctx context.Context) error {
		response, err := root.GetInstanceRecoveryWithResponse(ctx, recoveryID)
		if err != nil {
			return err
		}

		if response.JSON200 == nil {
			return fmt.Errorf("the recovery answered %d", response.StatusCode())
		}

		if response.JSON200.Status == apiclient.InstanceRecoveryStatusFAILED &&
			expectedStatus != response.JSON200.Status {
			t.Fatalf("recovery failed: %s", response.Body)
		}
		if response.JSON200.Status != expectedStatus {
			return fmt.Errorf("the recovery is %s", response.JSON200.Status)
		}

		observedRecovery = *response.JSON200

		return nil
	})

	return observedRecovery
}

func getRecoveryStatus(t *testing.T, root *apiclient.ClientWithResponses) apiclient.InstanceBackupStatus {
	t.Helper()

	response, err := root.GetInstanceBackupStatusWithResponse(t.Context())
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))

	return *response.JSON200
}

func getStatusCode(t *testing.T, root *apiclient.ClientWithResponses) int {
	t.Helper()

	response, err := root.GetInstanceBackupStatusWithResponse(t.Context())
	require.NoError(t, err)

	return response.StatusCode()
}

func getFreeAddress(t *testing.T) string {
	t.Helper()

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	return address
}
