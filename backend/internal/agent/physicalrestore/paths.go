// Package physicalrestore restores a physical backup set inside the verification container and
// reads what the restored cluster holds. The container has no network, so every step is a command
// the agent runs there; see "Verification agent" in docs/architecture.md.
package physicalrestore

import (
	"strconv"

	"github.com/google/uuid"
)

// Everything the restore writes lies under workDir, which the agent's disk watcher measures.
const (
	workDir       = "/var/lib/postgresql"
	scriptPath    = workDir + "/databasus-recovery.sh"
	outputDir     = workDir + "/databasus-restore"
	serverLogPath = workDir + "/databasus-server.log"
	hbaFilePath   = workDir + "/databasus-pg_hba.conf"
	identFilePath = workDir + "/databasus-pg_ident.conf"

	// socketDir exists in every PostgreSQL image, while the source's socket directory may not.
	socketDir  = "/var/run/postgresql"
	serverHost = "127.0.0.1"
	serverPort = 5432
)

func GetBundlePath(verificationID uuid.UUID) string {
	return workDir + "/" + verificationID.String() + ".tar"
}

// getDataDir mirrors where the recovery script builds the cluster under its output directory: the
// image's PGDATA layout, nested per major from PostgreSQL 18.
func getDataDir(pgMajor string) string {
	major, _ := strconv.Atoi(pgMajor)
	if major >= 18 {
		return outputDir + "/" + pgMajor + "/docker"
	}

	return outputDir + "/data"
}
