package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

const driverName = "sqlite3"

type Storage struct {
	db  *sql.DB
	log *slog.Logger
}

// New creates a new SQLite storages object.
func New(path string, log *slog.Logger) (*Storage, error) {
	const op = "storage.sqlite.New"

	// Ensure the directory exists before SQLite tries to open/create the file
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_foreign_keys=1&_busy_timeout=5000", path)

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("%s, %w", op, err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("%s: failed to ping database: %w", op, err)
	}

	// Crucial for SQLite: Prevent Go from opening too many file descriptors
	// while allowing a few concurrent reads in WAL mode.
	db.SetMaxOpenConns(1)

	return &Storage{
		db:  db,
		log: log,
	}, nil
}

// Migrate creates SQLite database.
func (s *Storage) Migrate(ctx context.Context, schemaPath string) error {

	content, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema file at %s: %w", schemaPath, err)
	}

	_, err = s.db.ExecContext(ctx, string(content))
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// Close gracefully shuts down the database connection.
func (s *Storage) Close() error {
	return s.db.Close()
}

// DB returns the underlying sql.DB instance (useful for the migration tool).
func (s *Storage) DB() *sql.DB {
	return s.db
}
