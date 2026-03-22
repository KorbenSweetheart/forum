package handlers

import (
	"bytes"
	"html/template"
	"log/slog"
	"net/http"
)

type HomeHandler struct {
	log *slog.Logger
}

func NewHomeHandler(log *slog.Logger) *HomeHandler {
	return &HomeHandler{
		log: log,
	}
}

func (h *HomeHandler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.home.Post"

	log := h.log.With(
		slog.String("op", op),
	)

	cookie, err := r.Cookie(SessionCookie)
	if err != nil || cookie.Value == "" {
		log.Debug("couldn't get cookie", slog.Any("error", err))
		// Error usually means http.ErrNoCookie, so we just return empty history
	}

	tmpl, err := template.ParseFiles("./templates/layout.html", "./templates/pages/home.html")
	if err != nil {
		http.Error(w, "Error loading template", http.StatusInternalServerError) // TODO: Implement template 5xx
		return
	}

	data := map[string]any{
		"Title":   "Home Page | Literary Lions",
		"Heading": "Welcome to the Literary Lions Forum",
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError) // TODO: Implement template 5xx
		return
	}

	// slog.Info("buf", slog.String("buffer", buf.String()))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK) // TODO: error status
	buf.WriteTo(w)
}
