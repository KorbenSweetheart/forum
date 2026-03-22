package handlers

import (
	"context"
	"forum/internal/model"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type PostProvider interface {
	GetPostBySlug(ctx context.Context, slug string) (model.Post, error)
}

func HandleGetPost(log *slog.Logger, ap PostProvider) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		post, err := ap.GetPostBySlug(r.Context(), slug)
		if err != nil {
			log.Error("failed to get post by slug", "slug", slug, "error", err)
			template.Render(log, w, "pages/404.html", http.StatusNotFound, map[string]any{
				"Message": "We don't seem to have the post you're looking for.",
			})
			return
		}

		template.Render(log, w, "pages/post.html", http.StatusOK, map[string]any{
			"Post": post,
		})
	})
}
