package handlers

import (
	"forum/config"
	"forum/internal/forum"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

func HandleHome(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleHome"

		log := log.With(
			slog.String("op", op),
		)

		log.Debug("ListingPosts")
		posts, err := f.ListPosts(r.Context(), nil)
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
