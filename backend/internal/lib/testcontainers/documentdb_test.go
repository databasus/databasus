package containers

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestStartDocumentDB(t *testing.T) {
	t.Parallel()

	t.Run("starts a server with the documentdb extension in its database", func(t *testing.T) {
		t.Parallel()

		endpoint := StartDocumentDB(t)
		conn, err := pgx.Connect(t.Context(), fmt.Sprintf(
			"postgres://%s:%s@%s:%d/%s?sslmode=disable",
			PostgresUsername, PostgresPassword, endpoint.Host, endpoint.Port, DocumentDBDatabase,
		))
		require.NoError(t, err)
		t.Cleanup(func() { _ = conn.Close(context.WithoutCancel(t.Context())) })

		var isExtensionInstalled bool
		err = conn.QueryRow(t.Context(),
			"SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'documentdb')",
		).Scan(&isExtensionInstalled)

		require.NoError(t, err)
		require.True(t, isExtensionInstalled)
	})
}
