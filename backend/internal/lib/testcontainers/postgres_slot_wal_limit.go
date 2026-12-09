package containers

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"

	"databasus-backend/internal/lib/testwait"
)

// DefaultSlotWalLimit is the max_slot_wal_keep_size every physical test source starts with, because
// Databasus refuses to save a physical database whose source has no slot WAL limit.
const DefaultSlotWalLimit = "10GB"

// slotWalLimitInitScript writes the limit through ALTER SYSTEM rather than a -c flag, so it lands in
// postgresql.auto.conf, which a test can still change at runtime and a standby inherits with
// pg_basebackup.
func slotWalLimitInitScript() testcontainers.ContainerFile {
	return testcontainers.ContainerFile{
		Reader: strings.NewReader(
			"ALTER SYSTEM SET max_slot_wal_keep_size='" + DefaultSlotWalLimit + "';\nSELECT pg_reload_conf();\n",
		),
		ContainerFilePath: "/docker-entrypoint-initdb.d/00_slot_wal_limit.sql",
		FileMode:          0o644,
	}
}

// SetSlotWalKeepSize changes max_slot_wal_keep_size of a running source and waits until the server
// reports the new value. Pass "-1" to remove the limit after a database was saved on the source.
func SetSlotWalKeepSize(t *testing.T, endpoint Endpoint, value string) {
	t.Helper()

	connection, err := pgx.Connect(t.Context(), fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=postgres sslmode=disable connect_timeout=5",
		endpoint.Host, endpoint.Port, PostgresUsername, PostgresPassword,
	))
	require.NoError(t, err)

	defer func() { _ = connection.Close(context.WithoutCancel(t.Context())) }()

	escapedValue, err := connection.PgConn().EscapeString(value)
	require.NoError(t, err)

	// ALTER SYSTEM takes no query parameters, so the escaped value is written as a literal.
	// nosemgrep: go.lang.security.audit.sqli.pgx-sqli.pgx-sqli
	_, err = connection.Exec(t.Context(), "ALTER SYSTEM SET max_slot_wal_keep_size = '"+escapedValue+"'")
	require.NoError(t, err)
	_, err = connection.Exec(t.Context(), "SELECT pg_reload_conf()")
	require.NoError(t, err)

	testwait.Until(t, "max_slot_wal_keep_size is reloaded", func(ctx context.Context) error {
		var currentValue string
		if err := connection.QueryRow(ctx, "SHOW max_slot_wal_keep_size").Scan(&currentValue); err != nil {
			return err
		}
		if currentValue != value {
			return fmt.Errorf("max_slot_wal_keep_size is %s, not %s", currentValue, value)
		}
		return nil
	})
}
