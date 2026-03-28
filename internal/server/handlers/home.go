package handlers

import (
	"forum/internal/forum"
	"forum/internal/model"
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
			"Posts": posts,
		}

		template.RenderPage(log, w, r, "pages/home.html", http.StatusOK, template.PageMeta{
			Title:   "Home Page | Literary Lions",
			Heading: "Welcome to the Literary Lions Forum",
		}, data)
	})
}
