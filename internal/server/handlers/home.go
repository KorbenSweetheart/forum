package handlers

import (
	"context"
	"forum/config"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type AllPostsProvider interface {
	GetAllPosts(ctx context.Context) ([]model.Post, error)
}

func HandleHome(log *slog.Logger, pp AllPostsProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleHome"

		log := log.With(
			slog.String("op", op),
		)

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

		user, ok := middleware.GetUser(r.Context())
		if ok {
			data["IsAuthenticated"] = ok
			data["AuthUser"] = user
			data["AuthPrefix"] = config.AuthPrefix
		}

		template.Render(log, w, "pages/home.html", http.StatusOK, data)
	})
}
