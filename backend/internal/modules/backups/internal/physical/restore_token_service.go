package physical

import (
	"context"

	"databasus-backend/internal/modules/backups/internal/physical/chains"
	"databasus-backend/internal/modules/backups/internal/physical/restorestream"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces"
)

func (s *Service) IssueRestoreToken(
	ctx context.Context,
	actor users.Actor,
	subject RestoreTokenSubject,
) (restorestream.IssuedToken, error) {
	databaseID := subject.DatabaseID
	if subject.BackupID != nil {
		resolvedDatabaseID, _, isFound, err := s.resolveBackupDatabaseAndStatus(ctx, *subject.BackupID)
		if err != nil {
			return restorestream.IssuedToken{}, err
		}
		if !isFound {
			return restorestream.IssuedToken{}, ErrBackupNotFound
		}
		databaseID = resolvedDatabaseID
	}

	if _, err := s.authorizeDatabase(ctx, actor, databaseID, workspaces.ActionView); err != nil {
		if subject.BackupID != nil {
			err = toBackupAccessProblem(err)
		}
		return restorestream.IssuedToken{}, err
	}

	var restoreSet *chains.RestoreSet
	var err error
	if subject.BackupID != nil {
		restoreSet, err = s.chains.ResolveRestoreSetForBackup(ctx, databaseID, *subject.BackupID)
	} else {
		restoreSet, err = s.chains.ResolveRestoreSet(ctx, databaseID, subject.TargetTime)
	}
	if err != nil {
		return restorestream.IssuedToken{}, toRestoreProblem(err)
	}

	issuedToken, err := s.restoreTokenService.IssueToken(
		ctx,
		restorestream.Token{
			DatabaseID:      databaseID,
			UserID:          actor.UserID,
			BackupID:        subject.BackupID,
			TargetTime:      subject.TargetTime,
			SourceClusterID: restoreSet.SourceCluster.ID,
		},
	)
	if err != nil {
		return restorestream.IssuedToken{}, err
	}

	issuedToken.PostgresqlVersion = restoreSet.SourceCluster.PostgresqlVersion

	return issuedToken, nil
}
