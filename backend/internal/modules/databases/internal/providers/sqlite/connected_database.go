package sqlite

import (
	"context"
	"log/slog"
	"time"

	sqliteengine "databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/modules/databases/internal/providers"
)

// checkTimeout covers sending the reader, which is megabytes, over a slow link.
const checkTimeout = 2 * time.Minute

// connectedDatabase holds the decrypted settings; each check opens and closes its own SSH session.
type connectedDatabase struct {
	settings Settings
	source   *sqliteengine.Source
}

func (d *connectedDatabase) TestConnection(ctx context.Context, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	return d.source.TestConnection(ctx, logger)
}

// Detect has nothing to detect: SQLite reports no server version.
func (d *connectedDatabase) Detect(context.Context, *slog.Logger) (providers.Settings, error) {
	return d.settings, nil
}

func (d *connectedDatabase) ProbeLiveness(ctx context.Context, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	return d.source.CheckFileReachable(ctx, logger)
}

// CheckLimitedUser answers without connecting: a SQLite database has no users of its own.
func (d *connectedDatabase) CheckLimitedUser(context.Context, *slog.Logger) (providers.LimitedUserCheck, error) {
	return providers.LimitedUserCheck{IsAdvisable: false, Privileges: []string{}}, nil
}

func (d *connectedDatabase) CreateLimitedUser(context.Context, *slog.Logger) (providers.LimitedUser, error) {
	return providers.LimitedUser{}, providers.NewInvalidSettingError("type", "a SQLite database has no users")
}

func (d *connectedDatabase) Close() {}
