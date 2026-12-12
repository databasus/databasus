package restore

import (
	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/engines/postgresql/logical/pgrestore"
)

type ArchivePreparation struct {
	OwnerRoleNames  []string
	HasFilteredList bool
}

type PgRestoreSpec struct {
	HasFilteredList   bool
	DiagnosticSecrets []string
	ArchivePath       string
	Conn              dbconn.Conn
	ParallelJobs      int
	IsTimescaledb     bool
}

// Result is populated even on the error path (see ErrRestoreFailed).
type Result struct {
	FailureDiagnostic      *pgrestore.FailureDiagnostic
	PgRestoreExitCode      int
	DurationMs             int64
	StderrTail             string
	HasOnlyIgnorableErrors bool
	UnavailableExtensions  []string
}
