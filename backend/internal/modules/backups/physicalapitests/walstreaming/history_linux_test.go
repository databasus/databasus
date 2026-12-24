package walstreaming_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

type historyRow struct {
	ID              uuid.UUID
	StorageID       uuid.UUID
	FileName        string
	HistoryFilename string
}

func (team *walTeam) getPublishedHistory(t *testing.T) []historyRow {
	t.Helper()

	var histories []historyRow
	team.App.QuerySQL(
		t,
		&histories,
		`SELECT history.id,history_copy.storage_id,history_copy.file_name,history.history_filename
		FROM backups_physical_wal_history_files history
		JOIN backups_physical_wal_history_file_copies history_copy ON history_copy.wal_history_file_id=history.id
		WHERE history.database_id=? AND history.timeline_id=2 AND history_copy.status='STORED'`,
		team.Database.Id,
	)

	return histories
}

func TestPhysicalTimelineHistory(t *testing.T) {
	t.Parallel()

	for _, failure := range []string{"login", "storage", "catalog", "cluster"} {
		t.Run(
			"retains the notification and publishes once after a "+failure+" failure is repaired",
			func(t *testing.T) {
				t.Parallel()

				primary, standby := containers.StartPhysicalPrimaryWithStandby(t, "postgres:17")
				observer := historyObserver{Handler: slog.DiscardHandler, events: make(chan string, 1024)}
				sourceEndpoint := standby
				var clusterProxy *containers.PostgresProxy
				var foreignSource containers.Endpoint
				if failure == "cluster" {
					clusterProxy = containers.StartPostgresProxy(t, standby)
					foreignSource = containers.StartPhysicalPostgres(t, "postgres:17")
					sourceEndpoint = clusterProxy.Endpoint
				}
				team := newWalTeam(t, walTeamSpec{SourceEndpoint: &sourceEndpoint, LogSink: observer})
				team.Source = standby
				var namespace *apptest.StorageNamespace
				var storageProxy *apptest.TruncatingS3
				if failure == "storage" {
					storage := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
					namespace = &storage
					storageProxy = storage.RouteThroughTruncatingS3(t, team.Owner)
					team.StorageID = storage.StorageID
				}

				team.enable(t)
				team.waitForReceiver(t)
				primaryTeam := *team
				primaryTeam.Source = primary
				primarySource := primaryTeam.openSource(t)
				rotateWal(t, primarySource)
				if failure != "cluster" {
					team.App.WaitForPhysicalBackups(t)
					team.App.PausePhysicalJobs(t)
				}

				source := team.openSource(t)

				if failure == "login" {
					_, err := primarySource.Exec(t.Context(), "ALTER ROLE testuser NOLOGIN")
					require.NoError(t, err)

					var roleLSN string
					require.NoError(
						t,
						primarySource.QueryRow(t.Context(), "SELECT pg_current_wal_insert_lsn()::text").Scan(&roleLSN),
					)
					testwait.Until(t, "the login failure replays before promotion", func(ctx context.Context) error {
						var hasReplayed bool
						if err := source.QueryRow(ctx, "SELECT pg_last_wal_replay_lsn()>=$1::pg_lsn", roleLSN).
							Scan(&hasReplayed); err != nil {
							return err
						}

						if !hasReplayed {
							return fmt.Errorf("the role change has not replayed")
						}

						return nil
					})
				}

				if failure == "storage" {
					storageProxy.DenyRequests()
				}

				if failure == "catalog" {
					refuseHistoryCatalogInsert(t, team)
				}

				var isPromoted bool
				require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_promote()").Scan(&isPromoted))
				require.True(t, isPromoted)

				if failure == "cluster" {
					clusterProxy.Route(
						containers.PostgresProxyRoute{SQLDestination: standby, ReplicationDestination: foreignSource},
					)
				}

				historyPath := team.App.GetWalQueueFilePath(team.Database.Id, "00000002.history")
				require.NoError(t, os.WriteFile(historyPath, []byte("untrusted local bytes\n"), 0o600))

				observer.Wait(t, "history upload failed; will retry next tick")
				require.FileExists(t, historyPath)
				require.Empty(t, team.getPublishedHistory(t))

				var abandonedArtifacts []string
				if failure == "catalog" {
					abandonedArtifacts = team.App.ListLocalStorageFiles(t, team.Database.Id.String()+"-HIST-")
					require.NotEmpty(t, abandonedArtifacts)

					testwait.Until(
						t,
						"cleanup deletes the history artifacts of the failed attempts",
						func(context.Context) error {
							team.App.RunJobPass(t, "storage_file_deletion")
							for _, abandonedArtifact := range abandonedArtifacts {
								if team.App.IsLocalStorageFilePresent(t, abandonedArtifact) {
									return fmt.Errorf(
										"the abandoned history artifact %s still exists",
										abandonedArtifact,
									)
								}
							}

							return nil
						},
					)

					team.App.ExecuteSQL(
						t,
						"DROP TRIGGER refuse_history_catalog_insert ON backups_physical_wal_history_files",
					)
				}

				if failure == "login" {
					_, err := source.Exec(t.Context(), "ALTER ROLE testuser LOGIN")
					require.NoError(t, err)
				}

				if failure == "storage" {
					storageProxy.Recover()
				}

				if failure == "cluster" {
					clusterProxy.Route(
						containers.PostgresProxyRoute{SQLDestination: standby, ReplicationDestination: standby},
					)
					team.App.RunJobPass(t, "backups_physical_wal_stream_manager")
				}

				observer.Wait(t, "timeline switch observed via .history")
				testwait.Until(t, "the verified history notification is removed", func(context.Context) error {
					if _, err := os.Stat(historyPath); !os.IsNotExist(err) {
						return fmt.Errorf("notification is still present")
					}

					return nil
				})

				histories := team.getPublishedHistory(t)
				require.Len(t, histories, 1)
				require.Equal(t, team.StorageID, histories[0].StorageID)
				require.Equal(t, "00000002.history", histories[0].HistoryFilename)
				if failure == "catalog" {
					require.NotContains(t, abandonedArtifacts, histories[0].FileName)
				}

				var sourceHistory []byte
				require.NoError(
					t,
					source.QueryRow(t.Context(), "SELECT pg_read_binary_file('pg_wal/00000002.history')").
						Scan(&sourceHistory),
				)
				readArtifact := func(fileName string) []byte {
					if namespace == nil {
						body, err := os.ReadFile(team.App.GetLocalStorageFilePath(fileName))
						require.NoError(t, err)

						return body
					}

					object, err := namespace.Client.GetObject(
						t.Context(),
						namespace.Bucket,
						fileName,
						minio.GetObjectOptions{},
					)
					require.NoError(t, err)
					defer func() { _ = object.Close() }()
					body, err := io.ReadAll(object)
					require.NoError(t, err)

					return body
				}
				decoder, err := zstd.NewReader(nil)
				require.NoError(t, err)
				body, err := decoder.DecodeAll(readArtifact(histories[0].FileName), nil)
				decoder.Close()
				require.NoError(t, err)
				assert.Equal(t, sourceHistory, body)

				require.NoError(t, os.WriteFile(historyPath, []byte("different notification bytes\n"), 0o600))
				observer.Wait(t, "timeline switch observed via .history")
				assert.Equal(t, histories, team.getPublishedHistory(t))
				testwait.Until(
					t,
					"failed history attempts leave the cleanup queue after repair",
					func(context.Context) error {
						team.App.RunJobPass(t, "storage_file_deletion")
						var pendingHistory int
						team.App.QuerySQL(
							t,
							&pendingHistory,
							"SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=? AND file_name LIKE ?",
							team.StorageID,
							team.Database.Id.String()+"-HIST-%",
						)
						if pendingHistory != 0 {
							return fmt.Errorf("%d history files await cleanup", pendingHistory)
						}

						return nil
					},
				)
				assert.Equal(t, []string{histories[0].FileName}, listStoredHistoryFiles(t, team, namespace))
			},
		)
	}
}

// refuseHistoryCatalogInsert makes the catalog commit of the database's history fail after its file
// is written, a failure the API cannot cause.
func refuseHistoryCatalogInsert(t *testing.T, team *walTeam) {
	t.Helper()

	team.App.ExecuteSQL(t, fmt.Sprintf(`CREATE FUNCTION refuse_history_catalog_insert() RETURNS trigger AS $$ BEGIN
		IF NEW.database_id = '%s' THEN RAISE EXCEPTION 'history catalog insert refused by the test'; END IF;
		RETURN NEW; END $$ LANGUAGE plpgsql`, team.Database.Id))
	team.App.ExecuteSQL(
		t,
		`CREATE TRIGGER refuse_history_catalog_insert BEFORE INSERT ON backups_physical_wal_history_files
		FOR EACH ROW EXECUTE FUNCTION refuse_history_catalog_insert()`,
	)
}

// listStoredHistoryFiles lists the history files of the team's database in its storage, a local one
// when namespace is nil.
func listStoredHistoryFiles(t *testing.T, team *walTeam, namespace *apptest.StorageNamespace) []string {
	t.Helper()

	historyPrefix := team.Database.Id.String() + "-HIST-"
	if namespace == nil {
		return team.App.ListLocalStorageFiles(t, historyPrefix)
	}

	fileNames := []string{}
	for storedObject := range namespace.Client.ListObjects(
		t.Context(), namespace.Bucket, minio.ListObjectsOptions{Prefix: historyPrefix, Recursive: true},
	) {
		require.NoError(t, storedObject.Err)
		fileNames = append(fileNames, storedObject.Key)
	}

	return fileNames
}
