package main

import (
	"context"
	"forum/config"
	"forum/internal/forum"
	"forum/internal/lib/logger/sl"
	"forum/internal/server"
	"forum/internal/storage/sqlite"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	shutdownCtx, shutdown := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer shutdown()

	// Replace slog.NewTextHandler with slog.NewJSONHandler if needed
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	// slog.SetDefault(log) // if we want to make it a default global logger

	log.Info("connecting to database", slog.String("storagePath", config.DatabasePath))

	db, err := sqlite.New(config.DatabasePath, log)
	if err != nil {
		log.Error("database connection failed", sl.Err(err))
		os.Exit(1)
	}

	defer func() {
		log.Info("closing database connection")
		if err := db.Close(); err != nil {
			log.Error("failed to close database", sl.Err(err))
		}
	}()

	log.Info("database connection established", slog.String("storagePath", config.DatabasePath))

	// DB initialization or migration
	reqCtx, cancel := context.WithTimeout(shutdownCtx, 5*time.Second)
	defer cancel()

	log.Info("initializing the database", slog.String("storagePath", config.DatabasePath))

	if err := db.Migrate(reqCtx, config.SchemaPath); err != nil {
		log.Error("database initialization failed", sl.Err(err))
		os.Exit(1)
	}

	log.Info("database migrations applied successfully")

	forum := forum.New(db)

	log.Info("forum service created successfully")

	router := server.NewRouter(log, forum)

	log.Info("router created successfully")

	srv := server.NewServer(router.Handler())

	log.Info("http server created successfully")

	if err := server.RunServer(shutdownCtx, log, srv); err != nil {
		log.Error("server stopped with error", sl.Err(err))
		os.Exit(1)
	}

	log.Info("server shutdown completed successfully")
}
