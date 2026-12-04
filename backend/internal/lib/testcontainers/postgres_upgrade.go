package containers

import (
	"context"
	"fmt"
	"io"
	"net/netip"
	"testing"

	"github.com/jackc/pgx/v5"
	dockercontainer "github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"

	"databasus-backend/internal/lib/testwait"
)

const upgradablePostgresImageRepository = "databasus-test-pg-upgrade"

// UpgradablePostgres is a physical PostgreSQL 17 source that a test can upgrade in place to
// PostgreSQL 18 with pg_upgrade. Both clusters run in one container and listen on the same port,
// so Endpoint keeps reaching the server across the upgrade.
type UpgradablePostgres struct {
	Endpoint  Endpoint
	container testcontainers.Container
}

// StartUpgradablePostgres boots the PostgreSQL 17 cluster with the settings of StartPhysicalPostgres:
// the logical wal_level, WAL summaries, WAL senders and slots and the pg_hba replication rule. Its
// data checksums stay off, as in the official image.
func StartUpgradablePostgres(t *testing.T) *UpgradablePostgres {
	t.Helper()

	image := buildFixtureImage(t, fixtureImage{
		Fixture:       "pg_upgrade",
		Repository:    upgradablePostgresImageRepository,
		PostgresImage: "postgres:18",
	})

	shouldRunInit := true
	request := testcontainers.ContainerRequest{
		Image:        image,
		ExposedPorts: []string{postgresPort},
		Env:          postgresEnv(),
		Tmpfs:        map[string]string{"/var/lib/postgresql": physicalDataDirTmpfsOptions},
		Labels:       withTestRunLabel(t, nil),
		// The init process reaps the PostgreSQL 17 postmaster after the upgrade stops it.
		HostConfigModifier: func(host *dockercontainer.HostConfig) {
			host.Init = &shouldRunInit
			for port, bindings := range host.PortBindings {
				for index := range bindings {
					bindings[index].HostIP = netip.MustParseAddr(loopbackIP)
				}
				host.PortBindings[port] = bindings
			}
		},
		WaitingFor: wait.ForAll(
			wait.ForLog("databasus-pg-upgrade: PostgreSQL 17 is ready").WithStartupTimeout(postgresStartupTimeout),
			wait.ForListeningPort(postgresPort),
		),
	}

	container, err := testcontainers.GenericContainer(
		t.Context(),
		testcontainers.GenericContainerRequest{ContainerRequest: request, Started: true},
	)
	if container != nil {
		t.Cleanup(func() {
			if t.Failed() {
				logContainerOutputTail(t, container, image)
			}

			if terminateErr := container.Terminate(
				context.WithoutCancel(t.Context()),
				testcontainers.StopTimeout(0),
			); terminateErr != nil {
				t.Logf("failed to terminate %s container: %v", image, terminateErr)
			}
		})
	}
	require.NoError(t, err, "start PostgreSQL upgrade fixture")

	return &UpgradablePostgres{Endpoint: endpointOf(t, container, postgresPort), container: container}
}

// UpgradeToPostgres18 stops the PostgreSQL 17 cluster cleanly, upgrades it with pg_upgrade and
// starts the PostgreSQL 18 cluster on the same port with the same settings. pg_upgrade gives the
// new cluster its own system identifier and timeline 1, and carries no replication slots over.
func (fixture *UpgradablePostgres) UpgradeToPostgres18(t *testing.T) {
	t.Helper()

	code, output, err := fixture.container.Exec(
		t.Context(),
		[]string{"upgrade-to-postgres-18"},
		tcexec.Multiplexed(),
		tcexec.WithUser("postgres"),
	)
	require.NoError(t, err)
	body, err := io.ReadAll(output)
	require.NoError(t, err)
	require.Zero(t, code, "upgrade PostgreSQL 17 to 18:\n%s", body)
}

// Connect opens a superuser connection to the test database once the server accepts it.
func (fixture *UpgradablePostgres) Connect(t *testing.T) *pgx.Conn {
	t.Helper()

	var connection *pgx.Conn
	testwait.Until(t, "upgradable PostgreSQL accepts SQL connections", func(ctx context.Context) error {
		var err error
		connection, err = pgx.Connect(
			ctx,
			fmt.Sprintf(
				"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable connect_timeout=3",
				fixture.Endpoint.Host,
				fixture.Endpoint.Port,
				PostgresUsername,
				PostgresPassword,
				PostgresDatabase,
			),
		)

		return err
	})

	t.Cleanup(func() { _ = connection.Close(context.WithoutCancel(t.Context())) })

	return connection
}
