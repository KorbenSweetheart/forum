package handlers

import (
	"forum/internal/forum"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/utils"
	"log/slog"
	"net/http"
)

type PostListItem struct {
	model.Post
	CanEdit bool
}

func HandleHome(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleHome"

		log := log.With(
			slog.String("op", op),
		)

		if _, isAuthenticated := middleware.GetUser(r.Context()); !isAuthenticated {
			if _, err := r.Cookie("cover-seen"); err != nil {
				http.Redirect(w, r, "/cover", http.StatusSeeOther)
				return
			}
		}

		filter := f.GetPostFilter(r)
		filter.IncludeRelated = utils.Ptr(true)
		posts, err := f.ListPosts(r.Context(), filter)
		if err != nil {
			log.Debug("failed to get all posts", slog.Any("error", err))
			posts = []model.Post{}
		}

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		postItems := make([]PostListItem, 0, len(posts))
		for _, post := range posts {
			canEdit := canEditPost(post.UserID, isAuthenticated, authUser.UserID)
			if isAuthenticated {
				annotatePostInteraction(r, f, authUser.UserID, &post)
			}
			postItems = append(postItems, PostListItem{Post: post, CanEdit: canEdit})
		}

		data := map[string]any{
			"Posts": postItems,
		}

		RenderPage(log, w, r, f, "pages/post-list.html", http.StatusOK, "Home Page | Literary Lions", data)
	})
}
