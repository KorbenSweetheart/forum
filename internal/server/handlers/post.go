package handlers

import (
	"forum/internal/forum"
	"forum/internal/server/middleware"
	"forum/internal/template"
	"log/slog"
	"net/http"
)

func HandleGetPost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleGetPost"

		log := log.With(
			slog.String("op", op),
		)

		data := make(map[string]any)

		slug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &slug)
		if err != nil {
			log.Error("failed to get post by slug", "slug", slug, "error", err)
			data["Message"] = "We don't seem to have the post you're looking for."
			template.RenderPage(log, w, r, "pages/404.html", http.StatusNotFound, template.PageMeta{
				Title: "Not Found | Literary Lions",
			}, data)
			return
		}

		data["Post"] = post

		template.RenderPage(log, w, r, "pages/post.html", http.StatusOK, template.PageMeta{
			Title: post.Title + " | Literary Lions",
		}, data)
	})
}

func HandleCreatePost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleCreatePost"

		log := log.With(
			slog.String("op", op),
		)

		user, _ := middleware.GetUser(r.Context())
		data := map[string]any{}

		switch r.Method {
		case http.MethodGet:
			template.RenderPage(log, w, r, "pages/post-create.html", http.StatusOK, template.PageMeta{
				Title: "Create Post | Literary Lions",
			}, data)
			return
		case http.MethodPost:
			title, body := r.FormValue("title"), r.FormValue("body")

			post, err := f.CreatePost(r.Context(), title, body, user.UserID)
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

func HandleListPosts(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

	})
}
