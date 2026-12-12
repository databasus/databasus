package container

import (
	"context"
	"log/slog"
)

// ImageTag is one local tag of an image repository.
type ImageTag struct {
	Reference string
	Tag       string
}

type verificationImageEngine interface {
	ListImageTags(ctx context.Context, repository string) ([]ImageTag, error)
	RemoveImageTag(ctx context.Context, reference string) error
}

// Each version upgrade can leave over a gigabyte of obsolete images on disk.
// Upstream PostgreSQL and TimescaleDB images may belong to other applications.
// Never force removal because running containers and other tags can share an image.
func removeSupersededVerificationImages(
	ctx context.Context,
	engine verificationImageEngine,
	verificationRepository string,
	pinnedVersions PinnedPostgresVersions,
	log *slog.Logger,
) {
	if isOfficialPostgresRepository(verificationRepository) ||
		isSameImageRepository(verificationRepository, timescaleImageRepo) ||
		isSameImageRepository(verificationRepository, timescaleHARepo) {
		return
	}

	localTags, err := engine.ListImageTags(ctx, verificationRepository)
	if err != nil {
		log.WarnContext(
			ctx,
			"could not list verification images; superseded images stay on the host",
			slog.Any("repository", verificationRepository),
			slog.Any("error", err),
		)

		return
	}

	removed := 0
	for _, localTag := range localTags {
		if pinnedVersions.IsPinnedPostgresVersion(localTag.Tag) {
			continue
		}

		if err := engine.RemoveImageTag(ctx, localTag.Reference); err != nil {
			log.WarnContext(
				ctx,
				"could not remove superseded verification image",
				slog.Any("image", localTag.Reference),
				slog.Any("error", err),
			)

			continue
		}

		removed++
	}

	if removed > 0 {
		log.InfoContext(ctx, "removed superseded verification images", slog.Any("removed", removed))
	}
}
