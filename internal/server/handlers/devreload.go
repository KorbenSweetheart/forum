package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	devReloadRetryInterval = 1 * time.Second
	devReloadHeartbeat     = 15 * time.Second
)

// HandleDevReload is an SSE endpoint used only during development.
// It holds the connection open; when the server restarts the connection
// drops, the browser detects the reconnect and reloads the page.
func HandleDevReload(log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		log.Info("Dev reload")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no") // disable nginx/proxy buffering

		fmt.Fprintf(w, "retry: %d\n", devReloadRetryInterval.Milliseconds())
		fmt.Fprintf(w, ": connected\n\n")
		flusher.Flush()

		ticker := time.NewTicker(devReloadHeartbeat)
		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				// Heartbeat comment keeps the connection alive through proxies.
				fmt.Fprintf(w, ": heartbeat\n\n")
				flusher.Flush()
			}
		}
	}
}
