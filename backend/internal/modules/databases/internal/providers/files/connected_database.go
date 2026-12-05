package files

import (
	"context"
	"log/slog"
	"time"

	filesengine "databasus-backend/internal/engines/files"
	"databasus-backend/internal/modules/databases/internal/providers"
)

// checkTimeout bounds a connection test, which stats each path and lists each listed directory, and
// a healthcheck, which only stats.
const checkTimeout = 2 * time.Minute

// connectedDatabase holds the decrypted settings; each check opens and closes its own SFTP session.
type connectedDatabase struct {
	settings Settings
	source   *filesengine.Source
}

func (d *connectedDatabase) TestConnection(ctx context.Context, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	return d.source.TestConnection(ctx, logger)
}

// Detect has nothing to detect: files have no server version.
func (d *connectedDatabase) Detect(context.Context, *slog.Logger) (providers.Settings, error) {
	return d.settings, nil
}

func (d *connectedDatabase) ProbeLiveness(ctx context.Context, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	return d.source.CheckPathsExist(ctx, logger)
}

// CheckLimitedUser answers without connecting: files have no users of their own.
func (d *connectedDatabase) CheckLimitedUser(context.Context, *slog.Logger) (providers.LimitedUserCheck, error) {
	return providers.LimitedUserCheck{IsAdvisable: false, Privileges: []string{}}, nil
}

func (d *connectedDatabase) CreateLimitedUser(context.Context, *slog.Logger) (providers.LimitedUser, error) {
	return providers.LimitedUser{}, providers.NewInvalidSettingError("type", "a Files database has no users")
}

func (d *connectedDatabase) Close() {}
