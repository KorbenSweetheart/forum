package server

import (
	"context"
	"errors"
	"fmt"
	"forum/config"
	"log/slog"
	"net/http"
)

func NewServer(handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         config.Address,
		Handler:      handler,
		ReadTimeout:  config.Timeout,
		WriteTimeout: config.Timeout,
		IdleTimeout:  config.IdleTimeout,
	}
}

// RunServer launches server via ListenAndServe function in a separate goroutine
func RunServer(ctx context.Context, log *slog.Logger, server *http.Server) error {
	const op = "server.RunServer"

	log = log.With(
		slog.String("op", op),
	)

	// Creating channel to capture only startup errors
	serverErr := make(chan error, 1)

	go func() {
		log.Info("starting server", slog.String("address", config.Address))

		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}

		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("failed to start server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received, starting graceful shutdown")
	}

	timeoutCtx, cancel := context.WithTimeout(context.Background(), config.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(timeoutCtx); err != nil {
		log.Warn("graceful shutdown timed out, forcefully closing connections", slog.Any("error", err))

		return server.Close()
	}

	return nil
}
