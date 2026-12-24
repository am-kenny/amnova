package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrate applies every pending migration in order.
// It saves a snapshot of an existing database first.
func (s *Store) Migrate(ctx context.Context) error {
	p, err := s.migrator()
	if err != nil {
		return err
	}

	current, target, err := p.GetVersions(ctx)
	if err != nil {
		return fmt.Errorf("read schema versions: %w", err)
	}

	// If the database is at version 0 it has nothing to save
	if current > 0 && current < target {
		if err := s.snapshot(ctx, current); err != nil {
			return err
		}
	}

	if _, err := p.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

// migrator returns a goose provider for the embedded migrations.
func (s *Store) migrator() (*goose.Provider, error) {
	dir, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}

	p, err := goose.NewProvider(goose.DialectSQLite3, s.db, dir,
		goose.WithVerbose(true),
		goose.WithSlog(slog.Default()),
	)
	if err != nil {
		return nil, fmt.Errorf("create migrator: %w", err)
	}

	return p, nil
}

// snapshot copies the database to a file named after its schema version.
// It replaces the file left by an earlier attempt to migrate from that version.
func (s *Store) snapshot(ctx context.Context, version int64) error {
	path := filepath.Join(s.dir, fmt.Sprintf("amnova-v%d.db", version))

	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove old snapshot: %w", err)
	}

	// Unlike a file copy, this includes writes that are still in the WAL file
	if _, err := s.db.ExecContext(ctx, "VACUUM INTO ?", path); err != nil {
		return fmt.Errorf("save snapshot: %w", err)
	}
	slog.Info("database snapshot saved", "path", path)

	return nil
}
