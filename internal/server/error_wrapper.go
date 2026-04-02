package server

import (
	"bytes"
	"forum/internal/forum"
	"forum/internal/server/handlers"
	"log/slog"
	"net/http"
)

type bufferedResponseWriter struct {
	headers     http.Header
	statusCode  int
	wroteHeader bool
	body        bytes.Buffer
}

func newBufferedResponseWriter() *bufferedResponseWriter {
	return &bufferedResponseWriter{
		headers: make(http.Header),
	}
}

func (w *bufferedResponseWriter) Header() http.Header {
	return w.headers
}

func (w *bufferedResponseWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.statusCode = statusCode
}

func (w *bufferedResponseWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(p)
}

func (w *bufferedResponseWriter) StatusCode() int {
	if !w.wroteHeader {
		return http.StatusOK
	}
	return w.statusCode
}

func (w *bufferedResponseWriter) FlushTo(dst http.ResponseWriter) {
	for k, values := range w.headers {
		for _, v := range values {
			dst.Header().Add(k, v)
		}
	}

	dst.WriteHeader(w.StatusCode())
	if w.body.Len() > 0 {
		_, _ = dst.Write(w.body.Bytes())
	}
}

func wrapGracefulErrors(log *slog.Logger, f *forum.Forum, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic recovered while serving request", slog.Any("panic", rec), slog.String("path", r.URL.Path))
				handlers.RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Something went wrong while processing your request.")
			}
		}()

		buffered := newBufferedResponseWriter()
		next.ServeHTTP(buffered, r)

		switch buffered.StatusCode() {
		case http.StatusNotFound, http.StatusMethodNotAllowed:
			handlers.RenderErrorPage(log, w, r, f, buffered.StatusCode(), "")
			return
		default:
			buffered.FlushTo(w)
		}
	})
}
