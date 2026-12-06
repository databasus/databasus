package container

import (
	"context"
	"log/slog"
	"sync"
)

type verificationImageRegistryHost interface {
	GetImageID(ctx context.Context, ref string) (string, bool, error)
	PullImage(ctx context.Context, ref string) error
	RemoveUntaggedImage(ctx context.Context, imageID string) error
}

// verificationImageRefresh downloads a verification image tag once per agent process, on its first
// use, even when the host already holds a copy. A release republishes the tag of an unchanged
// PostgreSQL minor whenever the image recipe changes, and Docker never updates a local tag on its
// own, so without the refresh such a fix would never reach a host that pulled the tag earlier. A
// self-upgrade re-executes the process, so the first use after an upgrade refreshes again.
type verificationImageRefresh struct {
	host verificationImageRegistryHost
	log  *slog.Logger

	mu              sync.Mutex
	refreshedImages map[string]struct{}
}

func newVerificationImageRefresh(host verificationImageRegistryHost, log *slog.Logger) *verificationImageRefresh {
	return &verificationImageRefresh{
		host:            host,
		log:             log,
		mu:              sync.Mutex{},
		refreshedImages: map[string]struct{}{},
	}
}

// refreshOnFirstUse leaves the image local or returns why it cannot be. A failed download with a
// local copy keeps that copy, and the tag is recorded either way, so an unreachable registry costs
// one attempt per tag and process. Later uses do nothing, and the caller's EnsureImage still
// downloads a tag that is missing.
func (r *verificationImageRefresh) refreshOnFirstUse(ctx context.Context, image string) error {
	if !r.markRefreshed(image) {
		return nil
	}

	previousImageID, hasLocalCopy, inspectErr := r.host.GetImageID(ctx, image)
	if inspectErr != nil {
		r.log.WarnContext(ctx, "could not inspect the local verification image before its refresh",
			slog.Any("image", image), slog.Any("error", inspectErr))
	}

	if err := r.host.PullImage(ctx, image); err != nil {
		// A failed inspection leaves open whether a local copy exists, so the caller's EnsureImage
		// decides instead of treating the image as unavailable.
		if !hasLocalCopy && inspectErr == nil {
			return err
		}

		r.log.WarnContext(ctx, "verification image refresh failed; restoring into the local copy",
			slog.Any("image", image), slog.Any("error", err))

		return nil
	}

	if hasLocalCopy {
		r.removeReplacedImage(ctx, image, previousImageID)
	}

	return nil
}

func (r *verificationImageRefresh) markRefreshed(image string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, isRefreshed := r.refreshedImages[image]; isRefreshed {
		return false
	}

	r.refreshedImages[image] = struct{}{}

	return true
}

// removeReplacedImage removes the image the refresh moved the tag away from. Removal is by ID and
// never forced, so Docker keeps an image that a container uses or another tag points to.
func (r *verificationImageRefresh) removeReplacedImage(ctx context.Context, image, previousImageID string) {
	currentImageID, hasImage, err := r.host.GetImageID(ctx, image)
	if err != nil || !hasImage || currentImageID == previousImageID {
		return
	}

	if err := r.host.RemoveUntaggedImage(ctx, previousImageID); err != nil {
		r.log.WarnContext(ctx, "image replaced by a verification image refresh stays on the host",
			slog.Any("image", image), slog.Any("replaced_image_id", previousImageID), slog.Any("error", err))

		return
	}

	r.log.InfoContext(ctx, "removed the image replaced by a verification image refresh",
		slog.Any("image", image), slog.Any("replaced_image_id", previousImageID))
}
