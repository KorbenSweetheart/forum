package server

import (
	"forum/internal/forum"
	"forum/internal/server/handlers"
	"log/slog"
	"net/http"
)

// statusInterceptWriter forwards all writes to the underlying ResponseWriter
// transparently, except that a 405 Method Not Allowed response is intercepted
// so that wrapGracefulErrors can replace it with a styled error page.
type statusInterceptWriter struct {
	http.ResponseWriter
	interceptedCode int
}

func (w *statusInterceptWriter) WriteHeader(code int) {
	if code == http.StatusMethodNotAllowed {
		w.interceptedCode = code
		return
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusInterceptWriter) Write(p []byte) (int, error) {
	if w.interceptedCode != 0 {
		// Discard the mux's plain-text body; the error page will be written instead.
		return len(p), nil
	}
	return w.ResponseWriter.Write(p)
}

func wrapGracefulErrors(log *slog.Logger, f *forum.Forum, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic recovered while serving request", slog.Any("panic", rec), slog.String("path", r.URL.Path))
				handlers.RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Something went wrong while processing your request.")
			}
		}()

		iw := &statusInterceptWriter{ResponseWriter: w}
		next.ServeHTTP(iw, r)

		if iw.interceptedCode != 0 {
			handlers.RenderErrorPage(log, w, r, f, iw.interceptedCode, "")
		}
	})
}
