package main

import (
	"forum/db"
	"log/slog"
	"os"
)

func main() {

	if err := db.Init(); err != nil {
		slog.Error("failed to initialize database", "err", err)
		os.Exit(1)
	}

	if err := db.Migrate(); err != nil {
		slog.Error("failed to migrate database", "err", err)
		os.Exit(1)
	}
}
