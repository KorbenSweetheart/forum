package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"forum/internal/lib/logger/sl"
	"log/slog"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const driverName = "sqlite3"

type Storage struct {
	db  *sql.DB
	log *slog.Logger
}

// New creates a new SQLite storages object.
func New(logger *slog.Logger, path string) (*Storage, error) {
	const op = "storage.sqlite.New"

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
		log: logger,
	}, nil
}

// Init creates SQLite database.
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

// SessionCleanup runs a delete quary every hour to clean up the expired sessions from the db.
func (s *Storage) SessionCleanup(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)

	q := `DELETE FROM sessions WHERE expires_at < CURRENT_TIMESTAMP`

	go func() {
		for {
			select {
			case <-ticker.C:
				s.log.Info("starting expired sessions cleanup")

				queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				_, err := s.db.ExecContext(queryCtx, q)
				cancel()
				if err != nil {
					s.log.Error("failed to cleanup expired sessions", sl.Err(err))
				}

				s.log.Info("expired sessions cleanup finished")
			case <-ctx.Done():
				ticker.Stop()
				s.log.Info("session cleanup worker stopped")
				return
			}
		}
	}()
}
