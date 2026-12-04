package containers

import (
	"strings"

	"github.com/testcontainers/testcontainers-go"
)

// hasWalSummarizer reports whether the image's PostgreSQL has summarize_wal, which arrived in 17.
func hasWalSummarizer(image string) bool {
	return postgresMajorVersion(image) >= 17
}

func summarizerInitScript(shouldSummarizeWal bool) testcontainers.ContainerFile {
	value := "off"
	if shouldSummarizeWal {
		value = "on"
	}
	return testcontainers.ContainerFile{
		Reader: strings.NewReader(
			"ALTER SYSTEM SET summarize_wal='" + value + "';\nSELECT pg_reload_conf();\n",
		),
		ContainerFilePath: "/docker-entrypoint-initdb.d/00_summarizer.sql",
		FileMode:          0o644,
	}
}
