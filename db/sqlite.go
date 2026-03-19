package db

import (
	"context"
	"database/sql"
	"fmt"
	"forum/config"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// New creates a new SQLite storages object.
func Init() error {
	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_foreign_keys=1&_busy_timeout=5000", config.DatabasePath)

	var err error
	db, err = sql.Open("sqlite3", dsn)
	if err != nil {
		return err
	}

	// Crucial for SQLite: Prevent Go from opening too many file descriptors
	// while allowing a few concurrent reads in WAL mode.
	db.SetMaxOpenConns(1)
	return nil
}

func Migrate() error {

	// Load 001_schema.sql from the migrations directory relative to this file
	schemaPath := "db/migrations/001_schema.sql"
	content, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema %s: %v", schemaPath, err)
	}

	os.MkdirAll(filepath.Dir(config.DatabasePath), 0755)
	os.Create(config.DatabasePath)

	_, err = db.Exec(string(content))
	if err != nil {
		return fmt.Errorf("failed to execute schema %s: %v", schemaPath, err)
	}

	return nil
}

// Close gracefully shuts down the database connection.
func Close() error {
	return db.Close()
}

// DB returns the underlying sql.DB instance (useful for the migration tool).
func DB() *sql.DB {
	return db
}

// SessionCleanup runs a delete quary every hour to clean up the expired sessions from the db.
func SessionCleanup(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Hour)

	q := `DELETE FROM sessions WHERE expires_at < CURRENT_TIMESTAMP`

	go func() {
		for {
			select {
			case <-ticker.C:
				slog.Info("starting expired sessions cleanup")

				queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				_, err := db.ExecContext(queryCtx, q)
				cancel()
				if err != nil {
					slog.Error("failed to cleanup expired sessions", "err", err)
				}

				slog.Info("expired sessions cleanup finished")
			case <-ctx.Done():
				ticker.Stop()
				slog.Info("session cleanup worker stopped")
				return
			}
		}
	}()
}
