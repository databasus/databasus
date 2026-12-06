package e2e_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
)

type vectorchordIndex int

const (
	withoutVectorchord vectorchordIndex = iota
	vectorchordPlainIndex
	vectorchordFilteredIndex
)

const (
	vectorchordTable     = "embeddings"
	vectorchordTableRows = 200
)

// getVectorchordStatements seeds a table indexed the way Immich indexes its embeddings. A filtered
// index adds a column key, which VectorChord supports only from 1.2 on, so it cannot restore into
// an image that still carries 1.1.1.
func getVectorchordStatements(index vectorchordIndex) string {
	indexColumns := "embedding vector_cosine_ops"
	if index == vectorchordFilteredIndex {
		indexColumns += ", tenant_id"
	}

	return fmt.Sprintf(`CREATE EXTENSION vchord CASCADE;
CREATE TABLE public.%[1]s (id int PRIMARY KEY, tenant_id int NOT NULL, embedding vector(3) NOT NULL);
INSERT INTO public.%[1]s SELECT g, g %% 3, ARRAY[1 + g %% 7, 1 + g %% 11, 1 + g %% 13]::real[]::vector FROM generate_series(1, %[2]d) g;
CREATE INDEX %[1]s_embedding ON public.%[1]s USING vchordrq (%[3]s) WITH (options = $$
residual_quantization = false
[build.internal]
lists = [1]
spherical_centroids = true
build_threads = 1
sampling_factor = 1024
$$);`, vectorchordTable, vectorchordTableRows, indexColumns)
}

// buildRecipeImage builds the verification image of a major from the recipe under a repository of
// its own, so a scenario can run a source from it before its agent exists.
func buildRecipeImage(t *testing.T, engine *client.Client, major string) string {
	t.Helper()

	image := newVerificationImageRepository() + ":" + getPinnedPostgresVersion(t, major)
	buildVerificationImage(t, image, major, getPinnedPostgresVersion(t, major))
	removeImageOnCleanup(t, engine, image)

	return image
}

func newImageEngine(t *testing.T) *client.Client {
	t.Helper()

	return newEngine(t, uuid.New())
}

func getVectorchordVersion(t *testing.T, endpoint containers.Endpoint, database string) string {
	t.Helper()

	connection, err := pgx.Connect(t.Context(), fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		endpoint.Host, endpoint.Port, containers.PostgresUsername, containers.PostgresPassword, database,
	))
	require.NoError(t, err)
	defer func() { _ = connection.Close(t.Context()) }()

	var extensionVersion string
	err = connection.QueryRow(t.Context(), `SELECT extversion FROM pg_extension WHERE extname = 'vchord'`).
		Scan(&extensionVersion)
	require.NoError(t, err)

	return extensionVersion
}
