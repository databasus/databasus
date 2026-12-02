package logical

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
)

// The documentdb extension keeps every collection's documents in a table of documentdb_data and the
// collection's name and indexes in its own catalog. pg_dump dumps the tables, because they are not
// extension members, but not the catalog, because the extension does not register it for dumping,
// so a restore brings the documents back without any collection that names them.
const documentDBCollectionTablesQuery = `
	SELECT n.nspname,
	       c.relname,
	       pg_catalog.pg_table_is_visible(c.oid)
` + dumpedRelationScope + `
	  AND c.relkind IN ('r', 'p')
	  AND n.nspname = 'documentdb_data'
	  AND EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'documentdb')
`

func (s *Source) ValidateNoDocumentDBCollections(ctx context.Context, logger *slog.Logger, filter DumpFilter) error {
	conn, err := s.connect(ctx, s.settings.Database)
	if err != nil {
		return fmt.Errorf("failed to connect to database '%s': %w", s.settings.Database, err)
	}
	defer closeConn(ctx, conn, logger)

	return validateNoDocumentDBCollections(ctx, conn, filter)
}

func validateNoDocumentDBCollections(ctx context.Context, conn *pgx.Conn, filter DumpFilter) error {
	hasCollections, err := hasDumpedDocumentDBCollections(ctx, conn, filter)
	if err != nil {
		return err
	}

	if hasCollections {
		return newDocumentDBCollectionsError()
	}

	return nil
}

func hasDumpedDocumentDBCollections(ctx context.Context, conn *pgx.Conn, filter DumpFilter) (bool, error) {
	rows, err := queryDumpedRelations(ctx, conn, documentDBCollectionTablesQuery, filter)
	if err != nil {
		return false, fmt.Errorf("failed to look for DocumentDB collections: %w", err)
	}

	defer rows.Close()

	excludeTablePatterns := filter.getExcludeTablePatterns()

	for rows.Next() {
		var collectionTable relationName

		if err := rows.Scan(
			&collectionTable.SchemaName,
			&collectionTable.TableName,
			&collectionTable.IsVisibleOnSearchPath,
		); err != nil {
			return false, fmt.Errorf("failed to scan DocumentDB collection table: %w", err)
		}

		if !isRelationExcluded(collectionTable, excludeTablePatterns) {
			return true, nil
		}
	}

	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("failed to read DocumentDB collection tables: %w", err)
	}

	return false, nil
}
