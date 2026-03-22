package config

import (
	"os"
	"time"
)

const (
	DatabasePath    = "data/sqlite/storage.db"
	SchemaPath      = "internal/storage/migrations/001_schema.sql"
	Timeout         = 4 * time.Second
	IdleTimeout     = 60 * time.Second
	ShutdownTimeout = 5 * time.Second
)

var Address = resolveAddress()

func resolveAddress() string {
	if addr := os.Getenv("FORUM_ADDRESS"); addr != "" {
		return addr
	}
	return ":8080"
}
