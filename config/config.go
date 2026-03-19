package config

import "os"

const (
	DatabasePath = "data/sqlite/storage.db"
)

var Address = resolveAddress()

func resolveAddress() string {
	if addr := os.Getenv("FORUM_ADDRESS"); addr != "" {
		return addr
	}
	return ":80"
}
