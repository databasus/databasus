package recovery

import (
	"context"
	"log/slog"
)

func (s *Startup) PublishAccepted(ctx context.Context, isDrained bool) error {
	s.journal.mutex.Lock()
	defer s.journal.mutex.Unlock()

	journal, err := s.journal.readLocked()
	if err != nil {
		return err
	}

	if journal.Operation == nil || !journal.IsPublicationUnfinished() {
		return nil
	}

	if !isDrained {
		s.logger.WarnContext(
			ctx,
			"the accepted recovery was not published",
			slog.String("operation_id", journal.Operation.ID.String()),
			slog.String(
				"explanation",
				"application requests or background work did not stop cleanly within the drain limit",
			),
			slog.String("current_installation", "unchanged"),
			slog.String("next_step", "wait for active work to finish, then upload the Databasus backup file again"),
		)

		_, err := s.publisher.End(ctx, journal, new(FailureQuiescenceFailed))

		return err
	}

	s.logger.InfoContext(ctx, "publishing the accepted recovery",
		slog.String("operation_id", journal.Operation.ID.String()))

	journal, err = s.publisher.Publish(ctx, journal)
	if err != nil {
		return err
	}

	return checkPublishedKey(journal, s.secretKeyPath)
}
