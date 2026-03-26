package handlers

import (
	"context"
	"forum/config"
	"forum/internal/model"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type AllPostsProvider interface {
	GetAllPosts(ctx context.Context) ([]model.Post, error)
}

func HandleHome(log *slog.Logger, pp AllPostsProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.home.Post"

		log := log.With(
			slog.String("op", op),
		)

		cookie, err := r.Cookie(config.SessionCookie)
		if err != nil || cookie.Value == "" {
			log.Debug("couldn't get cookie", slog.Any("error", err))
			// Error usually means http.ErrNoCookie, so we just return empty history
		}

		posts, err := pp.GetAllPosts(r.Context())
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
	})
}
