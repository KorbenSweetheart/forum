package config

import (
	"os"
	"time"
)

func resolveEnvironment() string {
	if env := os.Getenv("FORUM_ENV"); env != "" {
		return env
	}
	return "development"
}

func resolveAddress() string {
	if addr := os.Getenv("FORUM_ADDRESS"); addr != "" {
		return addr
	}
	return ":8080"
}

func getTimeout() time.Duration {
	if Environment == "production" {
		return 4 * time.Second
	}

	return 0
}

var Address = resolveAddress()
var Environment = resolveEnvironment()
var Timeout = getTimeout()

const (
	StoragePath     = "data/sqlite/storage.db"
	SchemaPath      = "internal/storage/migrations/001_schema.sql"
	IdleTimeout     = 60 * time.Second
	ShutdownTimeout = 5 * time.Second
	SessionCookie   = "session_id"
	ProtectedPrefix = "/user"
)
