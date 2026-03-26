package handlers

import (
	"context"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

type PostProvider interface {
	GetPostBySlug(ctx context.Context, slug string) (model.Post, error)
	CreatePost(ctx context.Context, title string, body string, userId int64) (model.Post, error)
}

func HandleGetPost(log *slog.Logger, ap PostProvider) http.Handler {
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

		template.Render(log, w, "pages/post.html", http.StatusOK, post)
	})
}

func HandleCreatePost(log *slog.Logger, ap PostProvider) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			template.Render(log, w, "pages/post-create.html", http.StatusOK, nil)
			return
		case http.MethodPost:
			title, body := r.FormValue("title"), r.FormValue("body")
			mau := r.Context().Value(middleware.UserContextKey).(model.AuthUserData)

			post, err := ap.CreatePost(r.Context(), title, body, mau.UserID)
			if err != nil {
				log.Error("failed to create post", "error", err)
				http.Error(w, "Failed to create post", http.StatusInternalServerError) // TODO: Better error handling and user feedback
				return
			}

			http.Redirect(w, r, "/post/"+post.Slug, http.StatusSeeOther)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

	})
}
