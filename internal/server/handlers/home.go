package handlers

import (
	"context"
	"forum/internal/model"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type HomeHandler struct {
	log *slog.Logger
	pp  HomeProvider
}

type HomeProvider interface {
	GetAllPosts(ctx context.Context) ([]model.Post, error)
}

func NewHomeHandler(log *slog.Logger, pp HomeProvider) *HomeHandler {
	return &HomeHandler{
		log: log,
		pp:  pp,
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

	posts, err := h.pp.GetAllPosts(r.Context())
	if err != nil {
		log.Debug("failed to get all posts", slog.Any("error", err))
		posts = []model.Post{}
	}

	data := map[string]any{
		"Title":   "Home Page | Literary Lions",
		"Heading": "Welcome to the Literary Lions Forum",
		"Posts":   posts,
	}

	template.Render(log, w, "pages/home.html", http.StatusOK, data)
}
