package apptest_test

import (
	"context"
	"encoding/json"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/mailer"
	"databasus-backend/internal/lib/privatefiles"
)

type telemetryReceiver struct {
	mutex      sync.Mutex
	reports    []map[string]any
	userAgents []string
	status     int
}

func (r *telemetryReceiver) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	var report map[string]any
	if request.Method != http.MethodPost || request.Header.Get("Content-Type") != "application/json" {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := json.NewDecoder(request.Body).Decode(&report); err != nil {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.reports = append(r.reports, report)
	r.userAgents = append(r.userAgents, request.UserAgent())
	writer.WriteHeader(r.status)
}

func (r *telemetryReceiver) getReports() []map[string]any {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]map[string]any(nil), r.reports...)
}

func (r *telemetryReceiver) getUserAgents() []string {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return append([]string(nil), r.userAgents...)
}

func newTelemetryReceiver(t *testing.T) (*telemetryReceiver, apptest.Option) {
	t.Helper()
	receiver := &telemetryReceiver{status: http.StatusOK}
	server := httptest.NewServer(receiver)
	t.Cleanup(server.Close)
	return receiver, apptest.WithTelemetry(apptest.TelemetrySettings{ReceiverURL: server.URL})
}

func requireReportFields(t *testing.T, report map[string]any) {
	t.Helper()
	require.ElementsMatch(
		t,
		[]string{
			"installationType",
			"hasBeenInstalledByAi",
			"hasIssuedApiToken",
			"hasApiTokenBeenUsedByAi",
			"hasApiTokenBeenUsedByMcp",
			"isEmailConfigured",
			"isInstanceBackupEnabled",
			"instanceID",
			"appVersion",
			"os",
			"arch",
			"installedAt",
			"userCount",
			"databases",
			"storages",
			"notifiers",
			"verificationAgents",
		},
		slices.Collect(maps.Keys(report)),
	)
}

func TestTelemetry(t *testing.T) {
	t.Parallel()
	t.Run("reports token usage after deletion", func(t *testing.T) {
		t.Parallel()
		receiver, telemetry := newTelemetryReceiver(t)
		application := apptest.New(t, telemetry)
		application.RunJobPass(t, "telemetry_ping")
		admin := application.CreateAdmin(t)
		token := apiclient.CreateAPIToken(t, admin.Client).JSON201
		client := apiclient.New(t, application.URL, apiclient.WithBearer(token.Token))

		advanceDayAndCheckUsageReport := func(index int) {
			application.Clock.Advance(25 * time.Hour)
			application.RunJobPass(t, "telemetry_ping")

			reports := receiver.getReports()
			require.Len(t, reports, index+1)
			assert.Equal(t, true, reports[index]["hasIssuedApiToken"])
			assert.Equal(t, index >= 1, reports[index]["hasApiTokenBeenUsedByMcp"])
			assert.Equal(t, index >= 2, reports[index]["hasApiTokenBeenUsedByAi"])
		}

		list, err := client.ListApiTokensWithResponse(t.Context(), nil)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, list.StatusCode())

		connection := application.ConnectMCP(t, token.Token)
		invalid := apiclient.CreateApiTokenJSONRequestBody{Name: ""}

		failed := connection.Invoke(
			t,
			"api_write",
			apptest.MCPArguments{"operationId": "createApiToken", "body": invalid},
		)
		require.Equal(t, http.StatusBadRequest, failed.Status)

		advanceDayAndCheckUsageReport(0)

		reply := connection.Invoke(t, "api_read", apptest.MCPArguments{"operationId": "listApiTokens"})
		require.Equal(t, http.StatusOK, reply.Status)

		advanceDayAndCheckUsageReport(1)

		markAI := func(_ context.Context, request *http.Request) error {
			request.Header.Set("X-Databasus-Client", "ai")
			return nil
		}

		deleted, err := client.DeleteApiTokenWithResponse(t.Context(), token.Id, markAI)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, deleted.StatusCode())

		advanceDayAndCheckUsageReport(2)
	})

	t.Run("reports enablement independently of retained backups and database destinations", func(t *testing.T) {
		t.Parallel()
		receiver, telemetry := newTelemetryReceiver(t)
		application := apptest.New(t, apptest.WithEveryStorageDatabasusBackups(), telemetry)
		admin := application.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, admin, "private")
		application.RunJobPass(t, "telemetry_ping")
		var privateStorageIDs []uuid.UUID
		check := func(isEnabled bool) {
			count := len(receiver.getReports())
			application.Clock.Advance(25 * time.Hour)
			application.RunJobPass(t, "telemetry_ping")
			reports := receiver.getReports()
			require.Len(t, reports, count+1)
			require.Equal(t, isEnabled, reports[count]["isInstanceBackupEnabled"])
			requireReportFields(t, reports[count])
			encoded, err := json.Marshal(reports[count])
			require.NoError(t, err)
			require.NotContains(t, string(encoded), "private-")
			for _, id := range privateStorageIDs {
				require.NotContains(t, string(encoded), id.String())
			}
		}
		check(true)
		localID := application.CreateLocalStorage(t, admin, workspace.Id)
		otherID := application.CreateLocalStorage(t, admin, workspace.Id)
		privateStorageIDs = []uuid.UUID{localID, otherID}
		databaseID := application.InsertSqliteDatabase(t, workspace.Id)
		apptest.SaveBackupConfigWithStorages(t, admin, databaseID, localID)
		response, err := admin.Client.GetInstanceBackupSettingsWithResponse(t.Context())
		require.NoError(t, err)
		settings := *response.JSON200
		save := func() {
			updated, err := admin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
			require.NoError(t, err)
			require.NotNil(t, updated.JSON200, string(updated.Body))
		}
		settings.ExcludedStorageIds = []uuid.UUID{localID, otherID}
		save()
		check(true)
		settings.ShouldBackUpEveryStorage = false
		settings.SelectedStorageIds = []uuid.UUID{localID, otherID}
		save()
		check(true)
		settings.SelectedStorageIds = []uuid.UUID{localID}
		save()
		application.RunJobPass(t, "instancebackups_backup_production")
		application.RunJobPass(t, "instancebackups_copy_delivery")
		history := func() uuid.UUID {
			backups, err := admin.Client.ListInstanceBackupsWithResponse(t.Context(), nil)
			require.NoError(t, err)
			require.NotEmpty(t, backups.JSON200.Items)
			backup := backups.JSON200.Items[0]
			require.Equal(t, apiclient.InstanceBackupStatusValueCOMPLETED, backup.Status)
			return backup.Id
		}
		retainedID := history()
		check(true)
		namespace := apptest.CreateStorageNamespace(t, admin, workspace.Id)
		namespace.MakeUnavailable(t, admin)
		privateStorageIDs = append(privateStorageIDs, namespace.StorageID)
		settings.SelectedStorageIds = []uuid.UUID{namespace.StorageID}
		save()
		application.RunJobPass(t, "instancebackups_backup_production")
		application.RunJobPass(t, "instancebackups_copy_delivery")
		backups, err := admin.Client.ListInstanceBackupsWithResponse(t.Context(), nil)
		require.NoError(t, err)
		require.NotEmpty(t, backups.JSON200.Items)
		copies := backups.JSON200.Items[0].Copies
		require.Len(t, copies, 1)
		require.Equal(t, &namespace.StorageID, copies[0].StorageId)
		require.Equal(t, apiclient.InstanceBackupCopyStatusRETRYING, copies[0].Status)
		require.NotEmpty(t, copies[0].LastError)
		check(true)
		settings.SelectedStorageIds = []uuid.UUID{}
		save()
		check(false)
		remaining, err := admin.Client.ListInstanceBackupsWithResponse(t.Context(), nil)
		require.NoError(t, err)
		require.True(t, slices.ContainsFunc(remaining.JSON200.Items, func(backup apiclient.InstanceBackup) bool {
			return backup.Id == retainedID && backup.Status == apiclient.InstanceBackupStatusValueCOMPLETED
		}))
	})

	for _, scenario := range []struct {
		name                      string
		isConfigured, hasNotifier bool
	}{
		{"both", true, true}, {"system only", true, false}, {"notifier only", false, true}, {"neither", false, false},
	} {
		t.Run("reports mail settings without probing SMTP for "+scenario.name, func(t *testing.T) {
			t.Parallel()
			var network net.ListenConfig
			listener, err := network.Listen(t.Context(), "tcp", "127.0.0.1:0")
			require.NoError(t, err)
			t.Cleanup(func() { _ = listener.Close() })
			address, ok := listener.Addr().(*net.TCPAddr)
			require.True(t, ok)
			var connections atomic.Int64
			go func() {
				for {
					conn, err := listener.Accept()
					if err != nil {
						return
					}
					connections.Add(1)
					_ = conn.Close()
				}
			}()
			option := apptest.WithoutMailServer()
			if scenario.isConfigured {
				option = apptest.WithInstanceMailServer(
					mailer.Settings{
						Host:     "127.0.0.1",
						Port:     address.Port,
						Security: mailer.SecurityNone,
						From:     "mail@example.com",
						Username: "private-smtp-user",
						Password: "private-smtp-password",
					},
				)
			}
			receiver, telemetry := newTelemetryReceiver(t)
			application := apptest.New(t, option, telemetry)
			admin := application.CreateAdmin(t)
			if scenario.hasNotifier {
				workspace := apptest.CreateWorkspace(t, admin, "private mail")
				var settings apiclient.NotifierSettings
				require.NoError(
					t,
					settings.FromEmailNotifierSettings(
						apiclient.EmailNotifierSettings{
							Type:        apiclient.EmailNotifierSettingsTypeEMAIL,
							Security:    apiclient.SmtpSecurityNONE,
							SmtpHost:    "localhost",
							SmtpPort:    2525,
							TargetEmail: "private@example.com",
						},
					),
				)
				apptest.CreateNotifier(t, admin, workspace.Id, settings)
			}
			settings, err := admin.Client.GetInstanceSettingsWithResponse(t.Context())
			require.NoError(t, err)
			require.Equal(t, scenario.isConfigured, settings.JSON200.IsEmailConfigured)
			application.RunJobPass(t, "telemetry_ping")
			application.Clock.Advance(time.Minute)
			application.RunJobPass(t, "telemetry_ping")
			reports := receiver.getReports()
			require.Len(t, reports, 1)
			require.Equal(t, scenario.isConfigured, reports[0]["isEmailConfigured"])
			require.Zero(t, connections.Load())
			requireReportFields(t, reports[0])
			encoded, err := json.Marshal(reports[0])
			require.NoError(t, err)
			for _, value := range []string{"127.0.0.1", "mail@example.com", "private-smtp-user", "private-smtp-password", "private@example.com", "localhost", ":" + strconv.Itoa(address.Port), ":2525"} {
				require.NotContains(t, string(encoded), value)
			}
		})
	}

	t.Run("delivers anonymous api state after warmup and reuses its identity", func(t *testing.T) {
		t.Parallel()

		receiver := &telemetryReceiver{status: http.StatusAccepted}
		server := httptest.NewServer(receiver)
		t.Cleanup(server.Close)
		identityPath := filepath.Join(t.TempDir(), "instance.json")
		var instanceID any
		var installedAt any
		for _, installationType := range []string{"server-x64-docker", "server-x64-helm"} {
			t.Run("reports after application starts", func(t *testing.T) {
				application := apptest.New(
					t,
					apptest.WithInstallationType(installationType),
					apptest.WithTelemetry(
						apptest.TelemetrySettings{ReceiverURL: server.URL, IdentityPath: identityPath},
					),
				)
				admin := application.CreateAdmin(t)
				workspace := apptest.CreateWorkspace(t, admin, "private workspace")
				application.CreateLocalStorage(t, admin, workspace.Id)

				var storageSettings apiclient.StorageSettings
				require.NoError(t, storageSettings.FromS3StorageSettings(apiclient.S3StorageSettings{
					Type: apiclient.S3StorageSettingsTypeS3, S3Bucket: "private-bucket",
					S3AccessKey: new("private-access"), S3SecretKey: new("private-secret"),
				}))
				apptest.CreateStorage(t, admin, workspace.Id, storageSettings)
				application.CreateLocalStorage(t, admin, workspace.Id)

				var notifierSettings apiclient.NotifierSettings
				require.NoError(t, notifierSettings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
					Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
					WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
					WebhookUrl:         "http://localhost/private-destination",
					Headers:            []apiclient.WebhookHeader{},
					AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
				}))
				apptest.CreateNotifier(t, admin, workspace.Id, notifierSettings)
				require.NoError(t, notifierSettings.FromEmailNotifierSettings(apiclient.EmailNotifierSettings{
					Type:     apiclient.EmailNotifierSettingsTypeEMAIL,
					Security: apiclient.SmtpSecurityNONE, SmtpHost: "localhost", SmtpPort: 2525,
					TargetEmail: "private-recipient@example.com",
				}))
				apptest.CreateNotifier(t, admin, workspace.Id, notifierSettings)

				initialCount := len(receiver.getReports())
				application.RunJobPass(t, "telemetry_ping")
				application.Clock.Advance(time.Minute - time.Nanosecond)
				application.RunJobPass(t, "telemetry_ping")
				assert.Len(t, receiver.getReports(), initialCount)
				if initialCount == 0 {
					assert.NoFileExists(t, identityPath)
				}
				application.Clock.Advance(time.Nanosecond)
				application.RunJobPass(t, "telemetry_ping")

				reports := receiver.getReports()
				require.Len(t, reports, initialCount+1)
				report := reports[initialCount]
				requireReportFields(t, report)
				assert.Equal(t, installationType, report["installationType"])
				assert.Equal(t, false, report["isInstanceBackupEnabled"])
				assert.Equal(t, true, report["isEmailConfigured"])
				assert.InDelta(t, 1, report["userCount"], 0)
				assert.Equal(t, []any{"LOCAL", "LOCAL", "S3"}, report["storages"])
				assert.Equal(t, []any{"EMAIL", "WEBHOOK"}, report["notifiers"])
				assert.Equal(
					t,
					"Databasus-Telemetry/"+getTestVersion(t, application),
					receiver.getUserAgents()[initialCount],
				)
				assert.Equal(t, []any{}, report["databases"])
				if instanceID != nil {
					assert.Equal(t, instanceID, report["instanceID"])
					assert.Equal(t, installedAt, report["installedAt"])
				}

				instanceID = report["instanceID"]
				installedAt = "2020-01-01"
				encoded, err := json.Marshal(report)
				require.NoError(t, err)
				assert.NotContains(t, string(encoded), "private workspace")
				assert.NotContains(t, string(encoded), admin.Token)
				assert.NotContains(t, string(encoded), "private-")

				require.NoError(t, privatefiles.ValidateFile(identityPath))
				persistedIdentity, err := json.Marshal(map[string]any{
					"instanceID": instanceID, "installedAt": installedAt,
				})
				require.NoError(t, err)
				require.NoError(t, os.WriteFile(identityPath, persistedIdentity, 0o600))
			})
		}
	})
	t.Run("reports empty arrays and omits user count when no user exists", func(t *testing.T) {
		t.Parallel()

		receiver := &telemetryReceiver{status: http.StatusOK}
		server := httptest.NewServer(receiver)
		t.Cleanup(server.Close)
		identityPath := filepath.Join(t.TempDir(), "instance.json")
		application := apptest.New(
			t,
			apptest.WithTelemetry(apptest.TelemetrySettings{ReceiverURL: server.URL, IdentityPath: identityPath}),
		)
		application.RunJobPass(t, "telemetry_ping")
		application.Clock.Advance(time.Minute)
		application.RunJobPass(t, "telemetry_ping")
		reports := receiver.getReports()
		require.Len(t, reports, 1)
		assert.NotContains(t, reports[0], "userCount")
		assert.Equal(t, false, reports[0]["hasBeenInstalledByAi"])
		assert.Equal(t, false, reports[0]["hasIssuedApiToken"])
		assert.Equal(t, false, reports[0]["hasApiTokenBeenUsedByAi"])
		assert.Equal(t, false, reports[0]["hasApiTokenBeenUsedByMcp"])
		for _, collection := range []string{"databases", "storages", "notifiers", "verificationAgents"} {
			assert.Equal(t, []any{}, reports[0][collection])
		}
		assert.Equal(t, application.Clock.Now().UTC().Format("2006-01-02"), reports[0]["installedAt"])
	})

	t.Run("sends nothing when reporting is disabled", func(t *testing.T) {
		t.Parallel()

		receiver := &telemetryReceiver{status: http.StatusOK}
		server := httptest.NewServer(receiver)
		t.Cleanup(server.Close)
		identityPath := filepath.Join(t.TempDir(), "never-created.json")
		application := apptest.New(
			t,
			apptest.WithTelemetry(apptest.TelemetrySettings{ReceiverURL: server.URL, IdentityPath: identityPath}),
			apptest.WithoutTelemetry(),
		)
		application.ExecuteSQL(t, "ALTER TABLE instancebackups_configs RENAME TO inaccessible_settings")
		application.ExecuteSQL(t, "ALTER TABLE storages RENAME TO inaccessible_storages")
		application.RunJobPass(t, "telemetry_ping")
		application.Clock.Advance(48 * time.Hour)
		application.RunJobPass(t, "telemetry_ping")
		apiclient.CreateAPIToken(t, application.CreateAdmin(t).Client)

		var hasFlags bool
		application.QuerySQL(t, &hasFlags, "SELECT EXISTS (SELECT FROM telemetry)")
		assert.False(t, hasFlags)
		assert.Empty(t, receiver.getReports())
		assert.NoFileExists(t, identityPath)
	})
	t.Run("preserves corrupt identity when a report is due", func(t *testing.T) {
		t.Parallel()

		receiver := &telemetryReceiver{status: http.StatusNoContent}
		server := httptest.NewServer(receiver)
		t.Cleanup(server.Close)
		identityPath := filepath.Join(t.TempDir(), "instance.json")
		require.NoError(t, os.WriteFile(identityPath, []byte("corrupt"), 0o600))
		application := apptest.New(
			t,
			apptest.WithTelemetry(apptest.TelemetrySettings{ReceiverURL: server.URL, IdentityPath: identityPath}),
		)
		application.RunJobPass(t, "telemetry_ping")
		application.Clock.Advance(time.Minute)
		application.RunJobPass(t, "telemetry_ping")
		assert.Empty(t, receiver.getReports())
		identity, err := os.ReadFile(identityPath)
		require.NoError(t, err)
		assert.Equal(t, "corrupt", string(identity))
	})
}

func TestTelemetryIdentityFailures(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"unreadable directory", "unwritable parent"} {
		t.Run("skips reporting when identity has an "+scenario, func(t *testing.T) {
			t.Parallel()

			receiver := &telemetryReceiver{status: http.StatusOK}
			server := httptest.NewServer(receiver)
			t.Cleanup(server.Close)
			identityPath := filepath.Join(t.TempDir(), "identity.json")
			if scenario == "unreadable directory" {
				require.NoError(t, os.Mkdir(identityPath, 0o700))
			} else {
				parentPath := filepath.Join(t.TempDir(), "file")
				require.NoError(t, os.WriteFile(parentPath, []byte("occupied"), 0o600))
				identityPath = filepath.Join(parentPath, "identity.json")
			}
			application := apptest.New(
				t,
				apptest.WithTelemetry(apptest.TelemetrySettings{ReceiverURL: server.URL, IdentityPath: identityPath}),
			)
			application.RunJobPass(t, "telemetry_ping")
			application.Clock.Advance(time.Minute)
			application.RunJobPass(t, "telemetry_ping")
			assert.Empty(t, receiver.getReports())
			version, err := application.NewClient(t).GetVersionWithResponse(t.Context())
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, version.StatusCode())
		})
	}
}
