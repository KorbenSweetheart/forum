package handlers

import (
	"errors"
	"forum/internal/forum"
	"forum/internal/model"
	"forum/internal/server/middleware"
	"forum/internal/storage/sqlite"
	"forum/internal/utils"
	"log/slog"
	"net/http"
	"strconv"
)

func handlePostReaction(log *slog.Logger, f *forum.Forum, reactionType string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.handlePostReaction"

		log := log.With(
			slog.String("op", op),
			slog.String("reactionType", reactionType),
		)

		user, _ := middleware.GetUser(r.Context())

		slug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &slug, nil)
		if err != nil {
			RenderErrorPage(log, w, r, f, http.StatusNotFound, "We don't seem to have the post you're looking for.")
			return
		}

		if post.ID == nil {
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid post identifier.")
			return
		}

		err = f.TogglePostReaction(r.Context(), user.UserID, *post.ID, reactionType)
		if err != nil {
			if errors.Is(err, forum.ErrInvalidReaction) {
				RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid reaction type.")
				return
			}
			if errors.Is(err, forum.ErrPostNotFound) {
				RenderErrorPage(log, w, r, f, http.StatusNotFound, "We don't seem to have the post you're looking for.")
				return
			}

			log.Error("failed to toggle post reaction", "error", err)
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to submit reaction.")
			return
		}

		http.Redirect(w, r, "/post/"+slug, http.StatusSeeOther)
	})
}

func HandlePostLike(log *slog.Logger, f *forum.Forum) http.Handler {
	return handlePostReaction(log, f, "like")
}

func HandlePostDislike(log *slog.Logger, f *forum.Forum) http.Handler {
	return handlePostReaction(log, f, "dislike")
}

func findTopLevelCommentByID(comments *[]model.Comment, id int64) *model.Comment {
	if comments == nil {
		return nil
	}

	for i := range *comments {
		c := &(*comments)[i]
		if c.ID != nil && *c.ID == id && c.ParentCommentID == nil {
			return c
		}
	}

	return nil
}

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
			RenderErrorPage(log, w, r, f, http.StatusNotFound, "We don't seem to have the post you're looking for.")
			return
		}

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		data["CanEdit"] = canEditPost(post.UserID, isAuthenticated, authUser.UserID)
		if post.Comments != nil {
			for i := range *post.Comments {
				comment := &(*post.Comments)[i]
				comment.CanDelete = canEditPost(comment.AuthorID, isAuthenticated, authUser.UserID)
			}
		}
		if isAuthenticated {
			annotatePostInteraction(r, f, authUser.UserID, &post)
		}
		data["Post"] = post

		RenderPage(log, w, r, f, "pages/post-detail.html", http.StatusOK, post.Title+" | Literary Lions", data)
	})
}

func HandleGetPostReply(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleGetPostReply"

		log := log.With(
			slog.String("op", op),
		)

		slug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &slug, utils.Ptr(true))
		if err != nil {
			RenderErrorPage(log, w, r, f, http.StatusNotFound, "We don't seem to have the post you're looking for.")
			return
		}

		sCommentID := r.PathValue("commentID")
		commentID, err := strconv.ParseInt(sCommentID, 10, 64)
		if err != nil {
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid comment ID.")
			return
		}

		target := findTopLevelCommentByID(post.Comments, commentID)
		if target == nil {
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid reply target.")
			return
		}

		authUser, isAuthenticated := middleware.GetUser(r.Context())
		data := map[string]any{
			"CanEdit":            canEditPost(post.UserID, isAuthenticated, authUser.UserID),
			"ParentCommentID":    target.ID,
			"ReplyToCommentBody": target.Body,
		}
		if post.Comments != nil {
			for i := range *post.Comments {
				comment := &(*post.Comments)[i]
				comment.CanDelete = canEditPost(comment.AuthorID, isAuthenticated, authUser.UserID)
			}
		}
		if isAuthenticated {
			annotatePostInteraction(r, f, authUser.UserID, &post)
		}
		data["Post"] = post

		RenderPage(log, w, r, f, "pages/post-detail.html", http.StatusOK, post.Title+" | Literary Lions", data)
	})
}

func annotatePostInteraction(r *http.Request, f *forum.Forum, userID int64, post *model.Post) {
	if post == nil || post.ID == nil {
		return
	}

	if reaction, err := f.PostReactionByUser(r.Context(), userID, *post.ID); err == nil {
		post.CurrentUserReaction = reaction
	}

	if post.Comments == nil {
		return
	}

	for i := range *post.Comments {
		comment := &(*post.Comments)[i]
		if comment.AuthorID != nil && *comment.AuthorID == userID {
			post.HasCurrentUserComment = true
		}

		if comment.ID != nil {
			if reaction, err := f.CommentReactionByUser(r.Context(), userID, *comment.ID); err == nil {
				comment.CurrentUserReaction = reaction
			}
		}
	}

	for i := range *post.Comments {
		parent := &(*post.Comments)[i]
		if parent.ID == nil {
			continue
		}
		for j := range *post.Comments {
			reply := &(*post.Comments)[j]
			if reply.ParentCommentID != nil && *reply.ParentCommentID == *parent.ID && reply.AuthorID != nil && *reply.AuthorID == userID {
				parent.HasCurrentUserReply = true
				break
			}
		}
	}
}

func HandleGetNewPost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleGetNewPost"

		log := log.With(
			slog.String("op", op),
		)

		data := map[string]any{}

		RenderPage(log, w, r, f, "pages/post-create.html", http.StatusOK, "Create Post | Literary Lions", data)
	})

}

func HandleCreateNewPost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleCreateNewPost"

		log := log.With(
			slog.String("op", op),
		)

		user, _ := middleware.GetUser(r.Context())

		title, body := r.FormValue("title"), r.FormValue("body")
		log.Debug("Handling new post", "title", title, "body", body)

		categories := []int64{}
		for _, cat := range r.Form["category"] {
			if id, err := strconv.Atoi(cat); err == nil {
				categories = append(categories, int64(id))
			} else {
				log.Warn("invalid category ID submitted", "categoryValue", cat, "error", err)
			}
		}

		log.Debug("Post has categories assigned", "categories", categories)

		post, err := f.CreatePost(r.Context(), title, body, user.UserID, categories)
		if err != nil {
			log.Error("failed to create post", "error", err)

			if errors.Is(err, sqlite.PostTitleExistsError) {
				RenderPage(log, w, r, f, "pages/post-create.html", http.StatusConflict, "Create Post | Literary Lions", map[string]any{
					"Error": "A post with the same title already exists. Please choose a different title.",
				})
				return
			}
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to create post.")
			return
		}

		http.Redirect(w, r, "/post/"+post.Slug, http.StatusSeeOther)
	})
}

func HandleGetUpdatePost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleGetUpdatePost"

		log := log.With(
			slog.String("op", op),
		)

		postSlug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &postSlug, utils.Ptr(true))
		if err != nil {
			log.Error("failed to get post by slug for update", "slug", postSlug, "error", err)
			RenderErrorPage(log, w, r, f, http.StatusNotFound, "Post not found.")
			return
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditPost(post.UserID, isAuthenticated, user.UserID) {
			log.Warn("user attempted to update a post they don't own", "userID", user.UserID, "postID", post.ID)
			RenderErrorPage(log, w, r, f, http.StatusForbidden, "You don't have permission to edit this post.")
			return
		}

		data := map[string]any{
			"Post": post,
		}

		log.Debug("Handling update post", slog.Any("post", post))

		RenderPage(log, w, r, f, "pages/post-edit.html", http.StatusOK, "Edit Post | Literary Lions", data)
	})
}

func HandlePostUpdatePost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandlePostUpdatePost"

		log := log.With(
			slog.String("op", op),
		)

		postSlug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &postSlug, utils.Ptr(true))
		if err != nil {
			log.Error("failed to get post by slug for update", "slug", postSlug, "error", err)
			RenderErrorPage(log, w, r, f, http.StatusNotFound, "Post not found.")
			return
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditPost(post.UserID, isAuthenticated, user.UserID) {
			log.Warn("user attempted to update a post they don't own", "userID", user.UserID, "postID", post.ID)
			RenderErrorPage(log, w, r, f, http.StatusForbidden, "You don't have permission to edit this post.")
			return
		}

		log.Debug("Handling update post", slog.Any("post", post))

		title, body := r.FormValue("title"), r.FormValue("body")

		categories := []int64{}
		for _, cat := range r.Form["category"] {
			if id, err := strconv.Atoi(cat); err == nil {
				categories = append(categories, int64(id))
			} else {
				log.Warn("invalid category ID submitted during post update", "categoryValue", cat, "error", err)
			}
		}

		if len(categories) == 0 {
			categories = append(categories, int64(1))
			// Or display an error
			// log.Warn("user attempted to update post without categories", "postID", post.ID)
			// http.Error(w, "At least one category must be selected.", http.StatusBadRequest)
			// return
		}

		updatedPost, err := f.UpdatePost(r.Context(), *post.ID, title, body, categories)
		if err != nil {
			log.Error("failed to update post", "postID", post.ID, "error", err)
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to update post.")
			return
		}

		http.Redirect(w, r, "/post/"+updatedPost.Slug, http.StatusSeeOther)
	})
}

func HandleDeletePost(log *slog.Logger, f *forum.Forum) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.HandleDeletePost"

		log := log.With(
			slog.String("op", op),
		)

		postSlug := r.PathValue("slug")
		post, err := f.RetrievePost(r.Context(), nil, &postSlug, nil)
		if err != nil {
			log.Error("failed to get post by slug for delete", "slug", postSlug, "error", err)
			RenderErrorPage(log, w, r, f, http.StatusNotFound, "Post not found.")
			return
		}

		user, isAuthenticated := middleware.GetUser(r.Context())
		if !canEditPost(post.UserID, isAuthenticated, user.UserID) {
			log.Warn("user attempted to delete a post they don't own", "userID", user.UserID, "postID", post.ID)
			RenderErrorPage(log, w, r, f, http.StatusForbidden, "You don't have permission to delete this post.")
			return
		}

		if post.ID == nil {
			RenderErrorPage(log, w, r, f, http.StatusBadRequest, "Invalid post identifier.")
			return
		}

		if err := f.DeletePost(r.Context(), *post.ID); err != nil {
			log.Error("failed to delete post", "postID", post.ID, "error", err)
			RenderErrorPage(log, w, r, f, http.StatusInternalServerError, "Failed to delete post.")
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
}
