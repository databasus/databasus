package internaldb

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
)

func EnsureApplicationDatabase(ctx context.Context, dsn string) error {
	server, err := ParseConnection(dsn)
	if err != nil {
		return err
	}

	maintenance := server.WithDatabase("postgres")
	names, err := ListDatabases(ctx, maintenance, server.Database)
	if err != nil {
		return err
	}

	if slices.Contains(names, server.Database) {
		return nil
	}

	return runMaintenance(ctx, maintenance, []string{
		"CREATE DATABASE " + pgx.Identifier{server.Database}.Sanitize(),
	})
}
