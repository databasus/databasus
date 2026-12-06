package invitations

import (
	"context"
	"log/slog"
	"time"

	"databasus-backend/internal/lib/background"
)

const (
	expiredInvitationsCleanupJobName  = "workspaces_expired_invitations_cleanup"
	expiredInvitationsCleanupInterval = time.Hour
)

// GetJobs answers the job that deletes expired invitations. Every query already ignores them, so
// the job only keeps the table small.
func (s *Service) GetJobs() []background.Job {
	return []background.Job{{
		Name:       expiredInvitationsCleanupJobName,
		Interval:   expiredInvitationsCleanupInterval,
		Run:        s.deleteExpiredInvitations,
		WakeSignal: nil,
	}}
}

func (s *Service) deleteExpiredInvitations(ctx context.Context, now time.Time) error {
	deletedCount, err := s.repository.deleteExpired(ctx, now)
	if err != nil {
		return err
	}

	s.logger.InfoContext(ctx, "expired invitations deleted", slog.Int64("deleted_invitation_count", deletedCount))

	return nil
}
