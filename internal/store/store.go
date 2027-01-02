package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"modernc.org/sqlite"

	"github.com/am-kenny/amnova/internal/store/sqlc"
)

const fileName = "amnova.db"

// dsnParams are applied to every connection.
var dsnParams = url.Values{
	"_journal_mode": {"WAL"},
	"_foreign_keys": {"1"},
	"_busy_timeout": {"5000"},
}.Encode()

type Store struct {
	db  *sql.DB
	dir string
}

// Open creates a directory if it does not exist and opens the database inside it.
func Open(ctx context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create data dir %q: %w", dir, err)
	}

	db, err := sql.Open("sqlite", filepath.Join(dir, fileName)+"?"+dsnParams)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	// SQLite allows one writer at a time.
	db.SetMaxOpenConns(1)

	s := &Store{db: db, dir: dir}
	if err := s.Ping(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return s, nil
}

// Ping reports whether the database answers.
func (s *Store) Ping(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	return nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// inTx runs fn in a transaction and returns its result.
// It commits if fn succeeds and rolls back otherwise.
func (s *Store) inTx[T any](ctx context.Context, fn func(q *sqlc.Queries) (T, error)) (T, error) {
	var zero T

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return zero, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := fn(sqlc.New(tx))
	if err != nil {
		return zero, err
	}

	if err := tx.Commit(); err != nil {
		return zero, fmt.Errorf("commit: %w", err)
	}

	return result, nil
}

// isConstraint reports whether err is the SQLite constraint violation code.
func isConstraint(err error, code int) bool {
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	return ok && sqliteErr.Code() == code
}
