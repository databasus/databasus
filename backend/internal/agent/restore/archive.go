package restore

import (
	"context"
	"fmt"
	"strings"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/psql"
)

func (r *Restorer) PrepareArchive(
	ctx context.Context,
	exec containerexec.Runner,
	spec PgRestoreSpec,
) (ArchivePreparation, error) {
	listing, err := exec.Exec(ctx, []string{"pg_restore", "-l", spec.ArchivePath}, nil, nil)
	if err != nil {
		return ArchivePreparation{}, fmt.Errorf("pg_restore -l exec: %w", err)
	}

	// Only a restore exit code lets the server reject an unreadable backup.
	if listing.ExitCode != 0 {
		return ArchivePreparation{}, nil
	}

	owners := parseTocOwnerRoleNames(listing.Stdout)
	if len(owners) > 0 {
		if err := createMissingOwnerRoles(ctx, psql.NewClient(exec, spec.Conn), owners); err != nil {
			return ArchivePreparation{}, err
		}
	}

	filtered, hasFilteredList := excludeRowSecurity(listing.Stdout)
	if hasFilteredList {
		if err := r.StageBackupViaExec(ctx, exec, strings.NewReader(filtered), spec.getListPath()); err != nil {
			return ArchivePreparation{}, fmt.Errorf("stage restore list: %w", err)
		}
	}

	return ArchivePreparation{OwnerRoleNames: owners, HasFilteredList: hasFilteredList}, nil
}
