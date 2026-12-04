package reader

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
)

// snapshot is one read transaction on the database. Every page read through it is the page as it
// was when the transaction read its first page, including pages that live only in the -wal file.
type snapshot struct {
	file        databaseFile
	db          *sql.DB
	transaction *sql.Tx
	pageSize    int64
	pageCount   int64
}

func openSnapshot(ctx context.Context, file databaseFile) (*snapshot, error) {
	db, err := sql.Open("sqlite", file.getDataSourceName())
	if err != nil {
		return nil, fmt.Errorf("open the SQLite driver: %w", err)
	}

	db.SetMaxOpenConns(1)

	transaction, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelDefault, ReadOnly: true})
	if err != nil {
		_ = db.Close()

		return nil, file.classifySqliteError(err)
	}

	openedSnapshot := &snapshot{file: file, db: db, transaction: transaction, pageSize: 0, pageCount: 0}

	// The first read starts the read transaction, so the size and every page come from one moment.
	if err := transaction.QueryRowContext(ctx, "PRAGMA page_size").Scan(&openedSnapshot.pageSize); err != nil {
		openedSnapshot.close()

		return nil, file.classifySqliteError(err)
	}

	if err := transaction.QueryRowContext(ctx, "PRAGMA page_count").Scan(&openedSnapshot.pageCount); err != nil {
		openedSnapshot.close()

		return nil, file.classifySqliteError(err)
	}

	return openedSnapshot, nil
}

func (s *snapshot) getSizeBytes() int64 {
	return s.pageSize * s.pageCount
}

// close ends the read transaction, so a checkpoint in WAL mode or a writer in rollback mode can go
// on at once.
func (s *snapshot) close() {
	_ = s.transaction.Rollback()
	_ = s.db.Close()
}

// classifySqliteError tells a file that is no database from a WAL file SQLite could not use.
func (f databaseFile) classifySqliteError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	sqliteErr, isSqliteError := errors.AsType[*sqlite.Error](err)
	if !isSqliteError {
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassReadFailed,
			Message: "cannot read " + f.path + ": " + err.Error(),
		}
	}

	primaryCode := sqliteErr.Code() & 0xff

	switch {
	case primaryCode == sqlite3.SQLITE_NOTADB:
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassNotSqliteDatabase,
			Message: f.path + " is not an SQLite 3 database",
		}
	case f.isWal && !f.isImmutable && isFileAccessCode(primaryCode):
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassWalShmNotAccessible,
			Message: "cannot open " + f.path + shmFileSuffix + " to read the database in WAL mode: " + sqliteErr.Error(),
		}
	default:
		return &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassReadFailed,
			Message: "cannot read " + f.path + ": " + sqliteErr.Error(),
		}
	}
}

func isFileAccessCode(primaryCode int) bool {
	return primaryCode == sqlite3.SQLITE_CANTOPEN || primaryCode == sqlite3.SQLITE_READONLY ||
		primaryCode == sqlite3.SQLITE_PERM
}
