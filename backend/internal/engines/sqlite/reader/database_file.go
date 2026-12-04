package reader

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
)

const (
	headerSize = 100
	// The read version byte of the header is 2 for a database in WAL mode.
	readVersionOffset = 19
	readVersionWal    = 2
	walFileSuffix     = "-wal"
	shmFileSuffix     = "-shm"
)

const sqlite3HeaderMagic = "SQLite format 3\x00"

// databaseFile is a database file as it was found before SQLite opened it.
type databaseFile struct {
	path  string
	isWal bool
	// isImmutable is set for a database in WAL mode without a -wal file. SQLite would create -wal
	// and -shm to open it, even read-only, so it is opened without locks instead, and the copy is
	// accepted only if the file stayed the same while it was read.
	isImmutable bool
	statBefore  fs.FileInfo
}

// inspectDatabaseFile reads the header itself before SQLite does, because SQLite answers a file it
// cannot open with "unable to open database file" whatever the reason was.
func inspectDatabaseFile(path string) (databaseFile, error) {
	header, statBefore, err := readHeader(path)
	if err != nil {
		return databaseFile{}, err
	}

	if len(header) < headerSize || !bytes.HasPrefix(header, []byte(sqlite3HeaderMagic)) {
		return databaseFile{}, &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassNotSqliteDatabase,
			Message: path + " is not an SQLite 3 database",
		}
	}

	if header[readVersionOffset] != readVersionWal {
		return databaseFile{path: path, isWal: false, isImmutable: false, statBefore: statBefore}, nil
	}

	isWalPresent, err := isCompanionFilePresent(path + walFileSuffix)
	if err != nil {
		return databaseFile{}, err
	}

	if !isWalPresent {
		return databaseFile{path: path, isWal: true, isImmutable: true, statBefore: statBefore}, nil
	}

	if err := checkWalCompanionReadable(path); err != nil {
		return databaseFile{}, err
	}

	return databaseFile{path: path, isWal: true, isImmutable: false, statBefore: statBefore}, nil
}

func readHeader(path string) ([]byte, fs.FileInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, classifyOpenError(path, err)
	}
	defer func() { _ = file.Close() }()

	stat, err := file.Stat()
	if err != nil {
		return nil, nil, classifyOpenError(path, err)
	}

	if !stat.Mode().IsRegular() {
		return nil, nil, &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassNotSqliteDatabase,
			Message: path + " is not a regular file",
		}
	}

	header := make([]byte, headerSize)

	readCount, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, nil, classifyOpenError(path, err)
	}

	return header[:readCount], stat, nil
}

func isCompanionFilePresent(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return false, walShmFailure(path, err)
}

// checkWalCompanionReadable refuses a -wal without its -shm: SQLite would create the -shm as the
// SSH user, and an application running as another user could then no longer open its database.
func checkWalCompanionReadable(path string) error {
	for _, companionPath := range []string{path + walFileSuffix, path + shmFileSuffix} {
		companionFile, err := os.Open(companionPath)
		if err != nil {
			return walShmFailure(companionPath, err)
		}

		_ = companionFile.Close()
	}

	return nil
}

func walShmFailure(companionPath string, err error) error {
	reason := describeFileError(err)

	return &readerprotocol.ClassifiedError{
		Class:   readerprotocol.FailureClassWalShmNotAccessible,
		Message: "cannot open " + companionPath + ": " + reason,
	}
}

func classifyOpenError(path string, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassFileNotFound,
			Message: "cannot find " + path + ": no such file",
		}
	case errors.Is(err, fs.ErrPermission):
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassFileNotReadable,
			Message: "cannot read " + path + ": permission denied",
		}
	default:
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassNotSqliteDatabase,
			Message: "cannot read " + path + ": " + describeFileError(err),
		}
	}
}

func describeFileError(err error) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "no such file"
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	}

	if pathErr, isPathError := errors.AsType[*fs.PathError](err); isPathError {
		return pathErr.Err.Error()
	}

	return err.Error()
}

// checkNotWrittenDuringCopy accepts a copy read without locks only if nothing opened the database for
// writing meanwhile: a writer would have created the -wal file, and a checkpoint would have moved
// the file's modification time or size.
func (f databaseFile) checkNotWrittenDuringCopy() error {
	isWalPresent, err := isCompanionFilePresent(f.path + walFileSuffix)
	if err != nil {
		return err
	}

	statAfter, err := os.Stat(f.path)
	if err != nil {
		return classifyOpenError(f.path, err)
	}

	isChanged := isWalPresent || statAfter.Size() != f.statBefore.Size() ||
		!statAfter.ModTime().Equal(f.statBefore.ModTime())
	if isChanged {
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassReadFailed,
			Message: f.path + " was opened for writing while it was copied; the next backup copies it again",
		}
	}

	return nil
}

// busyTimeoutMilliseconds is how long the reader waits for an application that is writing, which
// in rollback mode keeps readers out until its transaction commits.
const busyTimeoutMilliseconds = 60000

func (f databaseFile) getDataSourceName() string {
	parameters := "mode=ro&_pragma=busy_timeout(" + strconv.Itoa(busyTimeoutMilliseconds) + ")"
	if f.isImmutable {
		parameters += "&immutable=1"
	}

	return "file:" + encodeURIPath(f.path) + "?" + parameters
}

// encodeURIPath percent-encodes the path, so no character of it ends the file name of the SQLite
// URI or starts its parameters.
func encodeURIPath(path string) string {
	var encodedPath strings.Builder

	for _, pathByte := range []byte(path) {
		if isUnreservedURIByte(pathByte) {
			encodedPath.WriteByte(pathByte)

			continue
		}

		fmt.Fprintf(&encodedPath, "%%%02X", pathByte)
	}

	return encodedPath.String()
}

func isUnreservedURIByte(value byte) bool {
	return value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9' ||
		strings.IndexByte("-._~/", value) >= 0
}
