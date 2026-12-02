package mariadb

import (
	"context"
	"fmt"
	"log/slog"

	"databasus-backend/internal/engines/mysqlfamily"
)

// GetRawSizeMb sums the data and index size of the database's tables that tableSelection dumps.
func (s *Source) GetRawSizeMb(
	ctx context.Context,
	logger *slog.Logger,
	tableSelection mysqlfamily.TableSelection,
) (float64, error) {
	db, err := s.openDB()
	if err != nil {
		return 0, fmt.Errorf("failed to connect to MariaDB database '%s': %w", s.settings.Database, err)
	}
	defer closeDB(ctx, db, logger)

	rawSizeQuery, rawSizeArgs := mysqlfamily.BuildRawSizeMbQuery(s.settings.Database, tableSelection)

	var sizeMb float64
	if err := db.QueryRowContext(ctx, rawSizeQuery, rawSizeArgs...).Scan(&sizeMb); err != nil {
		return 0, fmt.Errorf("failed to query MariaDB database size: %w", err)
	}

	return sizeMb, nil
}
