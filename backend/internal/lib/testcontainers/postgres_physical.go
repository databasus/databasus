package containers

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

// physicalPrimaryAlias is the network alias the standby resolves its primary by. Both containers
// must share a user-defined network for DNS by alias — the default bridge resolves no names.
const physicalPrimaryAlias = "databasus-primary"

// physicalStandbySlotName is the physical replication slot the standby creates on the primary to
// pin WAL until it has streamed it. Distinct from the databasus_* slots Databasus manages on the
// node it backs up.
const physicalStandbySlotName = "databasus_test_standby"

// physicalDataDirTmpfsOptions sizes the tmpfs for physical containers well above the generic
// logical size: a replication source retains WAL (wal_keep_size plus a slot that pins every
// streamed segment until the uploader commits it), and a WAL-stream test forces a 16 MB segment
// per rotation, so the data dir can briefly hold hundreds of MB of un-recycled WAL. The 512m
// logical default fills mid-test and the source crashes with "No space left on device".
const physicalDataDirTmpfsOptions = "rw,size=2g"

type physicalPostgresOptions struct {
	shouldSummarizeWal            bool
	shouldSummarizeStandbyWal     bool
	shouldEnableFullPageWrites    bool
	shouldCreateTablespace        bool
	shouldOmitReplicationHbaEntry bool
	shouldSpreadCheckpoints       bool
	shouldDisableAutovacuum       bool
	shouldOmitSlotWalLimit        bool
	commandLineSlotWalLimit       string
	maxConnections                int
	maxWorkerProcesses            int
	maxPreparedTransactions       int
	maxWalSenders                 int
	walKeepSizeMB                 int
	serverCertificate             *ServerCertificate
}

// PhysicalPostgresOption tunes a physical source container away from its replication-ready default.
type PhysicalPostgresOption func(*physicalPostgresOptions)

// WithoutSummarizer starts the cluster with summarize_wal=off, so an incremental pre-flight reaches
// the SUMMARIZER_OFF fallback deterministically.
func WithoutSummarizer() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldSummarizeWal = false }
}

// WithoutStandbySummarizer keeps summarize_wal on for the primary and turns it off for the standby
// of a replication pair, the way a node set up without WAL summaries is promoted. It is written to
// the standby's postgresql.auto.conf, so ALTER SYSTEM can turn it on later.
func WithoutStandbySummarizer() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldSummarizeStandbyWal = false }
}

// WithTablespace pre-creates a custom tablespace at first boot so the pre-flight rejects the cluster
// because physical backups do not support custom tablespaces (spec physical-backups/backup-method).
func WithTablespace() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldCreateTablespace = true }
}

// WithoutReplicationHbaEntry omits the "host replication" pg_hba line, leaving only the image's
// default "host all all all" rule. Such a cluster accepts ordinary and logical-replication
// connections but refuses physical replication — the mode pg_basebackup / pg_receivewal actually use.
func WithoutReplicationHbaEntry() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldOmitReplicationHbaEntry = true }
}

func WithWalKeepSize(megabytes int) PhysicalPostgresOption {
	return func(options *physicalPostgresOptions) { options.walKeepSizeMB = megabytes }
}

// WithoutSlotWalLimit starts the source with max_slot_wal_keep_size=-1, the PostgreSQL default, so
// creating or saving a physical database on it is refused for the missing limit.
func WithoutSlotWalLimit() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldOmitSlotWalLimit = true }
}

// WithCommandLineSlotWalLimit passes max_slot_wal_keep_size with -c instead of writing it to
// postgresql.auto.conf. A command-line value outranks that file, so ALTER SYSTEM still succeeds on
// such a source, but a reload never applies its value.
func WithCommandLineSlotWalLimit(value string) PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) {
		o.shouldOmitSlotWalLimit = true
		o.commandLineSlotWalLimit = value
	}
}

// WithMaxConnections runs the source with a raised max_connections so a restored cluster booted at
// the image default (100) must pick up the primary's higher value to replay WAL - the recovery
// "insufficient parameter settings" case.
func WithMaxConnections(connections int) PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.maxConnections = connections }
}

// WithMaxWorkerProcesses raises max_worker_processes above the image default, which WAL replay
// also requires of the restored cluster.
func WithMaxWorkerProcesses(processes int) PhysicalPostgresOption {
	return func(options *physicalPostgresOptions) { options.maxWorkerProcesses = processes }
}

func WithMaxPreparedTransactions(transactions int) PhysicalPostgresOption {
	return func(options *physicalPostgresOptions) { options.maxPreparedTransactions = transactions }
}

// WithMaxWalSenders caps the cluster's WAL sender slots so a test can hold all of them and observe
// what a further replication connection, or a probe that must not need one, does at the limit.
func WithMaxWalSenders(walSenders int) PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.maxWalSenders = walSenders }
}

// A promotion only requests its checkpoint, so on a node carrying dirty buffers that request stays
// outstanding for the length of a test and pg_control_checkpoint() keeps answering the pre-failover
// timeline — the stale reading a timeline probe must not trust. The completion target is pinned so
// the pacing does not depend on the image's default.
func WithCheckpointsSpreadOverAnHour() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldSpreadCheckpoints = true }
}

// WithServerCertificate turns TLS on with a certificate from a test authority, for tests that verify
// the server as libpq's verify-full does.
func WithServerCertificate(certificate ServerCertificate) PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.serverCertificate = &certificate }
}

// WithoutAutovacuum keeps autovacuum's transactions out of the WAL, so a test can rely on a segment
// holding only the transactions it ran itself.
func WithoutAutovacuum() PhysicalPostgresOption {
	return func(o *physicalPostgresOptions) { o.shouldDisableAutovacuum = true }
}

// allowReplicationInitScript appends the pg_hba replication rule at first boot. "host all all" does
// not cover replication connections, so pg_basebackup / pg_receivewal need this explicit line.
func allowReplicationInitScript() testcontainers.ContainerFile {
	body := "#!/bin/bash\nset -e\n" +
		`echo "host replication all all scram-sha-256" >> "$PGDATA/pg_hba.conf"` + "\n"

	return testcontainers.ContainerFile{
		Reader:            strings.NewReader(body),
		ContainerFilePath: "/docker-entrypoint-initdb.d/02_allow_replication.sh",
		FileMode:          0o755,
	}
}

// createTablespaceInitScript pre-creates the custom_ts tablespace at first boot. The directory sits
// in /tmp because the init script runs as postgres, and the data directory's parent is a tmpfs that
// inherits the image's mode for /var/lib/postgresql, which recent images no longer make writable.
func createTablespaceInitScript() testcontainers.ContainerFile {
	body := "#!/bin/bash\nset -e\n" +
		"mkdir -p /tmp/custom_tablespace_dir\n" +
		`psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-SQL` + "\n" +
		"  CREATE TABLESPACE custom_ts LOCATION '/tmp/custom_tablespace_dir';\n" +
		"SQL\n"

	return testcontainers.ContainerFile{
		Reader:            strings.NewReader(body),
		ContainerFilePath: "/docker-entrypoint-initdb.d/01_create_tablespace.sh",
		FileMode:          0o755,
	}
}

// getServerCertificateFiles moves the key into the data directory at first boot, because PostgreSQL
// refuses a key that the postgres user does not own with mode 0600, which a copied file cannot have.
func getServerCertificateFiles(certificate ServerCertificate) []testcontainers.ContainerFile {
	body := "#!/bin/bash\nset -e\n" +
		`cp /tmp/databasus-tls/server.crt /tmp/databasus-tls/server.key "$PGDATA/"` + "\n" +
		`chmod 600 "$PGDATA/server.key"` + "\n" +
		`echo "ssl = on" >> "$PGDATA/postgresql.conf"` + "\n"

	return []testcontainers.ContainerFile{
		{
			Reader:            strings.NewReader(certificate.CertificatePEM),
			ContainerFilePath: "/tmp/databasus-tls/server.crt",
			FileMode:          0o644,
		},
		{
			Reader:            strings.NewReader(certificate.KeyPEM),
			ContainerFilePath: "/tmp/databasus-tls/server.key",
			FileMode:          0o644,
		},
		{
			Reader:            strings.NewReader(body),
			ContainerFilePath: "/docker-entrypoint-initdb.d/03_enable_tls.sh",
			FileMode:          0o755,
		},
	}
}

func physicalPostgresCmd(opts physicalPostgresOptions) []string {
	// pg_basebackup from a standby refuses a cluster whose WAL was generated with full_page_writes=off
	// ("backup ... is corrupt"), so the replication-pair callers turn it on; single-node sources keep
	// it off for the throwaway-durability speedup.
	fullPageWrites := "full_page_writes=off"
	if opts.shouldEnableFullPageWrites {
		fullPageWrites = "full_page_writes=on"
	}

	maxWalSenders := 10
	if opts.maxWalSenders > 0 {
		maxWalSenders = opts.maxWalSenders
	}

	cmd := []string{
		"-c", "fsync=off", "-c", fullPageWrites, "-c", "synchronous_commit=off",
		"-c", "wal_level=logical",
		"-c", fmt.Sprintf("max_wal_senders=%d", maxWalSenders),
		"-c", "max_replication_slots=10", "-c", fmt.Sprintf("wal_keep_size=%dMB", opts.walKeepSizeMB),
	}
	if opts.maxConnections > 0 {
		cmd = append(cmd, "-c", fmt.Sprintf("max_connections=%d", opts.maxConnections))
	}

	if opts.maxWorkerProcesses > 0 {
		cmd = append(cmd, "-c", fmt.Sprintf("max_worker_processes=%d", opts.maxWorkerProcesses))
	}

	if opts.maxPreparedTransactions > 0 {
		cmd = append(cmd, "-c", fmt.Sprintf("max_prepared_transactions=%d", opts.maxPreparedTransactions))
	}

	if opts.shouldSpreadCheckpoints {
		cmd = append(cmd, "-c", "checkpoint_timeout=1h", "-c", "checkpoint_completion_target=0.9")
	}

	if opts.shouldDisableAutovacuum {
		cmd = append(cmd, "-c", "autovacuum=off")
	}

	if opts.commandLineSlotWalLimit != "" {
		cmd = append(cmd, "-c", "max_slot_wal_keep_size="+opts.commandLineSlotWalLimit)
	}

	return cmd
}

// StartPhysicalPostgres boots a replication-capable PostgreSQL source from image (e.g. "postgres:17"):
// the logical wal_level, WAL senders/slots and a pg_hba replication rule that pg_basebackup and
// pg_receivewal require, on top of the throwaway-server durability flags.
func StartPhysicalPostgres(t *testing.T, image string, opts ...PhysicalPostgresOption) Endpoint {
	t.Helper()

	return start(t, physicalPostgresRequest(image, resolvePhysicalPostgresOptions(opts)), postgresPort)
}

// StartPhysicalPostgresContainer boots the source StartPhysicalPostgres describes and keeps its
// container, for tests that change the server while it runs.
func StartPhysicalPostgresContainer(t *testing.T, image string, opts ...PhysicalPostgresOption) ContainerHandle {
	t.Helper()

	return startContainer(t, physicalPostgresRequest(image, resolvePhysicalPostgresOptions(opts)), postgresPort)
}

// The database publishes no ports and the bastion does, so a tunnel is the only way in — a direct
// route would keep the tunnel tests green after the tunnel stopped being used.
func StartPhysicalPostgresBehindSSHBastion(
	t *testing.T,
	image string,
	opts ...PhysicalPostgresOption,
) BastionedDatabase {
	t.Helper()

	networkName := StartNetwork(t)
	bastion := StartSSHBastionContainerOnNetwork(t, networkName)

	req := physicalPostgresRequest(image, resolvePhysicalPostgresOptions(opts))
	// postgresReady resolves the published host port, and this container has none.
	req.WaitingFor = wait.ForLog("database system is ready to accept connections").
		WithOccurrence(2).WithStartupTimeout(postgresStartupTimeout)

	placement := NetworkPlacement{NetworkName: networkName, Alias: bastionedPhysicalPostgresAlias}
	startUnpublished(t, req, placement)

	return BastionedDatabase{
		Bastion:          bastion.Endpoint,
		BastionContainer: bastion.Container,
		Database:         Endpoint{Host: placement.Alias, Port: getPortNumber(postgresPort)},
	}
}

func resolvePhysicalPostgresOptions(opts []PhysicalPostgresOption) physicalPostgresOptions {
	options := physicalPostgresOptions{shouldSummarizeWal: true, shouldSummarizeStandbyWal: true, walKeepSizeMB: 512}
	for _, apply := range opts {
		apply(&options)
	}

	return options
}

func physicalPostgresRequest(image string, options physicalPostgresOptions) testcontainers.ContainerRequest {
	var files []testcontainers.ContainerFile
	if hasWalSummarizer(image) {
		files = append(files, summarizerInitScript(options.shouldSummarizeWal))
	}

	if !options.shouldOmitSlotWalLimit {
		files = append(files, slotWalLimitInitScript())
	}

	if !options.shouldOmitReplicationHbaEntry {
		files = append(files, allowReplicationInitScript())
	}
	if options.shouldCreateTablespace {
		files = append(files, createTablespaceInitScript())
	}

	if options.serverCertificate != nil {
		files = append(files, getServerCertificateFiles(*options.serverCertificate)...)
	}

	return testcontainers.ContainerRequest{
		Image:        image,
		ExposedPorts: []string{postgresPort},
		Env:          postgresEnv(),
		Cmd:          physicalPostgresCmd(options),
		Files:        files,
		Tmpfs:        map[string]string{postgresDataDir(image): physicalDataDirTmpfsOptions},
		WaitingFor:   postgresReady(),
	}
}

// StartPhysicalPrimaryWithStandby boots a replication-capable primary and a streaming standby that
// clones it with pg_basebackup over a shared network, returning both endpoints (primary first).
// Promoting the standby (PromoteStandby) bumps its timeline while the postmaster stays up, so a
// pg_receivewal already streaming from it observes the switch and fetches the new timeline's
// .history file — the failover path issue #643 regressed. The network and both containers are torn
// down with the test.
func StartPhysicalPrimaryWithStandby(
	t *testing.T,
	image string,
	opts ...PhysicalPostgresOption,
) (Endpoint, Endpoint) {
	t.Helper()

	pair := StartPhysicalReplicationPair(t, image, opts...)

	return pair.Primary.Endpoint, pair.Standby.Endpoint
}

// PhysicalReplicationPair is a primary and its streaming standby with their containers, for
// scenarios that stop a node to prove a later step needs nothing from it.
type PhysicalReplicationPair struct {
	Primary ContainerHandle
	Standby ContainerHandle
}

// StartPhysicalReplicationPair boots the pair StartPhysicalPrimaryWithStandby describes.
func StartPhysicalReplicationPair(
	t *testing.T,
	image string,
	opts ...PhysicalPostgresOption,
) PhysicalReplicationPair {
	t.Helper()

	options := resolvePhysicalPostgresOptions(opts)

	// A base backup taken on the standby requires full_page_writes — force it on for both nodes.
	options.shouldEnableFullPageWrites = true

	replicationNetwork, err := newLabelledNetwork(t)
	if err != nil {
		t.Fatalf("failed to create replication test network: %v", err)
	}
	t.Cleanup(func() { _ = replicationNetwork.Remove(context.WithoutCancel(t.Context())) })

	primary := startPhysicalPrimaryContainerOnNetwork(t, image, options, replicationNetwork.Name)
	standby := startPhysicalStandbyContainerOnNetwork(
		t,
		physicalStandbySpec{
			Image:         image,
			Options:       options,
			NetworkName:   replicationNetwork.Name,
			UpstreamAlias: physicalPrimaryAlias,
		},
	)

	return PhysicalReplicationPair{Primary: primary, Standby: standby}
}

func StartPhysicalCascadingStandbys(t *testing.T, image string) (Endpoint, Endpoint, Endpoint) {
	t.Helper()

	options := resolvePhysicalPostgresOptions(nil)
	options.shouldEnableFullPageWrites = true
	replicationNetwork, err := newLabelledNetwork(t)
	if err != nil {
		t.Fatalf("create cascading replication network: %v", err)
	}
	t.Cleanup(func() { _ = replicationNetwork.Remove(context.WithoutCancel(t.Context())) })
	primary := startPhysicalPrimaryOnNetwork(t, image, options, replicationNetwork.Name)
	standby := startPhysicalStandbyOnNetwork(
		t,
		physicalStandbySpec{
			Image:         image,
			Options:       options,
			NetworkName:   replicationNetwork.Name,
			UpstreamAlias: physicalPrimaryAlias,
			Alias:         "cascade-source",
		},
	)
	cascading := startPhysicalStandbyOnNetwork(
		t,
		physicalStandbySpec{
			Image:         image,
			Options:       options,
			NetworkName:   replicationNetwork.Name,
			UpstreamAlias: "cascade-source",
		},
	)
	return primary, standby, cascading
}

// startPhysicalPrimaryOnNetwork boots the replication source joined to networkName under
// physicalPrimaryAlias, so the standby can reach it by name. It mirrors StartPhysicalPostgres'
// request otherwise (replication pg_hba rule, durability and WAL flags).
func startPhysicalPrimaryOnNetwork(
	t *testing.T,
	image string,
	options physicalPostgresOptions,
	networkName string,
) Endpoint {
	t.Helper()

	return startPhysicalPrimaryContainerOnNetwork(t, image, options, networkName).Endpoint
}

func startPhysicalPrimaryContainerOnNetwork(
	t *testing.T,
	image string,
	options physicalPostgresOptions,
	networkName string,
) ContainerHandle {
	t.Helper()

	req := physicalPostgresRequest(image, options)
	req.Networks = []string{networkName}
	req.NetworkAliases = map[string][]string{networkName: {physicalPrimaryAlias}}

	return startContainer(t, req, postgresPort)
}

type physicalStandbySpec struct {
	Image         string
	Options       physicalPostgresOptions
	NetworkName   string
	UpstreamAlias string
	Alias         string
}

// startPhysicalStandbyOnNetwork boots a standby that clones the primary (reached by alias on
// networkName) before postgres starts. A custom entrypoint runs pg_basebackup -R into PGDATA, then
// hands the same WAL flags to the image entrypoint, which serves the cloned cluster as a streaming
// standby. The readiness log differs from a primary ("read-only connections"), so it gets its own
// wait.
func startPhysicalStandbyOnNetwork(t *testing.T, spec physicalStandbySpec) Endpoint {
	t.Helper()

	return startPhysicalStandbyContainerOnNetwork(t, spec).Endpoint
}

func startPhysicalStandbyContainerOnNetwork(t *testing.T, spec physicalStandbySpec) ContainerHandle {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image:        spec.Image,
		ExposedPorts: []string{postgresPort},
		Env:          postgresEnv(),
		Entrypoint:   []string{"/usr/local/bin/databasus-standby-entrypoint.sh"},
		Cmd:          physicalPostgresCmd(spec.Options),
		Files: []testcontainers.ContainerFile{{
			Reader: strings.NewReader(
				standbyEntrypointScript(spec.UpstreamAlias, spec.Options.shouldSummarizeStandbyWal),
			),
			ContainerFilePath: "/usr/local/bin/databasus-standby-entrypoint.sh",
			FileMode:          0o755,
		}},
		Tmpfs:      map[string]string{postgresDataDir(spec.Image): physicalDataDirTmpfsOptions},
		Networks:   []string{spec.NetworkName},
		WaitingFor: standbyReady(),
	}

	if spec.Alias != "" {
		req.NetworkAliases = map[string][]string{spec.NetworkName: {spec.Alias}}
	}

	return startContainer(t, req, postgresPort)
}

// standbyEntrypointScript clones the primary into an empty PGDATA and writes the standby recovery
// config (-R records the alias conninfo, password included so streaming reconnects). It runs as
// root (the image default) and drops to postgres for the clone so the cluster files are owned by
// the server uid, then exec's the image entrypoint to serve it. The final "$@" forwards the WAL
// flags passed as the container command.
func standbyEntrypointScript(upstreamAlias string, shouldSummarizeWal bool) string {
	summarizerSetting := ""
	if !shouldSummarizeWal {
		summarizerSetting = `echo "summarize_wal = 'off'" >> "$PGDATA/postgresql.auto.conf"` + "\n"
	}

	return `#!/bin/bash
set -euo pipefail
mkdir -p "$PGDATA"
chown -R postgres:postgres "$PGDATA"
echo "databasus-standby: waiting for primary to accept connections"
until pg_isready -h ` + upstreamAlias + ` -p 5432 -U ` + PostgresUsername + ` >/dev/null 2>&1; do sleep 1; done
echo "databasus-standby: cloning primary via pg_basebackup"
gosu postgres pg_basebackup -D "$PGDATA" -R -X stream -c fast -C -S ` + physicalStandbySlotName + ` -w \
  -d "host=` + upstreamAlias + ` port=5432 user=` + PostgresUsername +
		` password=` + PostgresPassword + ` dbname=postgres"
` + summarizerSetting + `echo "databasus-standby: starting as a streaming standby"
exec docker-entrypoint.sh postgres "$@"
`
}

// standbyReady waits on the standby's own readiness line. A node in archive recovery logs "ready to
// accept read-only connections" (once, after reaching consistency), not the primary's twice-logged
// "ready to accept connections", so postgresReady would hang here.
func standbyReady() wait.Strategy {
	return wait.ForAll(
		wait.ForLog("database system is ready to accept read-only connections").
			WithStartupTimeout(postgresStartupTimeout),
		wait.ForListeningPort(postgresPort),
	)
}

// StartPostgresWithBoundDataDir boots a normal postgres container through its image entrypoint (not
// pg_ctl) with hostVolumeDir bind-mounted at the image's data VOLUME, reproducing a docker-compose
// '- ./pgdata:<volume>' mount. This is how a restored cluster is actually served, so it exercises the
// PGDATA layout the recovery script must produce. The data already exists, so the entrypoint skips
// initdb, replays any recovery.signal and serves it. hostVolumeDir lives under the test's TempDir,
// which the (docker-in-docker) daemon shares, so the bind resolves.
func StartPostgresWithBoundDataDir(t *testing.T, image, hostVolumeDir string) Endpoint {
	t.Helper()

	bind := hostVolumeDir + ":" + postgresDataDir(image)

	req := testcontainers.ContainerRequest{
		Image:        image,
		ExposedPorts: []string{postgresPort},
		Env:          postgresEnv(),
		// Run as the host user that built the bind-mounted cluster. As root the entrypoint chowns
		// PGDATA to the postgres uid, which would then break the test's TempDir cleanup; as the
		// owning uid it skips that chown and still exercises the layout detection and data serving.
		User: fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()),
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.Binds = append(hc.Binds, bind)
		},
		// An already-initialized cluster runs no initdb temp server, so "ready to accept
		// connections" is logged once (after PITR recovery + promotion, when present) - not twice
		// like a fresh boot, so postgresReady()'s 2-occurrence wait would hang here.
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections").
				WithStartupTimeout(postgresStartupTimeout),
			wait.ForListeningPort(postgresPort),
		),
	}

	return start(t, req, postgresPort)
}

// StartPhysicalPostgresMtls builds and boots the replication-capable mTLS PostgreSQL source from
// contextDir (Dockerfile + server cert/key, ca.crt and a replication-aware pg_hba.conf). Same
// key-permission rationale as StartPostgresMtls: the Dockerfile chowns+chmods the key, which a
// copied-in file cannot. The test connects with sslmode=verify-ca and a client cert.
func StartPhysicalPostgresMtls(t *testing.T, contextDir string) Endpoint {
	t.Helper()

	return startPostgresBuild(t, contextDir, "databasus-test-postgres-physical-mtls")
}

// RestoreTarget is an idle restore-target container: PostgreSQL is not started on boot (the
// entrypoint sleeps), so the e2e test extracts the streamed bundle, runs pg_combinebackup and starts
// the cluster by hand inside it. The data dir lives on tmpfs and is discarded with the container.
type RestoreTarget struct {
	handle ContainerHandle
}

// StartPhysicalRestoreTarget builds (and caches via KeepImage) an idle restore-target image for
// image (e.g. "postgres:17"). zstd is added because the postgres image lacks the CLI; pg_combinebackup
// and pg_verifybackup ship with it. The build context (a two-line Dockerfile) is written to a temp
// dir so the helper needs no committed testdata.
func StartPhysicalRestoreTarget(t *testing.T, image string) RestoreTarget {
	t.Helper()

	contextDir := t.TempDir()
	dockerfile := fmt.Sprintf(
		"FROM %s\nRUN apt-get update && apt-get install -y --no-install-recommends zstd "+
			"&& rm -rf /var/lib/apt/lists/*\n",
		GetPinnedImage(t, image),
	)
	if err := os.WriteFile(filepath.Join(contextDir, "Dockerfile"), []byte(dockerfile), 0o600); err != nil {
		t.Fatalf("failed to write restore-target Dockerfile: %v", err)
	}

	req := testcontainers.ContainerRequest{
		Context:      contextDir,
		Repo:         "databasus-test-postgres-restore-target",
		Tag:          restoreTargetTag(image),
		KeepImage:    true,
		ExposedPorts: []string{postgresPort},
		Entrypoint:   []string{"sleep", "infinity"},
		Tmpfs:        map[string]string{"/restore": physicalDataDirTmpfsOptions},
		// postgres never starts on its own here, so a port/log wait would hang; confirm the
		// container is up by running a no-op exec instead.
		WaitingFor: wait.ForExec([]string{"true"}),
	}

	return RestoreTarget{handle: startContainer(t, req, postgresPort)}
}

// restoreTargetTag derives a stable per-version image tag so KeepImage caches 17 and 18 separately.
func restoreTargetTag(image string) string {
	if major := postgresMajorVersion(image); major > 0 {
		return fmt.Sprintf("pg%d", major)
	}

	return "latest"
}

func (rt RestoreTarget) Host() string { return rt.handle.Host }

// MappedPort is the host port published for the restored cluster's 5432. Docker publishes it at
// container start, but a connection only succeeds once pg_ctl has started the cluster.
func (rt RestoreTarget) MappedPort() int { return rt.handle.Port }

// Exec runs args in the container and fails the test on a non-zero exit, returning combined output.
func (rt RestoreTarget) Exec(t *testing.T, args ...string) []byte {
	t.Helper()

	out, code := rt.exec(t.Context(), args, "")
	if code != 0 {
		t.Fatalf("restore-target exec %v failed (exit %d):\n%s", args, code, out)
	}

	return out
}

// ExecAs runs args as user (e.g. "postgres") and fails the test on a non-zero exit.
func (rt RestoreTarget) ExecAs(t *testing.T, user string, args ...string) []byte {
	t.Helper()

	out, code := rt.exec(t.Context(), args, user)
	if code != 0 {
		t.Fatalf("restore-target exec --user %s %v failed (exit %d):\n%s", user, args, code, out)
	}

	return out
}

// ExecBestEffort runs args ignoring any error, returning combined output. For cleanup paths that run
// after the test has finished, where failing the test object is neither possible nor wanted.
func (rt RestoreTarget) ExecBestEffort(ctx context.Context, user string, args ...string) []byte {
	out, _ := rt.exec(ctx, args, user)

	return out
}

// CopyFileToContainer copies a host file into the container at mode (replaces docker cp).
func (rt RestoreTarget) CopyFileToContainer(t *testing.T, hostPath, containerPath string, mode int64) {
	t.Helper()

	if err := rt.handle.Container.CopyFileToContainer(
		t.Context(), hostPath, containerPath, mode,
	); err != nil {
		t.Fatalf("failed to copy %s into restore target: %v", hostPath, err)
	}
}

func (rt RestoreTarget) exec(ctx context.Context, args []string, user string) ([]byte, int) {
	options := []tcexec.ProcessOption{tcexec.Multiplexed()}
	if user != "" {
		options = append(options, tcexec.WithUser(user))
	}

	code, reader, err := rt.handle.Container.Exec(ctx, args, options...)
	if err != nil {
		return []byte(err.Error()), -1
	}

	out, _ := io.ReadAll(reader)

	return out, code
}

// StopContainer stops a node the way an operator shutting its host down would, and fails the test
// when the container does not stop.
func (handle ContainerHandle) StopContainer(t *testing.T) {
	t.Helper()

	if err := handle.Container.Stop(t.Context(), nil); err != nil {
		t.Fatalf("stop container at %s:%d: %v", handle.Host, handle.Port, err)
	}
}
