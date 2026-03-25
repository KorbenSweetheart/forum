package handlers

import (
	"forum/internal/template"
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

	data := map[string]any{
		"Title":   "Home Page | Literary Tigers",
		"Heading": "Welcome to the Literary Lions Forum",
	}

	template.Render(log, w, "pages/home.html", http.StatusOK, data)
}
