package sqlite

import (
	"fmt"
	"os"
	"path/filepath"
)

// ReaderBuilds is the directory with a build of the SQLite reader for every supported architecture,
// whatever the architecture of Databasus itself.
type ReaderBuilds struct {
	Dir string
}

func GetReaderBuildFileName(architecture Architecture) string {
	return "databasus-sqlite-reader-linux-" + string(architecture)
}

// openBuild fails with the name of a missing file, so a broken image says what it lacks.
func (b ReaderBuilds) openBuild(architecture Architecture) (*os.File, int64, error) {
	buildPath := filepath.Join(b.Dir, GetReaderBuildFileName(architecture))

	build, err := os.Open(buildPath)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrReaderBuildMissing, err)
	}

	buildInfo, err := build.Stat()
	if err != nil {
		_ = build.Close()

		return nil, 0, fmt.Errorf("%w: %w", ErrReaderBuildMissing, err)
	}

	return build, buildInfo.Size(), nil
}
