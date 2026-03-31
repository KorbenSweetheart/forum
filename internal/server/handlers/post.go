package handlers

import (
	"forum/internal/forum"
	"forum/internal/server/middleware"
	"forum/internal/utils"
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
		post, err := f.RetrievePost(r.Context(), nil, &slug, utils.Ptr(true))
		if err != nil {
			log.Error("failed to get post by slug", "slug", slug, "error", err)
			data["Message"] = "We don't seem to have the post you're looking for."
			RenderPage(log, w, r, f, "pages/404.html", http.StatusNotFound, PageMeta{
				Title: "Not Found | Literary Lions",
			}, data)
			return
		}

		data["Post"] = post
		authUser, isAuthenticated := middleware.GetUser(r.Context())
		data["CanEdit"] = canEditPost(post.UserID, isAuthenticated, authUser.UserID)

		RenderPage(log, w, r, f, "pages/post.html", http.StatusOK, PageMeta{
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
			RenderPage(log, w, r, f, "pages/post-create.html", http.StatusOK, PageMeta{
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

func HandleUpdatePost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleUpdatePost"

		log := log.With(
			slog.String("op", op),
		)

		postSlug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &postSlug, utils.Ptr(true))
		if err != nil {
			log.Error("failed to get post by slug for update", "slug", postSlug, "error", err)
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditPost(post.UserID, isAuthenticated, user.UserID) {
			log.Warn("user attempted to update a post they don't own", "userID", user.UserID, "postID", post.ID)
			http.Error(w, "You don't have permission to edit this post", http.StatusForbidden)
			return
		}

		data := map[string]any{
			"Post": post,
		}

		log.Debug("Handling update post", slog.Any("post", post))

		switch r.Method {
		case http.MethodGet:
			RenderPage(log, w, r, f, "pages/post-edit.html", http.StatusOK, PageMeta{
				Title: "Edit Post | Literary Lions",
			}, data)
			return
		case http.MethodPost:
			title, body := r.FormValue("title"), r.FormValue("body")

			updatedPost, err := f.UpdatePost(r.Context(), *post.ID, title, body)
			if err != nil {
				log.Error("failed to update post", "postID", post.ID, "error", err)
				http.Error(w, "Failed to update post", http.StatusInternalServerError) // TODO: Better error handling and user feedback
				return
			}

			http.Redirect(w, r, "/post/"+updatedPost.Slug, http.StatusSeeOther)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
	})
}
