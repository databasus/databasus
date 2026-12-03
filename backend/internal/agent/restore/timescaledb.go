package restore

import (
	"context"
	"time"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/agent/psql"
	"databasus-backend/internal/engines/postgresql/logical/pgrestore"
)

const restoreStatementTimeout = 5 * time.Minute

func (r *Restorer) RunTimescalePreRestore(ctx context.Context, exec containerexec.Runner, conn dbconn.Conn) error {
	return psql.NewClient(exec, conn).ExecStatements(
		ctx, pgrestore.GetTimescaleDBPreRestoreStatements(), restoreStatementTimeout,
	)
}

func (r *Restorer) RunTimescalePostRestore(ctx context.Context, exec containerexec.Runner, conn dbconn.Conn) error {
	return psql.NewClient(exec, conn).ExecStatements(
		ctx, pgrestore.GetTimescaleDBPostRestoreStatements(), restoreStatementTimeout,
	)
}
